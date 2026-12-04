package style

import (
	"math"
	"sort"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// growFamilyGeometry measures the same final content placements that SVG uses.
// It is only called for newly inherited shape dimensions, never authored geom.
// Family dimensions are a minimum; content can expand them before layout sees
// the node. The bounded search avoids inventing a second font/wrapping engine.
func growFamilyGeometry(n *model.Node, theme *model.Theme) {
	growFamilyGeometryForReading(n, theme, false)
}

func growFamilyGeometryForReading(n *model.Node, theme *model.Theme, preserveWords bool) {
	if n.Geom == nil || theme.ShapeGeoms[n.Shape] == nil || (strings.TrimSpace(n.Label) == "" && n.Icon == "" && n.Content == nil) {
		return
	}
	eff := ResolveStyleWithRole(theme, n.Shape, n.Role, n.Preset, n.Style)
	shape, o := Flatten(n, theme)
	if n.Content != nil && n.Content.Layout == "panel" && (len(n.Content.Rows) > 0 || len(n.Content.Cells) > 0) && BoxFamilyShape(shape) {
		if o.Icon != "" && (o.IconAnchor != "" || o.IconOffX != 0 || o.IconOffY != 0) {
			return
		}
		n.Geom.W, n.Geom.D = iso25d.ContentPanelSize(o)
		return
	}
	if n.Content != nil && len(n.Content.Rows) > 0 && BoxFamilyShape(shape) {
		depth, height := iso25d.StructuredContentSize(o)
		if depth > n.Geom.D {
			n.Geom.D = depth
			o.Depth = depth
		}
		if height > n.Geom.H {
			n.Geom.H = height
			o.Height = height
		}
	}
	if eff != nil && eff.Text != nil && eff.Text.Orient == "screen" {
		return
	}
	requested := o.FontSize
	if requested <= 0 {
		requested = iso25d.DefaultIsoBox().FontSize
	}
	initial := iso25d.ShapeContent(shape, o)
	if initial.Fit.Status == "unsupported" || initial.Fit.Manual {
		return
	}
	fits := func(c iso25d.ProjectedContent) bool {
		if preserveWords && fragmentedTitle(n, c) {
			return false
		}
		if c.Fit.Status != "estimated-fit" && c.Fit.Status != "empty" {
			return false
		}
		for _, item := range c.Fit.Items {
			if item.Kind == "text" && item.FontSize < requested-.01 {
				return false
			}
		}
		for _, fit := range c.SideFits {
			if strings.HasPrefix(fit.Face, "top.cell") && fit.Status != "empty" && fit.Status != "estimated-fit" {
				return false
			}
		}
		return true
	}
	if fits(initial) {
		return
	}
	w, d, _ := iso25d.ShapeDimensions(shape, o)
	if w <= 0 || d <= 0 || math.IsInf(w+d, 0) || math.IsNaN(w+d) {
		return
	}
	type candidate struct{ w, d, score float64 }
	var choices []candidate
	scales := []float64{1, 1.25, 1.5, 2, 2.5, 3, 4}
	round := shape == "cylinder" || shape == "queue" || shape == "stored_data" || shape == "circle"
	for _, sw := range scales {
		for _, sd := range scales {
			if sw == 1 && sd == 1 || (round && sw != sd) {
				continue
			}
			// Prefer compact area, gently penalizing distortion of family ratio.
			choices = append(choices, candidate{math.Ceil(w * sw), math.Ceil(d * sd), sw * sd * (1 + .15*math.Abs(math.Log(sw/sd)))})
		}
	}
	sort.SliceStable(choices, func(i, j int) bool { return choices[i].score < choices[j].score })
	for _, choice := range choices {
		trial := o
		trial.Width, trial.Depth = choice.w, choice.d
		if fits(iso25d.ShapeContent(shape, trial)) {
			n.Geom.W, n.Geom.D = choice.w, choice.d
			if n.Content != nil && len(n.Content.Rows) > 0 && BoxFamilyShape(shape) {
				depth, height := iso25d.StructuredContentSize(trial)
				if depth > n.Geom.D {
					n.Geom.D = depth
				}
				if height > n.Geom.H {
					n.Geom.H = height
				}
			}
			return
		}
	}
	// Infeasible content keeps the family's existing geometry and is exposed
	// by the shared content/legibility reports. Never allocate unbounded space.
}

// A short identifier such as PostgreSQL should not become Postgre / SQL
// merely because both fragments fit. This preference is design-only. Explicit
// newlines remain authoritative and non-Latin word breaking stays estimated.
func fragmentedTitle(n *model.Node, c iso25d.ProjectedContent) bool {
	title := n.Label
	if n.Content != nil && n.Content.Header != "" {
		title = n.Content.Header
	}
	var rendered []string
	for _, item := range c.Fit.Items {
		if item.Kind == "text" {
			rendered = append(rendered, item.Text)
		}
	}
	joined := strings.Join(rendered, " ")
	for _, word := range strings.Fields(title) {
		if len(word) > 48 {
			continue
		}
		ascii := true
		for _, r := range word {
			if r > 127 {
				ascii = false
				break
			}
		}
		if ascii && !strings.Contains(joined, word) {
			return true
		}
	}
	return false
}
