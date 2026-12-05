package render

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/routing"
)

const spatialPainterGuard = 4.

const SpatialPainterWork = 2000000

const spatialPainterNodes = 1024

type PainterPiece struct {
	geometry.SpatialPiece
	Bounds geometry.OccRect
}

type PainterNode struct {
	Kind        string
	Index       int
	Start, End  int
	Markup      string
	Pieces      []PainterPiece
	Overlay     bool // annotation ink paints after physical bodies and connectors
	OrderLocked bool // emitted text/image ink lacks a certified surface depth
}

type painterResult struct {
	svg                   string
	layers, arrowLayers   map[int]int
	reason                string
	lineClips, arrowClips map[int][]string
	fatal                 bool
	partOrder             []int
}

func PainterBounded(p geometry.SpatialPiece) PainterPiece {
	return PainterPiece{p, geometry.RegionBounds(geometry.ScreenRegion{p.Poly})}
}

// Classify only the overlap with this subject, against the body's nearest
// surface. A border hidden by a nearer fill cannot impose a reverse order.
// Bits 1/2 mean subject/body must be nearer. Equal depth keeps the subject
// visible, as in spatialVisiblePiece. All operations use whole polygons.
func painterSubjectRelation(subject, body PainterNode, work *int) (int, bool) {
	return painterSubjectRelationTolerance(subject, body, work, .0001)
}

func painterSubjectRelationTolerance(subject, body PainterNode, work *int, tolerance float64) (int, bool) {
	relation := 0
	for _, p := range subject.Pieces {
		visible := geometry.ScreenRegion{p.Poly}
		var overlaps geometry.ScreenRegion
		for _, q := range body.Pieces {
			*work--
			if *work < 0 {
				return 0, false
			}
			if !geometry.PainterBoundsMeet(p.Bounds, q.Bounds) {
				continue
			}
			overlap, ok := geometry.PainterIntersection(p.Poly, q.Poly, work)
			if !ok {
				return 0, false
			}
			if len(overlap) == 0 {
				continue
			}
			h := geometry.DepthPlane{q.Depth[0] - p.Depth[0], q.Depth[1] - p.Depth[1], q.Depth[2] - p.Depth[2] - tolerance}
			*work -= len(q.Poly) + len(overlap)
			if *work < 0 {
				return 0, false
			}
			// An affine depth difference positive at every overlap vertex
			// proves the whole convex overlap hidden by this surface. Do not
			// let floating-point subtraction slivers later demand the reverse
			// Paint order (and create a platform-dependent dependency cycle).
			fullyHidden := true
			for _, v := range overlap {
				if !(h.At(v) > 0) {
					fullyHidden = false
					break
				}
			}
			if !fullyHidden {
				overlaps = append(overlaps, overlap)
			}
			if len(geometry.SpatialHalfPlane(overlap, h)) == 0 {
				continue
			}
			// Every remaining fragment is inside p. Restrict the cut to the
			// already computed overlap, so a large curved face does not make
			// each tiny connector fragment repeat the full outline subtraction.
			cut := geometry.SpatialHalfPlane(overlap, h)
			if len(cut) == 0 {
				continue
			}
			relation |= 2
			var next geometry.ScreenRegion
			for _, poly := range visible {
				*work--
				if *work < 0 {
					return 0, false
				}
				if !geometry.SpatialBoundsOverlap(poly, cut) {
					next = append(next, poly)
					continue
				}
				*work -= 2 * len(cut) * (len(poly) + len(cut))
				if *work < 0 {
					return 0, false
				}
				next = append(next, geometry.SpatialSubtract(poly, cut)...)
				if len(next) > routing.SpatialPieceBudget {
					return 0, false
				}
			}
			visible = next
			if len(visible) == 0 {
				break
			}
		}
		// Remaining area outside the body's projection supplies no ordering
		// constraint. Only a visible intersection can demand subject on top.
		for _, poly := range visible {
			for _, overlap := range overlaps {
				*work--
				if *work < 0 {
					return 0, false
				}
				if !geometry.SpatialBoundsOverlap(poly, overlap) {
					continue
				}
				v, ok := geometry.PainterIntersection(poly, overlap, work)
				if !ok {
					return 0, false
				}
				if len(v) > 0 {
					relation |= 1
					break
				}
			}
			if relation&1 != 0 {
				break
			}
		}
		if relation == 3 {
			return relation, true
		}
	}
	return relation, true
}

