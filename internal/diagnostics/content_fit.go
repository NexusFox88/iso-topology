package diagnostics

import (
	"fmt"
	"math"
	"sort"

	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// ContentFitObservation locates a resolved instance's final top-face layout.
// PartIndex is the index after group/stack lowering, not an authored array
// index. Path points to the authored part when an unambiguous ID is available,
// otherwise to its node. No automatic source patch is implied.
type ContentFitObservation struct {
	Composition *iso25d.ContentComposition `json:"composition,omitempty"`
	NodeID      string                     `json:"node_id"`
	PartID      string                     `json:"part_id,omitempty"`
	PartIndex   int                        `json:"part_index"`
	Path        string                     `json:"path"`
	Fit         iso25d.ContentFitResult    `json:"fit"`
}

// ContentFits returns bounded top-face layout observations in deterministic
// node/instance order without mutating the author document. Free captions and
// other unsupported shapes remain explicitly unsupported; the separate plan
// renderer has no observations here. Each item identifies its measurement;
// these observations do not certify legibility or visibility.
func ContentFits(doc *model.Document) []ContentFitObservation {
	if doc == nil || (doc.Canvas != nil && doc.Canvas.Projection == "top") {
		return nil
	}
	names := make([]string, 0, len(doc.Nodes))
	for name := range doc.Nodes {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []ContentFitObservation
	for _, name := range names {
		out = append(out, contentFitsInNode(doc.Nodes[name], doc.Theme, doc.Canvas, name)...)
	}
	return out
}

func contentFitsInNode(n *model.Node, theme *model.Theme, canvas *model.Canvas, nodeID string) []ContentFitObservation {
	if n == nil || (canvas != nil && canvas.Projection == "top") {
		return nil
	}
	path := fmt.Sprintf("nodes.%s", nodeID)
	if n.Shape != "composite" {
		shape, o := style.Flatten(n, theme)
		var out []ContentFitObservation
		fits := observedFaceFits(iso25d.ShapeContent(shape, o))
		if len(fits) == 0 && n.Content != nil {
			fits = append(fits, iso25d.ContentFitResult{Status: "unsupported"})
		}
		for i, fit := range fits {
			obs := ContentFitObservation{NodeID: nodeID, PartIndex: -1, Path: path, Fit: fit}
			if i == 0 {
				obs.Composition = iso25d.ObserveContentComposition(shape, o)
			}
			out = append(out, obs)
		}
		return out
	}
	paths := map[string]string{}
	var sourcePaths func([]*model.CompositePart, string)
	sourcePaths = func(parts []*model.CompositePart, parent string) {
		for i, p := range parts {
			if p == nil {
				continue
			}
			pp := fmt.Sprintf("%s.parts[%d]", parent, i)
			if p.ID != "" {
				if _, exists := paths[p.ID]; exists {
					paths[p.ID] = path // ambiguous IDs must not suggest a wrong source part
				} else {
					paths[p.ID] = pp
				}
			}
			sourcePaths(p.Parts, pp)
		}
	}
	sourcePaths(n.Parts, path)
	clone := layout.ResolvedLayout(n, canvas)
	flat := scene.LowerCompositeParts(clone.Parts, 0, 0, 0, clone.GridStep)
	var out []ContentFitObservation
	for i, p := range flat {
		if p == nil {
			continue
		}
		shape, o := style.FlattenCompositeContent(p, theme)
		fits := observedFaceFits(iso25d.ShapeContent(shape, o))
		if len(fits) == 0 && p.Content != nil {
			fits = append(fits, iso25d.ContentFitResult{Status: "unsupported"})
		}
		pp := paths[p.ID]
		if pp == "" {
			pp = paths[scene.StackBase(p.ID)]
		}
		if pp == "" {
			pp = path
		}
		for j, fit := range fits {
			obs := ContentFitObservation{NodeID: nodeID, PartID: p.ID, PartIndex: i, Path: pp, Fit: fit}
			if j == 0 {
				obs.Composition = iso25d.ObserveContentComposition(shape, o)
			}
			out = append(out, obs)
		}
	}
	return out
}

func observedFaceFits(content iso25d.ProjectedContent) []iso25d.ContentFitResult {
	var fits []iso25d.ContentFitResult
	if content.Fit.Status != "empty" {
		fits = append(fits, content.Fit)
	}
	for _, fit := range content.SideFits {
		if fit.Status != "empty" {
			fits = append(fits, fit)
		}
	}
	return fits
}

func ContentFitIssue(o ContentFitObservation) (model.Issue, bool) {
	if o.Fit.Status != "estimated-overflow" {
		return model.Issue{}, false
	}
	maxExcess := 0.0
	for _, item := range o.Fit.Items {
		for _, v := range item.Overflow {
			maxExcess = math.Max(maxExcess, v)
		}
	}
	name := o.PartID
	if name == "" {
		name = o.NodeID
	}
	measurement := "estimated text advances and image viewports"
	for _, item := range o.Fit.Items {
		if item.TextMetrics == "shaped-ink" {
			measurement = "shaped text bounds, any fallback estimates and image viewports"
			break
		}
	}
	face := "top"
	if o.Fit.Face != "" {
		face = o.Fit.Face
	}
	message := fmt.Sprintf("content on %q exceeds its preferred %s-face padding budget by up to %.2f local units using %s; inspect the rendered label or enlarge the content area", name, face, maxExcess, measurement)
	if len(o.Fit.Gaps) > 0 {
		shortfall := 0.0
		for _, gap := range o.Fit.Gaps {
			shortfall = math.Max(shortfall, gap.Shortfall)
		}
		if maxExcess <= .01 {
			message = fmt.Sprintf("content on %q does not meet its preferred %s-face ink separation: up to %.2f local units missing between text lines or icon/text", name, face, shortfall)
		} else {
			message += fmt.Sprintf("; preferred ink separation is short by up to %.2f local units", shortfall)
		}
	}
	if o.Fit.Manual {
		message += "; the authored icon placement has been preserved"
	}
	return model.Issue{Severity: model.SeverityWarning, Path: o.Path, Message: message, Suggest: "inspect content at the target display size; adjust face dimensions or authored content placement"}, true
}

// ContentFitIssues reports estimated budget overflow as a warning, including
// intentional authored placements. Unknown font ink is not a structural error.
func ContentFitIssues(doc *model.Document) []model.Issue {
	var out []model.Issue
	for _, o := range ContentFits(doc) {
		if issue, ok := ContentFitIssue(o); ok {
			out = append(out, issue)
		}
	}
	return out
}

// Keep each instance, content kind and violated side separate. A smaller
// overflow in one label must not pay for overflowing a different icon/label.
func AddContentFitDefects(out quality.VisualDefects, observations []ContentFitObservation) {
	for _, o := range observations {
		if c := o.Composition; c != nil {
			key := quality.VisualDefect{Kind: "content-composition", A: o.NodeID + ":" + o.PartID, Peer: -1}
			if o.PartID == "" {
				key.Peer = o.PartIndex
			}
			if c.WordBreaks > 0 {
				key.B = "word-break"
				out[key] = float64(c.WordBreaks)
			}
			if c.MissingLines > 0 {
				key.B = "missing"
				out[key] = float64(c.MissingLines)
			}
			if c.AuthoredLines > 0 && c.ExtraLines >= 3 && c.RenderedLines >= 2*c.AuthoredLines {
				key.B = "fragmentation"
				out[key] = float64(c.ExtraLines)
			}
			if c.BodyAspect > 1.4 {
				key.B = "tower"
				out[key] = c.BodyAspect
			}
		}
		if o.Fit.Status != "estimated-overflow" {
			continue
		}
		keyFor := func(kind string) quality.VisualDefect {
			if o.Fit.Face != "" {
				kind = o.Fit.Face + ":" + kind
			}
			key := quality.VisualDefect{Kind: "content-fit", A: o.PartID, B: kind, Peer: -1}
			if o.PartID == "" {
				key.Peer = o.PartIndex // separate namespace from authored string IDs
			}
			return key
		}
		for _, gap := range o.Fit.Gaps {
			key := keyFor(fmt.Sprintf("%s:gap:%d:%d", gap.Kind, gap.Before, gap.After))
			out[key] = math.Max(out[key], gap.Shortfall)
		}
		for _, item := range o.Fit.Items {
			if item.Invalid {
				out[keyFor(item.Kind+":invalid")] = 1
			}
			for side, v := range item.Overflow {
				if v > .01 {
					key := keyFor(fmt.Sprintf("%s:%d", item.Kind, side))
					out[key] = math.Max(out[key], v)
				}
			}
		}
	}
}
