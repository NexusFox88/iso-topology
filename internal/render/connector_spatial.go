package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
)

// Re-layer complete connector paths only after every route has a supported
// result. No per-piece path emission: dash/gradient phase and antialias alpha
// remain properties of the original, singly drawn SVG path.
func ApplyConnectorSpatial(svg string, rc *RouteCollector, scene routing.ConnectorSpatialScene, parts int) string {
	if rc == nil {
		return svg
	}
	fallback := func(reason string) string {
		for i := range rc.Routes {
			if d := rc.Routes[i].Drawing; d != nil {
				d.Spatial = &routing.ConnectorSpatialVisibility{Mode: "legacy", Reason: reason}
			}
		}
		return svg
	}
	if scene.Reason != "" {
		return fallback(scene.Reason)
	}
	type solved struct {
		visibility routing.ConnectorSpatialVisibility
		hit        geometry.ScreenRegion
	}
	results := make([]solved, len(rc.Routes))
	for i := range rc.Routes {
		r := &rc.Routes[i]
		collision := routing.SubmittedConnectorCollisions(r.Drawing, scene.Boxes)
		if collision.Status != "complete" {
			return fallback(fmt.Sprintf("connector %d: %s", r.Index, collision.Reason))
		}
		lines, why := routing.SpatialLines(r)
		if why != "" {
			return fallback(fmt.Sprintf("connector %d: %s", r.Index, why))
		}
		arrow, why := routing.SpatialArrowVisibility(r.Drawing, lines, scene.Surfaces)
		if why != "" {
			return fallback(fmt.Sprintf("connector %d arrow: %s", r.Index, why))
		}
		region, ok := routing.SpatialStrokeClip(lines, scene.Surfaces, r.Drawing.StrokeWidth)
		if !ok {
			return fallback("visibility fragment budget")
		}
		hit, ok := routing.SpatialStrokeClip(lines, scene.Surfaces, math.Max(10, r.Drawing.StrokeWidth))
		if !ok {
			return fallback("hit-region fragment budget")
		}
		results[i] = solved{routing.ConnectorSpatialVisibility{Mode: "depth", BoundaryError: .04, Spans: routing.SpatialDepthSpans(lines, scene.Surfaces), ClipRegion: region, Penetrations: routing.SpatialPenetrations(r.World3D, scene.Boxes), SubmittedCollision: &collision, Arrow: arrow}, hit}
	}
	const startTag = `<g data-layer="connectors">`
	out := svg
	var routes strings.Builder
	for {
		start := strings.Index(out, startTag)
		if start < 0 {
			break
		}
		end := strings.Index(out[start+len(startTag):], `</g>`)
		if end < 0 {
			return fallback("missing connector layer boundary")
		}
		end += start + len(startTag)
		routes.WriteString(out[start+len(startTag) : end])
		out = out[:start] + out[end+4:]
	}
	if routes.Len() == 0 {
		return svg
	}
	// Establish the complete output envelope before touching any observation.
	// SVG and its route metadata commit as one transaction.
	at := strings.Index(out, `<g data-layer="connector-overlay">`)
	if at < 0 {
		at = strings.LastIndex(out, `</svg>`)
	}
	if at < 0 {
		return fallback("missing root boundary")
	}
	body := routes.String()
	var defs strings.Builder
	arrowIDs := make(map[int]string)
	for i := range rc.Routes {
		r := &rc.Routes[i]
		d := r.Drawing
		result := results[i]
		id := fmt.Sprintf("conn-visible-%d", r.Index)
		hitID := fmt.Sprintf("conn-hit-visible-%d", r.Index)
		if strings.Contains(svg, `id="`+id+`"`) || strings.Contains(svg, `id="`+hitID+`"`) {
			return fallback("visibility ID collision")
		}
		defs.WriteString(SpatialClipMarkup(id, result.visibility.ClipRegion, d.ProjectionOrigin))
		defs.WriteString(SpatialClipMarkup(hitID, result.hit, d.ProjectionOrigin))
		if a := result.visibility.Arrow; a != nil {
			arrowID := fmt.Sprintf("conn-arrow-visible-%d", r.Index)
			if strings.Contains(svg, `id="`+arrowID+`"`) {
				return fallback("arrow visibility ID collision")
			}
			defs.WriteString(SpatialClipMarkup(arrowID, a.ClipRegion, d.ProjectionOrigin))
			arrowIDs[r.Index] = arrowID
		}
		token := fmt.Sprintf(`data-connector="%d"`, r.Index)
		if strings.Count(body, token) != 1 {
			return fallback("connector identity missing or duplicated")
		}
		body = strings.Replace(body, token, token+fmt.Sprintf(` clip-path="url(#%s)" data-hit-clip="url(#%s)"`, id, hitID), 1)
	}
	var why string
	out, why = clipSubmittedArrows(out, rc, arrowIDs)
	if why != "" {
		return fallback(why)
	}
	layer := `<defs>` + defs.String() + `</defs><g data-layer="connectors">` + body + `</g>`
	result := out[:at] + layer + out[at:]
	visibility := make(map[int]routing.ConnectorSpatialVisibility, len(rc.Routes))
	for i, r := range rc.Routes {
		visibility[r.Index] = results[i].visibility
	}
	ordered := spatialPainterCompose(result, rc, scene, parts, visibility)
	if ordered.fatal {
		return fallback(ordered.reason)
	}
	composition := &routing.ConnectorCompositing{Mode: "clipped", Reason: ordered.reason, Guard: spatialPainterGuard}
	if ordered.svg != "" {
		result = ordered.svg
		composition.Mode = "painter"
		composition.Reason = ""
	}
	// Publish the body's actual order with the SVG, before recomputing any
	// consumer that indexes PaintBeforePart. Keep geometry identities stable.
	if len(ordered.partOrder) > 0 {
		paint := make([]routing.ConnectorPaintPart, len(ordered.partOrder))
		partPaint := make([]SubmittedPartPaint, len(ordered.partOrder))
		for rank, index := range ordered.partOrder {
			paint[rank] = rc.Paint[index]
			partPaint[rank] = SubmittedPartPaint{paint[rank].Id, index, rank}
		}
		rc.Paint, rc.PartPaint = paint, partPaint
	}
	for i := range rc.Routes {
		d := rc.Routes[i].Drawing
		d.Spatial = &results[i].visibility
		d.PaintBeforePart = parts
		c := *composition
		c.LineClipOwners, c.ArrowClipOwners = ordered.lineClips[rc.Routes[i].Index], ordered.arrowClips[rc.Routes[i].Index]
		if c.Mode == "painter" && (len(c.LineClipOwners) > 0 || len(c.ArrowClipOwners) > 0) {
			c.Mode = "hybrid"
		}
		d.Spatial.Compositing = &c
		if composition.Mode == "painter" {
			d.PaintBeforePart = ordered.layers[rc.Routes[i].Index]
			if d.Spatial.Arrow != nil {
				v := ordered.arrowLayers[rc.Routes[i].Index]
				d.Spatial.Arrow.PaintBeforePart = &v
			}
		}
		d.Coverage = routing.ObserveConnectorCoverage(d, rc.Paint)
	}
	return result
}