// Connector stacking stays compatible. Body/body pairs are resolved separately
// by painterBodyRelation, including explicit content and depth constraints.
func PainterRelation(a, b PainterNode, work *int) (int, bool) {
	if a.Kind == "part" && b.Kind == "part" {
		return 0, true
	}
	if b.Kind == "part" {
		return painterSubjectRelation(a, b, work)
	}
	if a.Kind == "part" {
		r, ok := painterSubjectRelation(b, a, work)
		return (r&1)<<1 | (r&2)>>1, ok
	}
	for _, p := range a.Pieces {
		for _, q := range b.Pieces {
			*work--
			if *work < 0 {
				return 0, false
			}
			if !geometry.PainterBoundsMeet(p.Bounds, q.Bounds) {
				continue
			}
			poly, ok := geometry.PainterIntersection(p.Poly, q.Poly, work)
			if !ok {
				return 0, false
			}
			if len(poly) > 0 {
				return 2, true
			}
		}
	}
	return 0, true
}

// Read only structural identities generated by the renderer. Original markup
// bytes and nested transforms remain intact, including gradients and content.
func PainterReadNodes(svg string, rc *RouteCollector, scene routing.ConnectorSpatialScene, parts int) ([]PainterNode, string) {
	if len(scene.Boxes) != parts || len(rc.Paint) != parts {
		return nil, "incomplete body paint identities"
	}
	owners := map[string]bool{}
	for _, b := range scene.Boxes {
		owners[b.Id] = true
	}
	for _, p := range scene.Surfaces {
		if !owners[p.Owner] {
			return nil, "incomplete body paint identities"
		}
	}
	routes := map[int]*routing.ConnectorDrawing{}
	for i := range rc.Routes {
		routes[rc.Routes[i].Index] = rc.Routes[i].Drawing
	}
	byArrow := map[string]int{}
	for _, r := range rc.Routes {
		if len(r.Drawing.Arrow) > 0 {
			byArrow[fmt.Sprintf("url(#conn-arrow-visible-%d)", r.Index)] = r.Index
		}
	}
	type frame struct {
		start    int
		layer    string
		selected *PainterNode
	}
	var stack []frame
	var nodes []PainterNode
	selected := false
	dec := xml.NewDecoder(strings.NewReader(svg))
	seen := map[string]bool{}
	for {
		start := int(dec.InputOffset())
		token, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, "malformed painter SVG"
		}
		switch e := token.(type) {
		case xml.StartElement:
			if selected && (e.Name.Local == "text" || e.Name.Local == "image" || e.Name.Local == "foreignObject") {
				for i := range stack {
					if n := stack[i].selected; n != nil && n.Kind == "part" {
						n.OrderLocked = true
						break
					}
				}
			}
			a := map[string]string{}
			for _, v := range e.Attr {
				a[v.Name.Local] = v.Value
			}
			f := frame{start: start, layer: a["data-layer"]}
			if !selected {
				kind, index := "", 0
				if v, ok := a["data-part"]; e.Name.Local == "g" && ok {
					if _, exists := a["data-paint-order"]; exists {
						return nil, "painter order attribute collision"
					}
					n, err := strconv.Atoi(v)
					if err != nil || n < 0 || n >= parts || len(stack) != 1 {
						return nil, "invalid body paint identity"
					}
					if a["data-part-id"] != "" && a["data-part-id"] != scene.Boxes[n].Id {
						return nil, "body identity differs from geometry"
					}
					kind, index = "part", n
				} else if v, ok := a["data-connector"]; e.Name.Local == "path" && ok {
					n, err := strconv.Atoi(v)
					if err != nil || routes[n] == nil || len(stack) == 0 || stack[len(stack)-1].layer != "connectors" {
						return nil, "invalid connector paint identity"
					}
					kind, index = "route", n
				} else if n, ok := byArrow[a["clip-path"]]; e.Name.Local == "polygon" && ok {
					kind, index = "arrow", n
				}
				if kind != "" {
					key := fmt.Sprintf("%s:%d", kind, index)
					if seen[key] {
						return nil, "duplicate painter identity"
					}
					seen[key] = true
					f.selected = &PainterNode{Kind: kind, Index: index, Start: start}
					selected = true
				}
			}
			stack = append(stack, f)
		case xml.EndElement:
			if len(stack) == 0 {
				return nil, "unbalanced painter SVG"
			}
			f := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if f.selected != nil {
				n := *f.selected
				n.End = int(dec.InputOffset())
				n.Markup = svg[n.Start:n.End]
				if n.Kind == "route" {
					n.Markup = strings.Replace(n.Markup, fmt.Sprintf(` clip-path="url(#conn-visible-%d)"`, n.Index), "", 1)
				}
				if n.Kind == "arrow" {
					n.Markup = strings.Replace(n.Markup, fmt.Sprintf(` clip-path="url(#conn-arrow-visible-%d)"`, n.Index), "", 1)
				}
				nodes = append(nodes, n)
				selected = false
			}
		}
		if len(nodes) > spatialPainterNodes {
			return nil, "painter node budget"
		}
	}
	if len(nodes) != parts+len(routes)+len(byArrow) {
		return nil, "incomplete painter nodes"
	}
	return nodes, ""
}

