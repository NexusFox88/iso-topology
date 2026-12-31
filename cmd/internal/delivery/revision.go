package delivery

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/editing"
)

type Snapshot struct {
	Revision string            `json:"revision"`
	Checked  string            `json:"checked"`
	Graph    Graph             `json:"graph"`
	Files    map[string]string `json:"sha256"`
}

// Review is presentation-only. Nothing here is added to an authored node or edge.
type Review struct{ Title, Summary string }

type Transaction struct {
	Requirements *RequirementCheck
	Review       Review
	root         string
	previous     []byte
	write        func(string, []byte, os.FileMode) error
}

func readCurrent(root string) ([]byte, error) {
	b, e := os.ReadFile(filepath.Join(root, "current.json"))
	if errors.Is(e, os.ErrNotExist) {
		return nil, nil
	}
	return b, e
}

// Begin captures the published revision before computation. Never write a
// half-updated directory into a previous successful revision.
func Begin(root string) (*Transaction, error) {
	old, e := readCurrent(root)
	if e != nil {
		return nil, e
	}
	if err := verifyPublished(root, old); err != nil {
		return nil, err
	}
	return &Transaction{root: root, previous: old, write: os.WriteFile}, nil
}

func (t *Transaction) Commit(ctx context.Context, doc *isotopo.Document, r isotopo.DesignResult, format string, src []byte, expected []byte) (Snapshot, error) {
	if err := CheckInput(doc, expected); err != nil {
		return Snapshot{}, err
	}
	graph := Inventory(doc)
	if err := CheckScene(graph, r); err != nil {
		return Snapshot{}, err
	}
	portable, e := editing.PortableServiceSource(format, src)
	if e != nil {
		return Snapshot{}, e
	}
	project := isotopo.DesignProject{Version: 1, Format: format, Source: string(portable), State: r.State}
	files := map[string][]byte{"topology.svg": []byte(r.Scene.SVG), "source." + format: src}
	for name, value := range map[string]any{"report.json": r.Report, "project.isotopo.json": project, "layout-state.json": r.State} {
		data, e := json.MarshalIndent(value, "", "  ")
		if e != nil {
			return Snapshot{}, e
		}
		files[name] = data
	}
	if check := t.Requirements; check != nil {
		c := check.Contract
		if e = c.Validate(); e != nil {
			return Snapshot{}, e
		}
		check.Report = c.Check(doc)
		if len(check.Report.Problems) > 0 {
			return Snapshot{}, fmt.Errorf("requirements changed: %v", check.Report.Problems)
		}
		files["requirements.json"], e = json.MarshalIndent(check, "", "  ")
		if e != nil {
			return Snapshot{}, e
		}
		files["project.isotopo.json"], e = WithContract(files["project.isotopo.json"], &c)
		if e != nil {
			return Snapshot{}, e
		}
	}
	p, e := isotopo.ParseDesignProject(files["project.isotopo.json"])
	if e != nil {
		return Snapshot{}, e
	}
	if e = ctx.Err(); e != nil {
		return Snapshot{}, e
	}
	reopened, e := isotopo.LoadInput(ctx, p.Format, []byte(p.Source), isotopo.LayoutDagre)
	if e != nil {
		return Snapshot{}, e
	}
	replay, e := isotopo.DesignScene(reopened, isotopo.DesignOptions{Previous: &p.State})
	if e != nil {
		return Snapshot{}, e
	}
	if replay.Scene.SVG != r.Scene.SVG {
		return Snapshot{}, errors.New("saved project did not reproduce the SVG; keep the previous revision")
	}
	page, e := reader(graph, r, t.Review, files)
	if e != nil {
		return Snapshot{}, e
	}
	files["read.html"] = page
	scope := "source-to-scene"
	if t.Requirements != nil {
		scope = "requirements-to-source-to-scene"
	} else if expected != nil {
		scope = "expected-to-source-to-scene"
	}
	return t.publish(ctx, files, Snapshot{Graph: graph, Checked: scope})
}

