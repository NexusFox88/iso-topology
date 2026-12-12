package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"

	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
	"github.com/NexusFox88/iso-topology/iso25d"
	"github.com/NexusFox88/iso-topology/meshasset"
)

const studioSourceLimit = 32 << 20

type appearanceChange struct {
	Assembly json.RawMessage   `json:"assembly,omitempty"`
	Node     string            `json:"node"`
	Preset   string            `json:"preset,omitempty"`
	GLB      string            `json:"glb,omitempty"`
	Name     string            `json:"name,omitempty"`
	Reset    bool              `json:"reset,omitempty"`
	Fields   map[string]string `json:"fields,omitempty"`
}

func (change appearanceChange) operation() (isotopo.EditOp, error) {
	if len(change.Name) > 256 {
		return isotopo.EditOp{}, fmt.Errorf("model name exceeds 256 bytes")
	}
	n := 0
	if len(change.Assembly) > 0 {
		n++
	}
	if change.Preset != "" {
		n++
	}
	if change.GLB != "" {
		n++
	}
	if change.Reset {
		n++
	}
	if n != 1 || change.Node == "" {
		return isotopo.EditOp{}, fmt.Errorf("choose one node appearance")
	}
	if len(change.Assembly) > 0 {
		return isotopo.EditOp{Kind: "set-appearance", Target: "node", ID: change.Node, Fields: map[string]string{"assembly": string(change.Assembly)}}, nil
	}
	var a meshasset.Asset
	var err error
	if change.Preset != "" {
		a, err = nodecraft.Builtin(change.Preset)
	}
	if change.GLB != "" {
		if len(change.GLB) > base64.StdEncoding.EncodedLen(nodecraft.MaxResultBytes) {
			return isotopo.EditOp{}, fmt.Errorf("model file exceeds 8 MiB")
		}
		b, e := base64.StdEncoding.Strict().DecodeString(change.GLB)
		if e != nil {
			return isotopo.EditOp{}, fmt.Errorf("invalid model file")
		}
		a, err = meshasset.NewAsset(b, change.Name, meshasset.Limits{Bytes: nodecraft.MaxResultBytes})
	}
	if err != nil {
		return isotopo.EditOp{}, err
	}
	encoded := ""
	if !change.Reset {
		b, e := json.Marshal(a)
		if e != nil {
			return isotopo.EditOp{}, e
		}
		encoded = string(b)
	}
	return isotopo.EditOp{Kind: "set-appearance", Target: "node", ID: change.Node, Fields: map[string]string{"asset": encoded}}, nil
}
func readStudioBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	return io.ReadAll(http.MaxBytesReader(w, r.Body, studioSourceLimit))
}

var appearanceCatalogOnce sync.Once
var appearanceCatalog []byte
var appearanceCatalogErr error

func studioAppearanceCatalog(w http.ResponseWriter, r *http.Request) {
	appearanceCatalogOnce.Do(func() {
		var rows []map[string]any
		for _, p := range nodecraft.Presets() {
			a, e := nodecraft.Builtin(p.ID)
			if e != nil {
				appearanceCatalogErr = e
				return
			}
			m, e := a.Decode(meshasset.Limits{})
			if e != nil {
				appearanceCatalogErr = e
				return
			}
			svg, e := iso25d.RenderModel(iso25d.ConvertOpts{Model: m})
			if e != nil {
				appearanceCatalogErr = e
				return
			}
			rows = append(rows, map[string]any{"id": p.ID, "name": p.Name, "name_zh": p.NameZH, "asset_id": a.ID(), "thumbnail": "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))})
		}
		appearanceCatalog, appearanceCatalogErr = json.Marshal(rows)
	})
	if appearanceCatalogErr != nil {
		http.Error(w, "Node appearances are unavailable", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(appearanceCatalog)
}

// D2 uses its source editor for architecture fields. Offer only the supported
// appearance operation, instead of showing YAML controls that cannot be saved.
func studioD2AppearanceFields(w http.ResponseWriter, source []byte, id string) {
	doc, err := loadDocument("d2", source)
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	var node *isotopo.CompositePart
	var walk func([]*isotopo.CompositePart)
	walk = func(parts []*isotopo.CompositePart) {
		for _, p := range parts {
			if p != nil {
				if p.ID == id {
					node = p
				}
				walk(p.Parts)
			}
		}
	}
	for _, n := range doc.Nodes {
		if n != nil {
			walk(n.Parts)
		}
	}
	if node == nil {
		http.Error(w, "D2 node not found", 422)
		return
	}
	eligible := len(node.Parts) == 0 && node.Shape != "group" && node.Shape != "boundary" && node.Shape != "composite" && node.Shape != "iso_text" && node.Shape != "title"
	var current any
	if node.Appearance != nil {
		if a, ok := doc.Assets[node.Appearance.Asset]; ok {
			current = studioAppearanceSummary(a)
		}
		if node.Appearance.Assembly != nil {
			current = map[string]any{"kind": "assembly", "name": "Parametric assembly", "assembly": node.Appearance.Assembly}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"fields": []any{}, "appearance_editable": eligible, "appearance": current})
}

func studioAppearanceSummary(asset meshasset.Asset) map[string]string {
	result := map[string]string{"asset_id": asset.ID(), "name": asset.Name}
	if asset.Recipe != nil {
		result["brief"] = asset.Recipe.Brief
	}
	return result
}