func spatialPainterCompose(svg string, rc *RouteCollector, scene routing.ConnectorSpatialScene, parts int, visibility map[int]routing.ConnectorSpatialVisibility) painterResult {
	nodes, why := PainterReadNodes(svg, rc, scene, parts)
	if why != "" {
		return painterResult{reason: why, fatal: why != "incomplete body paint identities" && why != "painter node budget"}
	}
	work := SpatialPainterWork
	byRoute := map[int]*routing.ConnectorDrawing{}
	for i := range rc.Routes {
		byRoute[rc.Routes[i].Index] = rc.Routes[i].Drawing
	}
	byOwner := make(map[string][]geometry.SpatialPiece)
	for _, p := range scene.Surfaces {
		byOwner[p.Owner] = append(byOwner[p.Owner], p)
	}
	for i := range nodes {
		n := &nodes[i]
		var pieces []geometry.SpatialPiece
		switch n.Kind {
		case "part":
			if scene.Boxes[n.Index].NonSolid {
				n.Overlay = true
				continue
			}
			pieces = byOwner[scene.Boxes[n.Index].Id]
			if len(pieces) == 0 {
				return painterResult{reason: "missing body depth pieces"}
			}
		case "route":
			d := byRoute[n.Index]
			lines, why := routing.SpatialLines(&routing.ConnectorRoute{Drawing: d})
			if why != "" {
				return painterResult{reason: why}
			}
			for _, line := range lines {
				p, ok := geometry.SpatialRibbon(line.A, line.B, line.Da, line.Db, d.StrokeWidth/2+spatialPainterGuard)
				if !ok {
					return painterResult{reason: "painter stroke budget"}
				}
				pieces = append(pieces, p...)
			}
		case "arrow":
			d := byRoute[n.Index]
			a := visibility[n.Index].Arrow
			if a == nil {
				return painterResult{reason: "missing arrow depth plane"}
			}
			var poly [][2]float64
			for _, p := range d.Arrow {
				poly = append(poly, [2]float64{p[0] - d.ProjectionOrigin[0], p[1] - d.ProjectionOrigin[1]})
			}
			poly, ok := geometry.PainterExpand(geometry.SpatialCCW(poly), spatialPainterGuard, &work)
			if !ok {
				return painterResult{reason: "painter arrow budget"}
			}
			pieces = []geometry.SpatialPiece{{Poly: poly, Depth: a.DepthPlane}}
		}
		for _, p := range pieces {
			n.Pieces = append(n.Pieces, PainterBounded(p))
		}
	}
	// Cache whole-primitive bounds once. A separated route/body pair needs no
	// repeated scan of hundreds of curved-face border fragments. Charge this
	// broad phase and its inputs against the same bounded work budget.
	bounds := make([]geometry.OccRect, len(nodes))
	for i, n := range nodes {
		b := geometry.OccRect{X0: math.Inf(1), Y0: math.Inf(1), X1: math.Inf(-1), Y1: math.Inf(-1)}
		for _, p := range n.Pieces {
			work--
			if work < 0 {
				return painterResult{reason: "painter bounds budget"}
			}
			b.X0, b.Y0 = math.Min(b.X0, p.Bounds.X0), math.Min(b.Y0, p.Bounds.Y0)
			b.X1, b.Y1 = math.Max(b.X1, p.Bounds.X1), math.Max(b.Y1, p.Bounds.Y1)
		}
		bounds[i] = b
	}
	adj := make([]map[int]bool, len(nodes))
	degree := make([]int, len(nodes))
	add := func(a, b int) {
		if adj[a] == nil {
			adj[a] = map[int]bool{}
		}
		if !adj[a][b] {
			adj[a][b] = true
			degree[b]++
		}
	}
	clipOwners := make([]map[string]bool, len(nodes))
	for i := range nodes {
		for j := i + 1; j < len(nodes); j++ {
			if nodes[i].Overlay || nodes[j].Overlay {
				if nodes[i].Overlay && !nodes[j].Overlay {
					add(j, i)
				} else {
					add(i, j)
				}
				continue
			}
			if nodes[i].Kind == "part" && nodes[j].Kind == "part" {
				rel, ok := PainterBodyRelation(nodes[i], nodes[j], &work)
				if !ok {
					return painterResult{reason: "painter body comparison budget"}
				}
				if rel == 3 {
					return painterResult{reason: "mixed body depth"}
				}
				if rel == 1 {
					add(j, i)
				} else if rel == 2 {
					add(i, j)
				}
				continue
			}
			work--
			if work < 0 {
				return painterResult{reason: "painter comparison budget"}
			}
			if !geometry.PainterBoundsMeet(bounds[i], bounds[j]) {
				continue
			}
			rel, ok := PainterRelation(nodes[i], nodes[j], &work)
			if !ok {
				return painterResult{reason: "painter comparison budget"}
			}
			if rel == 3 {
				body, subject := i, j
				if nodes[j].Kind == "part" {
					body, subject = j, i
				}
				if clipOwners[subject] == nil {
					clipOwners[subject] = map[string]bool{}
				}
				clipOwners[subject][scene.Boxes[nodes[body].Index].Id] = true
				add(body, subject)
				continue
			}
			if rel == 1 {
				add(j, i)
			} else if rel == 2 {
				add(i, j)
			}
		}
	}
	var ready, order []int
	for i, d := range degree {
		if d == 0 {
			ready = append(ready, i)
		}
	}
	for len(ready) > 0 {
		i := ready[0]
		ready = ready[1:]
		order = append(order, i)
		for j := range adj[i] {
			degree[j]--
			if degree[j] == 0 {
				ready = append(ready, j)
			}
		}
		sort.Ints(ready) // stable against hash-map iteration and repeat renders
	}
	if len(order) != len(nodes) {
		return painterResult{reason: "painter dependency cycle"}
	}
	// A mixed relation clips only that body's contribution. Uniformly nearer
	// bodies paint over the original primitive once, without a complementary
	// clip multiplying antialias coverage a second time.
	var clipDefs strings.Builder
	lineClips, arrowClips := map[int][]string{}, map[int][]string{}
	for i, owners := range clipOwners {
		if len(owners) == 0 {
			continue
		}
		n := &nodes[i]
		var surfaces []geometry.SpatialPiece
		var ids []string
		// Preserve deterministic scene order, including surface iteration.
		for _, b := range scene.Boxes {
			if owners[b.Id] {
				ids = append(ids, b.Id)
				surfaces = append(surfaces, byOwner[b.Id]...)
			}
		}
		d := byRoute[n.Index]
		lines, why := routing.SpatialLines(&routing.ConnectorRoute{Drawing: d})
		if why != "" {
			return painterResult{reason: why}
		}
		var region geometry.ScreenRegion
		if n.Kind == "route" {
			var ok bool
			region, ok = routing.SpatialStrokeClip(lines, surfaces, d.StrokeWidth)
			if !ok {
				return painterResult{reason: "painter local clip budget"}
			}
			lineClips[n.Index] = ids
		} else {
			a, why := routing.SpatialArrowVisibility(d, lines, surfaces)
			if why != "" || a == nil {
				return painterResult{reason: "painter local arrow clip budget"}
			}
			region = a.ClipRegion
			arrowClips[n.Index] = ids
		}
		id := fmt.Sprintf("conn-painter-%s-%d", n.Kind, n.Index)
		if strings.Contains(svg, `id="`+id+`"`) {
			return painterResult{reason: "painter clip ID collision", fatal: true}
		}
		clipDefs.WriteString(SpatialClipMarkup(id, region, d.ProjectionOrigin))
		at := strings.IndexByte(n.Markup, '>')
		if at < 0 {
			return painterResult{reason: "missing painter primitive boundary", fatal: true}
		}
		if n.Markup[at-1] == '/' {
			at--
		}
		n.Markup = n.Markup[:at] + fmt.Sprintf(` clip-path="url(#%s)"`, id) + n.Markup[at:]
	}
	out := svg
	for i := len(nodes) - 1; i >= 0; i-- {
		n := nodes[i]
		out = out[:n.Start] + out[n.End:]
	}
	at := strings.Index(out, `<g data-layer="connector-overlay">`)
	if at < 0 {
		at = strings.LastIndex(out, "</svg>")
	}
	if at < 0 {
		return painterResult{reason: "missing painter insertion boundary", fatal: true}
	}
	result := painterResult{layers: map[int]int{}, arrowLayers: map[int]int{}, lineClips: lineClips, arrowClips: arrowClips}
	var markup strings.Builder
	if clipDefs.Len() > 0 {
		markup.WriteString("<defs>" + clipDefs.String() + "</defs>")
	}
	painted := 0
	for _, i := range order {
		n := nodes[i]
		switch n.Kind {
		case "part":
			markup.WriteString(strings.Replace(n.Markup, "<g ", fmt.Sprintf(`<g data-paint-order="%d" `, painted), 1))
			result.partOrder = append(result.partOrder, n.Index)
			painted++
		case "route":
			markup.WriteString(`<g data-layer="connectors">` + n.Markup + `</g>`)
			result.layers[n.Index] = painted
		case "arrow":
			markup.WriteString(`<g data-layer="connector-overlay">` + n.Markup + `</g>`)
			result.arrowLayers[n.Index] = painted
		}
	}
	result.svg = out[:at] + markup.String() + out[at:]
	return result
}

