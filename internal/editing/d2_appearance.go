package editing

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/NexusFox88/iso-topology/internal/d2input"
	"github.com/NexusFox88/iso-topology/internal/input"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/meshasset"
)

func applyD2Appearance(src []byte, op EditOp) ([]byte, error) {
	if op.ID == "" {
		return src, fmt.Errorf("node appearance requires a target")
	}
	meta, body, err := input.ReadD2Appearances(src)
	if err != nil {
		return src, err
	}
	doc, err := input.LoadInput(context.Background(), "d2", src, d2input.LayoutDagre)
	if err != nil {
		return src, err
	}
	target := scene.FindPart(doc, op.ID)
	if target == nil {
		return src, fmt.Errorf("D2 node %q not found", op.ID)
	}
	if model.IsContainerShape(target.Shape) || target.Shape == "iso_text" || target.Shape == "title" || target.Shape == "composite" {
		return src, fmt.Errorf("node appearance requires an atomic solid")
	}
	raw := op.Fields["asset"]
	if assembly := op.Fields["assembly"]; assembly != "" {
		if raw != "" {
			return src, fmt.Errorf("choose assembly or asset")
		}
		var a meshasset.Assembly
		decoder := json.NewDecoder(bytes.NewBufferString(assembly))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&a); err != nil {
			return src, err
		}
		var extra any
		if decoder.Decode(&extra) != io.EOF {
			return src, fmt.Errorf("assembly requires one JSON object")
		}
		if meta.Nodes == nil {
			meta.Nodes = map[string]model.Appearance{}
		}
		meta.Nodes[op.ID] = model.Appearance{Assembly: &a}
	} else if raw == "" {
		if _, exists := meta.Nodes[op.ID]; !exists {
			return src, nil
		}
		delete(meta.Nodes, op.ID)
	} else {
		var a meshasset.Asset
		if err := json.Unmarshal([]byte(raw), &a); err != nil {
			return src, fmt.Errorf("invalid node appearance asset: %w", err)
		}
		if _, err := a.Decode(meshasset.Limits{}); err != nil {
			return src, err
		}
		if meta.Assets == nil {
			meta.Assets = meshasset.Library{}
		}
		if meta.Nodes == nil {
			meta.Nodes = map[string]model.Appearance{}
		}
		if old, ok := meta.Assets[a.ID()]; ok {
			if a.Name == "" {
				a.Name = old.Name
			}
			if a.Recipe == nil {
				a.Recipe = old.Recipe
			}
		}
		meta.Assets[a.ID()] = a
		meta.Nodes[op.ID] = model.Appearance{Asset: a.ID()}
	}
	encoded, err := json.Marshal(meta)
	if err != nil {
		return src, err
	}
	if len(encoded)+len(input.D2AppearancePrefix) > input.D2AppearanceLimit {
		return src, fmt.Errorf("D2 node appearance resources exceed size limit")
	}
	out := append([]byte(input.D2AppearancePrefix), encoded...)
	out = append(out, '\n')
	out = append(out, body...)
	if _, err := input.LoadInput(context.Background(), "d2", out, d2input.LayoutDagre); err != nil {
		return src, fmt.Errorf("node appearance was not applied: %w", err)
	}
	return out, nil
}
