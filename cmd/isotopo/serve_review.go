package main

import (
	"encoding/json"
	"io"
	"net/http"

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
