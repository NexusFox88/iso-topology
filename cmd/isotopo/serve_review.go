package main

import (
	"encoding/json"
	"io"
	"net/http"

	"bytes"
	"github.com/NexusFox88/iso-topology/cmd/internal/playback"
	"github.com/NexusFox88/iso-topology/cmd/internal/review"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/engine"
	"github.com/NexusFox88/iso-topology/internal/render"
)

// No server paths, field snapshots or save handlers participate in a review.
func studioReview(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2*studioSourceLimit))
	if err != nil {
		http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		return
	}
	if r.URL.Query().Get("download") == "changes" {
		var pair struct{ Before, After, Expect json.RawMessage }
		d := json.NewDecoder(bytes.NewReader(data))
		d.DisallowUnknownFields()
		if d.Decode(&pair) != nil || d.Decode(new(any)) != io.EOF {
			http.Error(w, "expected two inline projects", 400)
			return
		}
		out, err := playback.Changes(r.Context(), pair.Before, pair.After, pair.Expect, versionString())
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		zip, err := bundleArchive(out.Files)
		if err != nil {
			http.Error(w, "cannot package replay", 500)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="changes.zip"`)
		w.Write(zip)
		return
	}
	result, drawings, err := review.CompareDrawings(r.Context(), data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	views := map[string][2]string{}
	for _, mode := range []string{"iso", "top"} {
		if r.Context().Err() != nil {
			return
		}
		var pair [2]string
		for i, d := range drawings {
			if mode == "top" {
				pair[i] = render.ReviewPlan(editing.DesignViewDocument(d, "top"))
				continue
			}
			scene, _ := engine.PreviewDesignWithReport(d, mode)
			if len(scene.Errors) == 0 {
				pair[i] = scene.SVG
			}
		}
		views[mode] = pair
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"result": result, "views": views})
}
