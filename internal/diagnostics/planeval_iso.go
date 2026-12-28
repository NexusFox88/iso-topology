package diagnostics

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/d2input"
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/routing"
	scenepkg "github.com/NexusFox88/iso-topology/internal/scene"
)

// IsoRealRoutes (LEGACY, kept as the parity reference) renders the scene
// isometrically and parses each connector's real WORLD route from its
// data-route attribute, keyed by connector index. Straight-routed connectors
// emit no data-route and are simply absent.
func IsoRealRoutes(n *model.Node, theme *model.Theme, canvas *model.Canvas) map[int][][2]float64 {
	cv := &model.Canvas{}
	if canvas != nil {
		c := *canvas
		cv = &c
	}
	cv.Projection = "iso" // force iso even if the document asked for top
	svg := render.RenderWithCanvas(n, theme, cv, nil)

	return IsoRoutesFromSVG(svg)
}

func IsoRoutesFromSVG(svg string) map[int][][2]float64 {
	out := map[int][][2]float64{}
	dec := xml.NewDecoder(strings.NewReader(svg))
	for {
		token, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil // malformed output must not yield a partial route inventory
		}
		el, ok := token.(xml.StartElement)
		if !ok || el.Name.Local != "path" {
			continue
		}
		var index, route string
		for _, attr := range el.Attr {
			switch attr.Name.Local {
			case "data-connector":
				index = attr.Value
			case "data-route":
				route = attr.Value
			}
		}
		ci, err := strconv.Atoi(index)
		if err != nil {
			continue
		}
		var pts [][2]float64
		for _, corner := range strings.Fields(route) {
			f := strings.Split(corner, ",")
			if len(f) != 4 {
				continue
			}
			wx, e1 := strconv.ParseFloat(f[2], 64)
			wy, e2 := strconv.ParseFloat(f[3], 64)
			if e1 == nil && e2 == nil {
				pts = append(pts, [2]float64{wx, wy})
			}
		}
		if len(pts) >= 2 {
			out[ci] = pts
		}
	}
	return out
}

// EvaluateIsoText parses a document and scores the iso engine's real routing.
func EvaluateIsoText(format string, src []byte) (*quality.PlanReport, error) {
	doc, err := input.LoadInput(context.Background(), format, src, d2input.LayoutDagre)
	if err != nil {
		return nil, err
	}
	scene := doc.Scene()
	if scene == nil {
		return nil, fmt.Errorf("document has no scene to evaluate")
	}
	return EvaluateIso(scene, doc.Theme, doc.Canvas), nil
}

// IsoCollectedRoutes renders the scene isometrically with the in-memory
// collector and returns each connector's world route keyed by connector
// index. orthoOnly restricts the result to orthogonal routes — exactly the
// connectors that serialize a data-route attribute, i.e. the legacy regex
// path's coverage; the parity tests lean on that equivalence.
//
// Coordinates are quantized through quantRoute to the same 3-decimal
// precision the data-route attribute carries, so the collector-backed scores
// reproduce the historical regex-parsed scores bit-for-bit on the shared
// coverage instead of drifting by serialization rounding.
func IsoCollectedRoutes(n *model.Node, theme *model.Theme, canvas *model.Canvas, orthoOnly bool) map[int][][2]float64 {
	cv := &model.Canvas{}
	if canvas != nil {
		c := *canvas
		cv = &c
	}
	cv.Projection = "iso" // force iso even if the document asked for top
	_, routes := render.RenderWithRouteObservation(n, theme, cv, nil, true)

	return isoObservedRoutes(routes, orthoOnly)
}

func isoObservedRoutes(routes []routing.ConnectorRoute, orthoOnly bool) map[int][][2]float64 {
	out := map[int][][2]float64{}
	for _, r := range routes {
		// orthogonal2 serializes data-route just like orthogonal, so it is
		// inside the legacy regex path's coverage too.
		if orthoOnly && r.Routing != "orthogonal" && r.Routing != "orthogonal2" {
			continue
		}
		if len(r.World) < 2 {
			continue
		}
		pts := make([][2]float64, len(r.World))
		for i, p := range r.World {
			pts[i] = [2]float64{render.QuantRoute(p[0]), render.QuantRoute(p[1])}
		}
		out[r.Index] = pts
	}
	return out
}

