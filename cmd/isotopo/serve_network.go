package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/NexusFox88/iso-topology/network"
	"github.com/NexusFox88/iso-topology/network/drawing"
	"github.com/NexusFox88/iso-topology/studio"
	"gopkg.in/yaml.v3"
)

func networkFile(name string) bool {
	lower := strings.ToLower(name)
	if !strings.HasSuffix(lower, ".network.yaml") && !strings.HasSuffix(lower, ".network.yml") {
		return false
	}
	// A general architecture drawing may already use this filename.
	data, err := readInventory(name)
	if err != nil {
		return false
	}
	var fields map[string]yaml.Node
	return yaml.Unmarshal(data, &fields) == nil && fields["racks"].Kind != 0 && fields["nodes"].Kind == 0
}

// Embed only JSON-escaped data in the inert script element. The viewer also
// works from file: with no remote requests or write endpoints.
func networkPage(packet *drawing.Packet, live bool) ([]byte, error) {
	page, err := studio.Assets.ReadFile("network.html")
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(struct {
		Live   bool            `json:"live"`
		Packet *drawing.Packet `json:"packet"`
	}{live, packet})
	if err != nil {
		return nil, err
	}
	return bytes.Replace(page, []byte("<!--packet-->"), data, 1), nil
}

func networkStudio(path string) (http.Handler, error) {
	load := func() (*drawing.Packet, error) {
		data, err := readInventory(path)
		if err != nil {
			return nil, err
		}
		inv, err := network.Parse(data)
		if err != nil {
			return nil, err
		}
		q := drawing.Request{Source: string(data)}
		if len(inv.Cables) > 0 {
			q.Focus = inv.Cables[0].ID
		}
		return drawing.Preview(q)
	}
	if _, err := load(); err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		p, err := load()
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		page, err := networkPage(p, true)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	mux.HandleFunc("POST /api/network", func(w http.ResponseWriter, r *http.Request) {
		if strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]) != "application/json" {
			http.Error(w, "expected application/json", 415)
			return
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 6*network.MaxBytes+4096))
		d.DisallowUnknownFields()
		var req drawing.Request
		if err := d.Decode(&req); err != nil || d.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid network preview", 400)
			return
		}
		p, err := drawing.Preview(req)
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(p)
	})
	return http.NewCrossOriginProtection().Handler(mux), nil
}

func networkExport(p *drawing.Packet) (map[string][]byte, error) {
	html, err := networkPage(p, false)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{"index.html": html, "current.network.yaml": []byte(p.Request.Source)}
	if p.Proposal != "" {
		files["proposed.network.yaml"] = []byte(p.Proposal)
	}
	for _, stage := range p.Stages {
		prefix := stage.Name + "-"
		for key, svg := range stage.SVG {
			files[prefix+key+".svg"] = []byte(svg)
		}
		files[prefix+"schedule.csv"] = []byte(stage.Schedule)
		if stage.Impact != nil {
			data, err := json.MarshalIndent(stage.Impact, "", "  ")
			if err != nil {
				return nil, fmt.Errorf("impact: %w", err)
			}
			files[prefix+"impact.json"] = append(data, '\n')
		}
	}
	return files, nil
}
