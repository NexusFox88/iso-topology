package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"

	iso "github.com/NexusFox88/iso-topology"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/meshasset"
)

func readNodeAppearanceAsset(path string) (meshasset.Asset, error) {
	file, err := os.Open(path)
	if err != nil {
		return meshasset.Asset{}, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, nodecraft.MaxResultBytes*2+1))
	if err != nil {
		return meshasset.Asset{}, err
	}
	if len(data) > nodecraft.MaxResultBytes*2 {
		return meshasset.Asset{}, fmt.Errorf("asset file exceeds size limit")
	}
	var asset meshasset.Asset
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err = decoder.Decode(&asset); err != nil {
		return asset, err
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return asset, fmt.Errorf("asset file must contain one JSON object")
	}
	_, err = asset.Decode(meshasset.Limits{})
	return asset, err
}

type appearanceNodeContext struct {
	ID         string          `json:"id"`
	Label      string          `json:"label,omitempty"`
	Shape      string          `json:"shape"`
	Role       string          `json:"role,omitempty"`
	Parent     string          `json:"parent,omitempty"`
	Appearance *iso.Appearance `json:"appearance,omitempty"`
	Style      *iso.Style      `json:"style,omitempty"`
	Geom       *iso.Geom       `json:"geom,omitempty"`
}

func appearanceContext(doc *iso.Document, id string) (appearanceNodeContext, bool) {
	if n := doc.Nodes[id]; n != nil {
		return appearanceNodeContext{ID: id, Label: n.Label, Shape: n.Shape, Role: n.Role, Appearance: n.Appearance, Style: n.Style, Geom: n.Geom}, true
	}
	if p := scene.FindPart(doc, id); p != nil {
		return appearanceNodeContext{ID: id, Label: p.Label, Shape: p.Shape, Role: p.Role, Parent: scene.ParentOf(doc, id), Appearance: p.Appearance, Style: p.Style, Geom: p.Geom}, true
	}
	return appearanceNodeContext{}, false
}

// Inspection returns bounded editable data, never invokes the builder and never
// writes files. Source metadata is not executable on project load or preview.
func inspectNodeAppearance(source, format, id, assetFile string) (string, error) {
	result := map[string]any{"generation": "only on an explicit build/apply with a recipe; opening and rendering reuse saved geometry"}
	var asset *meshasset.Asset
	if assetFile != "" {
		if source != "" || id != "" {
			return "", fmt.Errorf("inspect accepts either asset_file or dsl and node")
		}
		a, err := readNodeAppearanceAsset(assetFile)
		if err != nil {
			return "", err
		}
		asset = &a
	} else {
		if source == "" || id == "" {
			return "", fmt.Errorf("inspect requires asset_file or dsl and node")
		}
		if len(source) > 32<<20 {
			return "", fmt.Errorf("diagram source exceeds size limit")
		}
		if format == "" {
			format = "yaml"
		}
		doc, err := iso.LoadInput(context.Background(), format, []byte(source), iso.LayoutDagre)
		if err != nil {
			return "", err
		}
		node, ok := appearanceContext(doc, id)
		if !ok {
			return "", fmt.Errorf("node %q not found", id)
		}
		result["node"] = node
		result["theme"] = doc.Theme
		if node.Parent != "" {
			if parent, ok := appearanceContext(doc, node.Parent); ok {
				result["parent"] = parent
			}
		}
		var edges []*iso.Connector
		peers := map[string]bool{}
		// All authored connections are inspected; no routing or layout mutation occurs.
		names := make([]string, 0, len(doc.Nodes))
		for name := range doc.Nodes {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			n := doc.Nodes[name]
			if n == nil {
				continue
			}
			for _, edge := range n.Connectors {
				if edge == nil {
					continue
				}
				from, to := model.EdgeEndpointBase(edge.From), model.EdgeEndpointBase(edge.To)
				if from == id || to == id {
					edges = append(edges, edge)
					if from != id {
						peers[from] = true
					}
					if to != id {
						peers[to] = true
					}
				}
			}
		}
		result["connections"] = edges
		peerIDs := make([]string, 0, len(peers))
		for peer := range peers {
			peerIDs = append(peerIDs, peer)
		}
		sort.Strings(peerIDs)
		neighbors := make([]appearanceNodeContext, 0, len(peerIDs))
		for _, peer := range peerIDs {
			if n, ok := appearanceContext(doc, peer); ok {
				neighbors = append(neighbors, n)
			}
		}
		result["neighbors"] = neighbors
		if node.Appearance != nil && node.Appearance.Assembly != nil {
			result["current"] = map[string]any{"kind": "assembly", "assembly": node.Appearance.Assembly, "rebuild": "bounded geometry resolves on size edits; no executable recipe"}
			encoded, err := json.Marshal(result)
			return string(encoded), err
		}
		if node.Appearance != nil {
			a, ok := doc.Assets[node.Appearance.Asset]
			if !ok {
				return "", fmt.Errorf("node appearance resource is missing")
			}
			asset = &a
		}
	}
	if asset == nil {
		result["current"] = map[string]any{"kind": "basic", "editable_recipe": false}
	} else {
		m, err := asset.Decode(meshasset.Limits{})
		if err != nil {
			return "", err
		}
		current := map[string]any{"kind": "model", "asset_id": asset.ID(), "name": asset.Name, "size": m.Size(), "triangles": len(m.Triangles), "editable_recipe": asset.Recipe != nil}
		if asset.Recipe != nil {
			current["recipe"] = asset.Recipe
			current["runtime_matches"] = asset.Recipe.RuntimeSHA256 == nodecraft.RuntimeSHA256
		}
		result["current"] = current
	}
	encoded, err := json.Marshal(result)
	return string(encoded), err
}