// isoRouteSource selects where evaluateIsoWith gets the engine's real routes.
type isoRouteSource int

const (
	// RouteSourceCollector — the in-memory collector, full coverage
	// (orthogonal + straight + bezier). The production source.
	RouteSourceCollector isoRouteSource = iota
	// RouteSourceCollectorOrtho — the collector restricted to orthogonal
	// routes: the exact coverage of the legacy regex path (parity tests).
	RouteSourceCollectorOrtho
	// RouteSourceRegex — the legacy data-route regex parse, kept as the
	// historical reference implementation.
	RouteSourceRegex
)

// IsoReport is the iso scorecard: the shared PlanReport plus iso-only extras.
type IsoReport struct {
	*quality.PlanReport
	// LeafNodeOverlaps counts overlapping LEAF-footprint pairs — the exact
	// metric EvaluatePlan publishes as NodeOverlaps — so iso and plan reports
	// can be compared under one overlap definition. The embedded NodeOverlaps
	// keeps its iso-specific meaning (distinct top-level parts including
	// group slabs) untouched.
	LeafNodeOverlaps int `json:"leaf_node_overlaps"`
	// BodyOcclusions (WS-H) counts nodes whose projected silhouette a nearer
	// (later-painted) body covers beyond bodyOcclusionThreshold — see
	// BodyOcclusions in occlusion.go. Iso-only, height-induced.
	BodyOcclusions int `json:"body_occlusions"`
}

// EvaluateIso scores the scene using the engine's real connector routes:
// orthogonal, straight AND bezier geometry all come from the in-memory
// collector, so the score measures exactly what is painted. Node footprints
// are the same applyLayout output.
func EvaluateIso(n *model.Node, theme *model.Theme, canvas *model.Canvas) *quality.PlanReport {
	return EvaluateIsoReport(n, theme, canvas).PlanReport
}

// EvaluateIsoReport is EvaluateIso plus the iso-only extras (see IsoReport).
func EvaluateIsoReport(n *model.Node, theme *model.Theme, canvas *model.Canvas) *IsoReport {
	return EvaluateIsoWith(n, theme, canvas, RouteSourceCollector)
}

// EvaluateIsoWith is the shared evaluator body; src picks the route source so
// the parity tests can score the SAME scene through the legacy regex path,
// the coverage-matched collector path, and the full collector path.
func EvaluateIsoWith(n *model.Node, theme *model.Theme, canvas *model.Canvas, src isoRouteSource) *IsoReport {
	return evaluateIsoWithDefects(n, theme, canvas, src, nil)
}

func evaluateIsoWithDefects(n *model.Node, theme *model.Theme, canvas *model.Canvas, src isoRouteSource, defects quality.VisualDefects) *IsoReport {
	return evaluateIsoObserved(n, theme, canvas, src, defects, nil)
}

// isoScoreGeometry uses submitted world paths whenever every connector
// has one. With partial coverage the other routes still depend on the whole
// plan, including earlier connectors, so retain the full plan fallback.
func isoScoreGeometry(n *model.Node, theme *model.Theme, canvas *model.Canvas, real map[int][][2]float64) ([]geometry.PlanRect, []scenepkg.PlanEdge) {
	if n != nil && len(real) == len(n.Connectors) && (canvas == nil || canvas.Routing != "negotiated") {
		resolved, rects := layout.ResolvedPlanGeometry(n, theme, canvas)
		_, edges := routing.PlanEndpoints(resolved, rects)
		complete := true
		for i := range edges {
			path, ok := real[edges[i].Ci]
			if !ok {
				complete = false
				break
			}
			edges[i].Pts = path
		}
		if complete {
			return rects, edges
		}
	}
	rects, _, edges := render.BuildPlanModel(n, theme, canvas)
	for i := range edges {
		if r, ok := real[edges[i].Ci]; ok {
			edges[i].Pts = r
		}
	}
	return rects, edges
}

