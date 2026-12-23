package editing

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// ReadingBundle supplements a complete overview. Views are transient projections
// of the same graph, never edited source or a replacement portable project.
// Coverage is based on original IDs/edge indexes, including parallel edges.
type ReadingBundle struct {
	Version        int                 `json:"version"`
	Width          float64             `json:"width"`
	ModelSHA256    string              `json:"model_sha256"`
	Complete       bool                `json:"complete"`
	Views          []ReadingView       `json:"views"`
	Nodes          map[string][]string `json:"node_coverage"`
	Edges          map[int][]string    `json:"edge_coverage"`
	UncoveredNodes []string            `json:"uncovered_nodes,omitempty"`
	UncoveredEdges []int               `json:"uncovered_edges,omitempty"`
	Limitations    []string            `json:"limitations,omitempty"`
}

type ReadingView struct {
	ID     string                   `json:"id"`
	Nodes  []string                 `json:"nodes"`
	Edges  []int                    `json:"edges"`
	SVG    string                   `json:"-"`
	Report diagnostics.RenderReport `json:"report"`
}

// BuildReadingBundle uses geometry/topology only. It tries small connected
// neighborhoods first, then uncovered edge pairs and isolated nodes. It never
// increases font sizes, removes architecture from the source, relaxes a port,
// or claims an unreadable view covers an object. Candidate count is bounded.
func BuildReadingBundle(doc *model.Document, width float64, evaluate func(*model.Document) (render.SceneResult, diagnostics.RenderReport)) (ReadingBundle, error) {
	if doc == nil || doc.Scene() == nil {
		return ReadingBundle{}, fmt.Errorf("reading views require a document")
	}
	if width < 160 || width > 10000 || math.IsNaN(width) || math.IsInf(width, 0) {
		return ReadingBundle{}, fmt.Errorf("reading width must be 160..10000")
	}
	encoded, err := json.Marshal(doc)
	if err != nil {
		return ReadingBundle{}, err
	}
	digest := sha256.Sum256(encoded)
	bundle := ReadingBundle{Version: 1, Width: width, ModelSHA256: hex.EncodeToString(digest[:]), Nodes: map[string][]string{}, Edges: map[int][]string{}}
	root := doc.Scene()
	if root.Shape != "composite" {
		return bundle, fmt.Errorf("reading views require a composite scene")
	}
	// Annotations refer to global screen coordinates. Until view-local annotation
	// adaptation exists, do not publish a misleading partial interpretation.

	var ids []string
	var walk func([]*model.CompositePart)
	walk = func(parts []*model.CompositePart) {
		for _, p := range parts {
			if p == nil {
				continue
			}
			ids = append(ids, p.ID)
			bundle.Nodes[p.ID] = nil
			walk(p.Parts)
		}
	}
	walk(root.Parts)
	for i, c := range root.Connectors {
		if c != nil {
			bundle.Edges[i] = nil
		}
	}
	if len(doc.Annotations) > 0 || len(root.Annotations) > 0 {
		bundle.UncoveredNodes = append(bundle.UncoveredNodes, ids...)
		for i, c := range root.Connectors {
			if c != nil {
				bundle.UncoveredEdges = append(bundle.UncoveredEdges, i)
			}
		}
		bundle.Limitations = []string{"Reading views do not yet adapt authored annotations; use the complete overview."}
		return bundle, nil
	}
	byID := map[string]*model.CompositePart{}
	var index func([]*model.CompositePart)
	index = func(parts []*model.CompositePart) {
		for _, p := range parts {
			if p != nil {
				byID[p.ID] = p
				index(p.Parts)
			}
		}
	}
	index(root.Parts)
	tried := map[string]bool{}
	accepted := map[string]bool{}
	endpoint := func(ref string) string { id, _, _ := model.SplitConnectorRef(ref); return id }
	attempts := 0
	try := func(requested []string) error {
		if attempts >= 128 || len(bundle.Views) >= 64 {
			return nil
		}
		selected := map[string]bool{}
		var include func(string)
		include = func(id string) {
			if selected[id] {
				return
			}
			selected[id] = true
			if p := byID[id]; p != nil {
				for _, child := range p.Parts {
					if child != nil {
						include(child.ID)
					}
				}
			}
		}
		for _, id := range requested {
			include(id)
		}
		keys := make([]string, 0, len(selected))
		for id := range selected {
			keys = append(keys, id)
		}
		sort.Strings(keys)
		key := strings.Join(keys, "\x00")
		if tried[key] {
			return nil
		}
		tried[key] = true
		attempts++
		view := scene.CloneDocParts(doc)
		var prune func([]*model.CompositePart) []*model.CompositePart
		prune = func(parts []*model.CompositePart) []*model.CompositePart {
			out := make([]*model.CompositePart, 0, len(parts))
			for _, p := range parts {
				if p == nil {
					continue
				}
				p.Parts = prune(p.Parts)
				if selected[p.ID] || len(p.Parts) > 0 {
					out = append(out, p)
					selected[p.ID] = true
				}
			}
			return out
		}
		view.Scene().Parts = prune(view.Scene().Parts)
		if view.Canvas != nil && len(view.Canvas.Scopes) > 0 {
			cv := *view.Canvas
			cv.Scopes = nil
			for _, s := range view.Canvas.Scopes {
				members := []string{}
				for _, id := range s.Members {
					if selected[id] {
						members = append(members, id)
					}
				}
				if len(members) > 0 {
					s.Members = members
					cv.Scopes = append(cv.Scopes, s)
				}
			}
			view.Canvas = &cv
		}
		var edges []int
		connectors := []*model.Connector{}
		for i, c := range root.Connectors {
			if c != nil && selected[endpoint(c.From)] && selected[endpoint(c.To)] {
				copy := *c
				connectors = append(connectors, &copy)
				edges = append(edges, i)
			}
		}
		view.Scene().Connectors = connectors
		result, e := DesignScene(view, DesignOptions{Width: width}, evaluate)
		if e != nil {
			return fmt.Errorf("reading view: %w", e)
		}
		if !readingViewAcceptable(result, width) && view.Canvas != nil && view.Canvas.IconMode != "" {
			// Presentation-only detail. Never rewrite project coordinates or
			// translate fixed world waypoints into an unrelated layout.
			// Keep the source rows first. Reflowing two zones side by side
			// can send a vertical replication link through the second title.
			for _, reflow := range []string{"", "row", "column"} {
				detail := serviceReadingView(view, reflow, width)
				if detail == nil {
					break
				}
				candidate, err := DesignScene(detail, DesignOptions{Width: width}, evaluate)
				if err == nil && readingViewAcceptable(candidate, width) {
					result = candidate
					break
				}
			}
		}
		if !readingViewAcceptable(result, width) {
			return nil
		}
		covered := make([]string, 0, len(selected))
		for _, id := range ids {
			if selected[id] {
				covered = append(covered, id)
			}
		}
		identity, _ := json.Marshal(struct {
			Nodes []string
			Edges []int
		}{covered, edges})
		hash := sha256.Sum256(identity)
		id := "detail-" + hex.EncodeToString(hash[:8])
		if accepted[id] {
			return nil
		}
		accepted[id] = true
		bundle.Views = append(bundle.Views, ReadingView{ID: id, Nodes: covered, Edges: edges, SVG: result.Scene.SVG, Report: result.Report})
		for _, node := range covered {
			bundle.Nodes[node] = append(bundle.Nodes[node], id)
		}
		for _, edge := range edges {
			bundle.Edges[edge] = append(bundle.Edges[edge], id)
		}
		return nil
	}
	// Authored order, never service-name classification or scenario templates.
	for _, id := range ids {
		if len(byID[id].Parts) > 0 {
			continue
		}
		selected := []string{id}
		seen := map[string]bool{id: true}
		for _, c := range root.Connectors {
			if c == nil {
				continue
			}
			neighbor := ""
			if endpoint(c.From) == id {
				neighbor = endpoint(c.To)
			} else if endpoint(c.To) == id {
				neighbor = endpoint(c.From)
			}
			if neighbor != "" && !seen[neighbor] && len(selected) < 4 {
				seen[neighbor] = true
				selected = append(selected, neighbor)
			}
		}
		if e := try(selected); e != nil {
			return bundle, e
		}
	}
	for i, c := range root.Connectors {
		if c != nil && len(bundle.Edges[i]) == 0 {
			if e := try([]string{endpoint(c.From), endpoint(c.To)}); e != nil {
				return bundle, e
			}
		}
	}
	for _, id := range ids {
		if len(bundle.Nodes[id]) == 0 {
			if e := try([]string{id}); e != nil {
				return bundle, e
			}
		}
	}
	for _, id := range ids {
		if len(bundle.Nodes[id]) == 0 {
			bundle.UncoveredNodes = append(bundle.UncoveredNodes, id)
		}
	}
	for i, c := range root.Connectors {
		if c != nil && len(bundle.Edges[i]) == 0 {
			bundle.UncoveredEdges = append(bundle.UncoveredEdges, i)
		}
	}
	bundle.Complete = len(bundle.UncoveredNodes) == 0 && len(bundle.UncoveredEdges) == 0
	if !bundle.Complete {
		bundle.Limitations = append(bundle.Limitations, "Some objects lack a verified readable detail. The overview and editable project retain the complete graph; inspect uncovered IDs and edge indexes.")
	}
	if attempts >= 128 || len(bundle.Views) >= 64 {
		bundle.Limitations = append(bundle.Limitations, "The bounded reading-view search reached its limit.")
	}
	return bundle, nil
}