func (t *Transaction) publish(ctx context.Context, files map[string][]byte, manifest Snapshot) (Snapshot, error) {
	var empty Snapshot
	if e := os.MkdirAll(t.root, 0755); e != nil {
		return empty, e
	}
	// One private directory per attempt. It is not a published revision until
	// the separate pointer has been replaced. Readers only follow current.json.
	dir, e := os.MkdirTemp(t.root, "revision-")
	if e != nil {
		return empty, e
	}
	published := false
	defer func() {
		if !published {
			os.RemoveAll(dir)
		}
	}()
	manifest.Revision = filepath.Base(dir)
	manifest.Files = make(map[string]string, len(files))
	for name, b := range files {
		if e := ctx.Err(); e != nil {
			return empty, e
		}
		if !filepath.IsLocal(name) || filepath.Base(name) != name {
			return empty, fmt.Errorf("invalid artifact %q", name)
		}
		path := filepath.Join(dir, name)
		if e := t.write(path, b, 0644); e != nil {
			return empty, e
		}
		data, e := os.ReadFile(path)
		if e != nil {
			return empty, e
		}
		if !bytes.Equal(data, b) {
			return empty, fmt.Errorf("incomplete write: %s", name)
		}
		manifest.Files[name] = fmt.Sprintf("%x", sha256.Sum256(b))
	}
	encoded, e := json.MarshalIndent(manifest, "", "  ")
	if e != nil {
		return empty, e
	}
	if e = t.write(filepath.Join(dir, "manifest.json"), encoded, 0644); e != nil {
		return empty, e
	}
	lock := filepath.Join(t.root, ".publishing")
	if e = os.Mkdir(lock, 0700); e != nil {
		return empty, fmt.Errorf("cannot commit revision: %w", e)
	}
	defer os.Remove(lock)
	old, e := readCurrent(t.root)
	if e != nil {
		return empty, e
	}
	if !bytes.Equal(old, t.previous) {
		return empty, errors.New("another revision was published first; reopen current.json before retrying")
	}
	if e = verifyPublished(t.root, old); e != nil {
		return empty, e
	}
	tmp := filepath.Join(dir, ".current")
	if e = t.write(tmp, encoded, 0644); e != nil {
		return empty, e
	}
	if e = ctx.Err(); e != nil {
		return empty, e
	}
	if e = os.Rename(tmp, filepath.Join(t.root, "current.json")); e != nil {
		return empty, e
	}
	published = true
	return manifest, nil
}

// A verified requirement report must never be reused after any part of
// its revision has changed. Legacy manifests retain their old behavior.
func verifyPublished(root string, raw []byte) error {
	var s Snapshot
	if len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return fmt.Errorf("invalid current.json: %w", err)
	}
	if s.Checked != "requirements-to-source-to-scene" {
		return nil
	}
	if !strings.HasPrefix(s.Revision, "revision-") || filepath.Base(s.Revision) != s.Revision {
		return errors.New("invalid revision")
	}
	dir, err := os.OpenRoot(filepath.Join(root, s.Revision))
	if err != nil {
		return err
	}
	defer dir.Close()
	manifest, err := dir.ReadFile("manifest.json")
	if err != nil || !bytes.Equal(raw, manifest) {
		return errors.New("current.json does not match its revision manifest")
	}
	if s.Files["requirements.json"] == "" {
		return errors.New("missing requirements receipt")
	}
	for file, hash := range s.Files {
		if !filepath.IsLocal(file) || filepath.Base(file) != file {
			return errors.New("invalid revision path")
		}
		b, e := dir.ReadFile(file)
		if e != nil || hashBytes(b) != hash {
			return fmt.Errorf("stale revision: %s changed, restore it or choose a new output directory", file)
		}
	}
	return nil
}