func evaluateIsoObserved(n *model.Node, theme *model.Theme, canvas *model.Canvas, src isoRouteSource, defects quality.VisualDefects, observed *render.SceneResult) *IsoReport {
	// Evaluation must NOT mutate the caller's scene. buildPlanModel and the
	// route renders both run applyLayout (which clears Layout/Place and writes
	// Offsets) in place, so score a deep clone — otherwise callers like
	// Readability silently solve-and-clear the doc, breaking any later pass
	// (e.g. RepairScene) that needs the original Layout declarations.
	n = scenepkg.CloneSceneForEval(n)
	// WS-H: body-vs-body occlusion, measured on the same clone before the plan
	// model solves it in place (bodyOcclusionsInNode clones again internally).
	bodyOcc := len(BodyOcclusionsInNode(n, theme, canvas, BodyOcclusionThreshold))
	var real map[int][][2]float64
	if observed != nil && (canvas == nil || canvas.Projection != "top") {
		real = isoObservedRoutes(observed.Routes, false)
	} else {
		switch src {
		case RouteSourceRegex:
			real = IsoRealRoutes(n, theme, canvas)
		case RouteSourceCollectorOrtho:
			real = IsoCollectedRoutes(n, theme, canvas, true)
		default:
			real = IsoCollectedRoutes(n, theme, canvas, false)
		}
	}
	rects, edges := isoScoreGeometry(n, theme, canvas, real)
	var leaves []geometry.PlanRect
	for _, r := range rects {
		if !r.Container {
			leaves = append(leaves, r)
		}
	}
	rep := quality.EvalGeomWithDefects(leaves, edges, defects)
	// evalGeom's own overlap count IS the plan definition (leaf pairs only) —
	// publish it under LeafNodeOverlaps before the iso-specific overwrite.
	leafOverlaps := rep.NodeOverlaps
	// Overlap reflects the VISUAL truth: count collisions between distinct
	// top-level parts' footprints — group SLABS included, not just leaves — so a
	// tray colliding with another tray (which leaf-only counting misses) is in R,
	// matching validate and the eye. Parent/child pairs share an owner and don't
	// count.
	pairs := topLevelCollisions(n.Parts, rects)
	rep.NodeOverlaps = len(pairs)
	for pair := range pairs {
		defects.Add(quality.NodePairDefect("top-overlap", pair[0], pair[1]))
	}
	return &IsoReport{PlanReport: rep, LeafNodeOverlaps: leafOverlaps, BodyOcclusions: bodyOcc}
}

// countTopLevelCollisions returns the number of distinct top-level-part pairs
// whose footprints collide (Z-aware), excluding parent/child. Footprint = the
// part's own rect (a group's slab, or a leaf's box).
func countTopLevelCollisions(topParts []*model.CompositePart, rects []geometry.PlanRect) int {
	return len(topLevelCollisions(topParts, rects))
}

func topLevelCollisions(topParts []*model.CompositePart, rects []geometry.PlanRect) map[[2]string]bool {
	descTop := map[string]string{}
	var mark func(top string, p *model.CompositePart)
	mark = func(top string, p *model.CompositePart) {
		if p.ID != "" {
			descTop[p.ID] = top
		}
		for _, c := range p.Parts {
			if c != nil {
				mark(top, c)
			}
		}
	}
	topIDs := map[string]bool{}
	for _, p := range topParts {
		if p != nil {
			mark(p.ID, p)
			if p.ID != "" {
				topIDs[p.ID] = true
			}
		}
	}
	var boxes []geometry.PlanRect
	for _, r := range rects {
		if !r.Container || topIDs[r.Id] {
			boxes = append(boxes, r)
		}
	}
	seen := map[[2]string]bool{}
	for i := 0; i < len(boxes); i++ {
		for j := i + 1; j < len(boxes); j++ {
			ta, tb := descTop[boxes[i].Id], descTop[boxes[j].Id]
			if ta == "" || tb == "" || ta == tb {
				continue
			}
			if !geometry.RectsOverlap(boxes[i], boxes[j]) {
				continue
			}
			key := [2]string{ta, tb}
			if ta > tb {
				key = [2]string{tb, ta}
			}
			seen[key] = true
		}
	}
	return seen
}