// Retain complete annotation groups and original bytes in the clipped fallback.
// Use renderer identities, never a guessed text rectangle or a regexp match.
func spatialAnnotationsLast(svg string, rc *RouteCollector, scene routing.ConnectorSpatialScene, parts int) (string, []int, int, string) {
	hasOverlay := false
	for _, b := range scene.Boxes {
		hasOverlay = hasOverlay || b.NonSolid
	}
	if !hasOverlay {
		return svg, nil, parts, ""
	}
	nodes, why := PainterReadNodes(svg, rc, scene, parts)
	if why != "" {
		return svg, nil, parts, why
	}
	var order, annotations []int
	var markup strings.Builder
	for _, n := range nodes {
		if n.Kind != "part" {
			continue
		}
		if scene.Boxes[n.Index].NonSolid {
			annotations = append(annotations, n.Index)
			markup.WriteString(svg[n.Start:n.End])
		} else {
			order = append(order, n.Index)
		}
	}
	out := svg
	for i := len(nodes) - 1; i >= 0; i-- {
		n := nodes[i]
		if n.Kind == "part" && scene.Boxes[n.Index].NonSolid {
			out = out[:n.Start] + out[n.End:]
		}
	}
	at := strings.LastIndex(out, "</svg>")
	if at < 0 {
		return svg, nil, parts, "missing annotation insertion boundary"
	}
	layer := len(order)
	return out[:at] + markup.String() + out[at:], append(order, annotations...), layer, ""
}
