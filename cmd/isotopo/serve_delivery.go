package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/cmd/internal/delivery"
)

// Only the saved revision may be handed off. Never accept a client-selected
// path or an unbound draft. Serialize pointer publication with file saves.
func studioDelivery(path string, saves *sync.Mutex) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		read := func() ([]byte, bool) {
			b, e := os.ReadFile(path)
			if e != nil || studioFileTag(b) != r.Header.Get("If-Match") {
				http.Error(w, "Save the current project and try again.", http.StatusPreconditionFailed)
				return nil, false
			}
			return b, true
		}
		data, ok := read()
		if !ok {
			return
		}
		root := path + ".exports"
		if info, err := os.Lstat(root); err == nil && !info.IsDir() {
			http.Error(w, "Choose another project name. The export directory is occupied.", 409)
			return
		}
		tx, e := delivery.Begin(root)
		if e != nil {
			http.Error(w, e.Error(), 409)
			return
		}
		p, e := iso.ParseDesignProject(data)
		if e != nil {
			http.Error(w, e.Error(), 422)
			return
		}
		doc, e := loadDocument(p.Format, []byte(p.Source))
		if e == nil {
			_, _, e = tx.Reconcile(nil, data, p.Format, []byte(p.Source), doc, &iso.DesignOptions{Previous: &p.State}, false)
			if e == nil {
				e = delivery.CheckInput(doc, nil)
			}
		}
		if e != nil {
			http.Error(w, e.Error(), 422)
			return
		}
		result, e := iso.DesignScene(doc, iso.DesignOptions{Previous: &p.State})
		if e != nil {
			http.Error(w, e.Error(), 422)
			return
		}
		saves.Lock()
		defer saves.Unlock()
		if _, ok = read(); !ok {
			return
		}
		if p.Format != "d2" {
			result.Issues = append(result.Issues, iso.UnknownKeyIssues([]byte(p.Source))...)
		}
		rev, e := tx.Commit(r.Context(), doc, result, p.Format, []byte(p.Source), nil)
		if e != nil {
			http.Error(w, e.Error(), 422)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"revision": rev.Revision, "parts": len(rev.Graph.Nodes), "edges": len(rev.Graph.Edges), "directory": filepath.Join(filepath.Base(root), rev.Revision)})
	}
}

// The browser receives only a proposal. Applying it uses normal Studio
// history. Saving and handing off always check the on-disk version again.
func studioRequirements(path, format string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw, e := os.ReadFile(path)
		if e != nil {
			http.Error(w, e.Error(), 422)
			return
		}
		c, e := delivery.ProjectContract(raw)
		if e != nil || c == nil || c.Digest != r.Header.Get("X-Requirements") {
			http.Error(w, "Project requirements changed. Reopen the project.", 409)
			return
		}
		src, e := readStudioBody(w, r)
		if e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		doc, e := loadDocument(format, src)
		if e != nil {
			http.Error(w, e.Error(), 422)
			return
		}
		report := c.Check(doc)
		out := map[string]any{"report": report, "origins": c.Origins()}
		if opts := studioDesignOptions(r); len(report.Problems) > 0 && opts != nil {
			proposed, check, err := c.Candidate(format, src, doc, opts.Previous, true)
			if err == nil && len(check.Repaired) > 0 {
				next, err := loadDocument(format, proposed)
				if err == nil && delivery.CheckInput(next, nil) == nil {
					result, err := iso.DesignScene(next, *opts)
					if err == nil && delivery.CheckSavedWidth(*opts, result) == nil && delivery.CheckScene(delivery.Inventory(next), result) == nil {
						out["source"] = string(proposed)
						out["added"] = check.Repaired
					}
				}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	}
}