const maxReadingHeight = 1440

func serviceReadingView(view *model.Document, reflow string, width float64) *model.Document {
	for _, c := range view.Scene().Connectors {
		if len(c.Waypoints) > 0 || len(c.Waypoints3D)+len(c.PlanWaypoints) > 0 || c.Bend != nil {
			return nil
		}
	}
	result := scene.CloneDocParts(view)
	cv := *view.Canvas
	cv.Projection = "top"
	// Preserve vertical links on wide displays. Extend the viewBox
	// horizontally when fitting its width would create a too-tall detail.
	// One percent headroom accounts for integer SVG dimensions.
	cv.AspectRatio = width / (maxReadingHeight * 0.99)
	cv.Padding = 12
	result.Canvas = &cv
	if reflow == "" {
		return result
	}
	gap, pad := 1.5, 1.35
	rule := func() *model.Layout { return &model.Layout{Mode: reflow, Gap: &gap, Padding: &pad} }
	result.Scene().Layout = rule()
	scene.WalkParts(result, func(p *model.CompositePart) {
		p.Offset, p.Position, p.Place = nil, nil, nil
		if len(p.Parts) > 0 {
			p.Geom = nil
			p.Layout = rule()
		}
	})
	return result
}

func readingViewAcceptable(r DesignResult, width float64) bool {
	display := r.Report.Display
	if len(r.Scene.Errors) > 0 || display == nil || len(display.Targets) == 0 || display.UnmeasuredText > 0 || display.Targets[0].MinimumEmPX < 12 || display.SVGHeight*width/display.SVGWidth > maxReadingHeight {
		return false
	}
	for _, defect := range r.Report.Defects {
		if strings.Contains(defect.Kind, "unresolved") || strings.HasPrefix(defect.Kind, "service-") || defect.Kind == "plan-label-fit" || defect.Kind == "plan-label-placement" {
			return false
		}
	}
	for defect, count := range r.defects {
		if count > 0 && defect.Kind != "crossing" {
			return false
		}
	}
	for _, caption := range r.Report.ScreenLabels {
		if caption.TextMetrics != "shaped-ink" {
			return false
		}
	}
	return true
}
