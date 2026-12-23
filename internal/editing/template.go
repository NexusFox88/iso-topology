package editing

import (
	"fmt"
	"math"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/provider"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/yamledit"
)

// InsertCloudTemplate adds a complete scene, including logical scopes, without
// nesting it in a synthetic group or replacing the destination's canvas.
func InsertCloudTemplate(src []byte, key string, previous *layout.LayoutState) ([]byte, map[string]string, error) {
	raw, err := provider.Template(key)
	if err != nil {
		return src, nil, err
	}
	doc, err := input.ParseYAML(src)
	if err != nil {
		return src, nil, err
	}
	if len(doc.Nodes) != 1 || doc.Scene() == nil || doc.Scene().Shape != "composite" {
		return src, nil, fmt.Errorf("choose a single composite scene for template insertion")
	}
	if doc.Scene().Layout != nil {
		return src, nil, fmt.Errorf("templates contain fixed positions. Open a manual canvas or use isotopo studio --blank")
	}
	tpl, err := input.ParseAuthoredYAML([]byte(raw))
	if err != nil {
		return src, nil, err
	}
	bound, err := input.ParseYAML([]byte(raw))
	if err != nil {
		return src, nil, err
	}
	var name string
	for n := range doc.Nodes {
		name = n
	}
	var scopes []model.Scope
	if doc.Canvas != nil {
		scopes = append(scopes, doc.Canvas.Scopes...)
		for ref, asset := range bound.Canvas.ServiceAssets {
			if old, ok := doc.Canvas.ServiceAssets[ref]; ok && asset != old {
				return src, nil, fmt.Errorf("conflicting resource %s", ref)
			}
		}
	}
	ids := instanceIDs(reservedPartIDs(doc), reservedPartIDs(tpl), 0)
	parts := tpl.Scene().Parts
	edges := tpl.Scene().Connectors
	dx, dy := templateOffset(doc, bound, previous)
	for _, part := range parts {
		if part.Offset == nil {
			part.Offset = &model.WorldPoint{}
		}
		part.Offset.WX += dx
		part.Offset.WY += dy
		if math.Abs(part.Offset.WX) > model.MaxGeomDim || math.Abs(part.Offset.WY) > model.MaxGeomDim {
			return src, nil, fmt.Errorf("no space for template")
		}
	}
	if err = remapInstance(parts, edges, ids); err != nil {
		return src, nil, err
	}
	text, err := yamledit.AppendItems(string(src), []string{"nodes", name, "parts"}, parts)
	if err != nil {
		return src, nil, err
	}
	if len(edges) > 0 {
		text, err = yamledit.AppendItems(text, []string{"nodes", name, "connectors"}, edges)
		if err != nil {
			return src, nil, err
		}
	}
	out := []byte(text)
	if tpl.Canvas != nil && len(tpl.Canvas.Scopes) > 0 {
		for _, s := range tpl.Canvas.Scopes {
			s.ID = ids[s.ID]
			for i, id := range s.Members {
				s.Members[i] = ids[id]
			}
			scopes = append(scopes, s)
		}
		out, err = writeScopes(out, scopes)
		if err != nil {
			return src, nil, err
		}
	}
	out, err = PortableServiceSource("yaml", out)
	if err != nil {
		return src, nil, err
	}
	final, err := input.ParseYAML(out)
	if err != nil {
		return src, nil, err
	}
	for _, issue := range diagnostics.Validate(final) {
		if issue.Severity == model.SeverityError {
			return src, nil, fmt.Errorf("template %s: %s", issue.Path, issue.Message)
		}
	}
	return out, ids, nil
}

// Separate footprints in plan and along the projected horizontal axis (x-y).
// Moving all roots by one vector preserves every local offset in nested groups.
func templateOffset(dst, tpl *model.Document, previous *layout.LayoutState) (float64, float64) {
	if len(dst.Scene().Parts) == 0 {
		return 0, 0
	}
	right, isoRight := math.Inf(-1), math.Inf(-1)
	resolved := layout.ResolvedLayout(dst.Scene(), dst.Canvas)
	if previous != nil {
		layout.StabilizeLayout(resolved, dst.Scene(), *previous)
	}
	for _, r := range scene.PlanFootprints(resolved, dst.Theme) {
		right = math.Max(right, r.X+r.W)
		isoRight = math.Max(isoRight, r.X+r.W-r.Y)
	}
	dx, isoGap := 0., 0.
	for _, r := range scene.PlanFootprints(layout.ResolvedLayout(tpl.Scene(), tpl.Canvas), tpl.Theme) {
		dx = math.Max(dx, right+140-r.X)
		isoGap = math.Max(isoGap, isoRight+180-r.X+r.Y+r.D)
	}
	return dx, math.Min(0, dx-isoGap)
}
