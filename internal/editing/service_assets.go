package editing

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/input"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/provider"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/yamledit"
	"gopkg.in/yaml.v3"
)

// PortableServiceSource embeds each referenced service once in the project
// copy. Never write to the input file or replace the user's versioned IDs.
func PortableServiceSource(format string, src []byte) ([]byte, error) {
	if !bytes.Contains(src, []byte("cloud://")) || format == "d2" {
		return src, nil
	}
	doc, err := input.Parse(src)
	if err != nil {
		return src, err
	}
	if doc.Canvas == nil || len(doc.Canvas.ServiceAssets) == 0 {
		return src, nil
	}
	var original struct {
		Canvas struct {
			Assets map[string]string `yaml:"serviceAssets"`
		} `yaml:"canvas"`
	}
	if err = yaml.Unmarshal(src, &original); err != nil {
		return src, err
	}
	if maps.Equal(original.Canvas.Assets, doc.Canvas.ServiceAssets) {
		return src, nil
	}
	return embedServices(format, src, doc.Canvas.ServiceAssets)
}

func embedServices(format string, src []byte, assets map[string]string) ([]byte, error) {
	raw, err := json.Marshal(assets)
	if err != nil {
		return src, err
	}
	if len(raw) > 12<<20 {
		return src, fmt.Errorf("embedded services exceed 12 MiB")
	}
	var out []byte
	if format == "json" || json.Valid(src) {
		var root map[string]json.RawMessage
		if err = json.Unmarshal(src, &root); err != nil {
			return src, err
		}
		canvas := map[string]json.RawMessage{}
		if v := root["canvas"]; len(v) > 0 && string(v) != "null" {
			if err = json.Unmarshal(v, &canvas); err != nil {
				return src, err
			}
		}
		canvas["serviceAssets"] = raw
		root["canvas"], err = json.Marshal(canvas)
		if err != nil {
			return src, err
		}
		out, err = json.Marshal(root)
		if err != nil {
			return src, err
		}
	} else {
		line := yamledit.FindCanvasLine(string(src))
		if line < 0 {
			prefix := "canvas:\n  serviceAssets: " + string(raw) + "\n"
			s := string(src)
			if strings.HasPrefix(s, "---\n") {
				s = "---\n" + prefix + s[4:]
			} else {
				s = prefix + s
			}
			out = []byte(s)
		} else {
			s, ok := yamledit.SetFieldRaw(string(src), line, []string{"serviceAssets"}, string(raw))
			if !ok {
				return src, fmt.Errorf("could not embed service references into canvas")
			}
			out = []byte(s)
		}
	}
	var check struct {
		Canvas struct {
			Assets map[string]string `yaml:"serviceAssets"`
		} `yaml:"canvas"`
	}
	if err = yaml.Unmarshal(out, &check); err != nil {
		return src, err
	}
	for ref, value := range assets {
		if check.Canvas.Assets[ref] != value {
			return src, fmt.Errorf("missing embedded asset %s", ref)
		}
	}
	return out, nil
}

type ServiceStatus struct {
	Reference string   `json:"ref"`
	Owners    []string `json:"owners"`
	Embedded  bool     `json:"embedded"`
	Problem   string   `json:"problem,omitempty"`
	Pack      string   `json:"pack,omitempty"`
	Recovery  string   `json:"recovery,omitempty"`
}

// AuditServices inspects every reference even if rendering would stop at the first missing pack.
func AuditServices(src []byte) ([]ServiceStatus, error) {
	doc, err := input.ParseAuthoredYAML(src)
	if err != nil {
		return nil, err
	}
	refs := map[string][]string{}
	add := func(ref, id string) {
		if strings.HasPrefix(ref, "cloud://") {
			refs[ref] = append(refs[ref], id)
		}
	}
	for name, n := range doc.Nodes {
		if n == nil {
			continue
		}
		add(n.Icon, name)
		scene.WalkPartTree(n.Parts, func(p *model.CompositePart) { add(p.Icon, p.ID) })
	}
	cache := provider.Resolver{}
	out := []ServiceStatus{}
	for _, ref := range slices.Sorted(maps.Keys(refs)) {
		r := ServiceStatus{Reference: ref, Owners: refs[ref]}
		slices.Sort(r.Owners)
		pack, _, parseErr := provider.ParseReference(ref)
		r.Pack = pack
		if parseErr != nil {
			r.Problem = parseErr.Error()
			r.Recovery = "Run isotopo cloud search and copy a versioned ref into icon."
		} else if doc.Canvas != nil && doc.Canvas.ServiceAssets[ref] != "" {
			r.Embedded = true
			if e := provider.CheckArtwork(ref, doc.Canvas.ServiceAssets[ref]); e != nil {
				r.Problem = e.Error()
				r.Recovery = "Restore this serviceAssets entry from a known good project."
			}
		} else if m, e := cache.Lookup(ref); e != nil {
			// Keep local paths out of reports that travel with the project.
			if errors.Is(e, fs.ErrNotExist) {
				r.Problem = "pack not installed"
				r.Recovery = "Import the " + pack + " ZIP in Studio or run isotopo cloud install <pack.zip>."
			} else {
				r.Problem = "cannot resolve service in " + pack
				r.Recovery = "Check the original archive with isotopo cloud check <pack.zip> and verify the ID with isotopo cloud search --provider " + pack + "."
			}
		} else if !m.Portable {
			r.Problem = "catalog-only artwork"
			r.Recovery = "Choose an embeddable service or use a text label."
		} else {
			r.Recovery = "Run isotopo design on the source and share project.isotopo.json for offline use."
		}
		out = append(out, r)
	}
	return out, nil
}
