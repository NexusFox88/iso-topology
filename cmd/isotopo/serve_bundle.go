package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/NexusFox88/iso-topology/cmd/internal/handoff"
)

// Both requests use inline source only. The download is bound to the exact
// manifest approved in the preview, including the optional focus route.
func studioBundle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]) != "application/json" {
		http.Error(w, "expected application/json", 415)
		return
	}
	var request struct {
		Views     *string           `json:"views"`
		Project   json.RawMessage   `json:"project"`
		Selection handoff.Selection `json:"selection"`
		Note      string            `json:"note"`
		Approved  string            `json:"approved"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, studioSourceLimit))
	d.DisallowUnknownFields()
	if d.Decode(&request) != nil || d.Decode(new(any)) != io.EOF {
		http.Error(w, "expected a project and optional route", 400)
		return
	}
	opts := handoff.Options{Version: versionString(), Selection: request.Selection, Note: request.Note}
	if request.Views != nil {
		opts.Views = []byte(*request.Views)
	}
	b, err := handoff.Build(r.Context(), request.Project, opts)
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	revision := fmt.Sprintf("%x", sha256.Sum256(b.Files["manifest.json"]))
	if request.Approved == "" {
		suffix := ".svg"
		if len(b.Manifest.Path) > 0 {
			suffix = "-focus.svg"
		}
		w.Header().Set("Content-Type", "application/json")
		named := map[string]string{}
		for name := range b.Manifest.Audiences {
			named[name] = string(b.Files["view-"+name+".svg"])
		}
		json.NewEncoder(w).Encode(map[string]any{
			"named":   named,
			"locator": string(b.Files["views.html"]), "revision": revision, "manifest": b.Manifest, "links": b.Manifest.Views["top"].Connections(),
			"iso": string(b.Files["iso"+suffix]), "top": string(b.Files["top"+suffix]),
		})
		return
	}
	if revision != request.Approved {
		http.Error(w, "Export changed. Preview the current version again.", 409)
		return
	}
	data, err := bundleArchive(b.Files)
	if err != nil {
		http.Error(w, "Could not prepare ZIP", 500)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="architecture.zip"`)
	w.Write(data)
}

func bundleArchive(files map[string][]byte) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		entry, err := z.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err = entry.Write(files[name]); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
