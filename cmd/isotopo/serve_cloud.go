package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"

	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/provider"
)

// Only accept local file bytes from Studio. Never open a user-provided path.
func studioPack(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Content-Type") != "application/zip" || r.Header.Get("X-Isotopo-Import") != "pack" {
		http.Error(w, "expected a Studio ZIP upload", 415)
		return
	}
	file, err := os.CreateTemp("", "isotopo-services-*.zip")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer os.Remove(file.Name())
	_, err = io.Copy(file, http.MaxBytesReader(w, r.Body, 26<<20))
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		http.Error(w, "invalid archive transfer (limit 26 MiB)", 400)
		return
	}
	fn := provider.Load
	if r.URL.Query().Get("install") == "1" {
		fn = provider.Install
	}
	pack, err := fn(file.Name())
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"key": pack.Key(), "source": pack.Source, "license": pack.License, "count": len(pack.Services), "portable": pack.Portable})
}

func studioComponent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Source    string          `json:"source"`
		Group     string          `json:"group"`
		Component json.RawMessage `json:"component"`
		Label     string          `json:"label"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, studioSourceLimit)).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if req.Group != "" {
		c, err := editing.ExportComponent([]byte(req.Source), req.Group)
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(c)
		return
	}
	out, ids, err := editing.InsertComponent([]byte(req.Source), req.Component, req.Label)
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"source": string(out), "ids": ids})
}
