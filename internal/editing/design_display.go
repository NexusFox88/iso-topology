package editing

import (
	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
	"math"
)

// fitDesignConnectorText adapts unspecified typography after the
// complete composition is known. Author fonts/themes, node shapes and materials stay
// authoritative; the larger pills must pass the same submitted-geometry gate.
func fitDesignConnectorText(best *designCandidate, source *model.Document, width float64, evaluate func(*model.Document) (render.SceneResult, diagnostics.RenderReport)) *designCandidate {
	if source.Theme != nil || len(source.Scene().Connectors) < 12 {
		return best
	}
	for attempt := 0; attempt < 3; attempt++ {
		display := best.report.Display
		if display == nil || len(display.Targets) == 0 || display.Targets[0].MinimumEmPX >= 12 {
			return best
		}
		size := math.Ceil(12.1 * display.SVGWidth / width)
		if size > 18 {
			return best
		}
		trial := scene.CloneDocParts(best.doc)
		changed := false
		for i, c := range trial.Scene().Connectors {
			if c == nil || c.Label == "" || i >= len(source.Scene().Connectors) || source.Scene().Connectors[i].LabelFontSize > 0 {
				continue
			}
			if c.LabelFontSize < size {
				c.LabelFontSize = size
				changed = true
			}
		}
		// Once edge text clears the budget, a small inherited node-type adjustment
		// can clear the remaining projected em shortfall without resizing solids.
		if best.doc.Theme != nil && best.doc.Theme.Text != nil && best.doc.Theme.Text.Size != nil {
			baseSize := *best.doc.Theme.Text.Size
			var observedSize func([]*model.CompositePart)
			observedSize = func(parts []*model.CompositePart) {
				for _, p := range parts {
					if p == nil {
						continue
					}
					if p.Style != nil && p.Style.Text != nil && p.Style.Text.Size != nil {
						baseSize = math.Max(baseSize, *p.Style.Text.Size)
					}
					observedSize(p.Parts)
				}
			}
			observedSize(best.doc.Scene().Parts)
			wanted := math.Ceil(baseSize * 12.1 / display.Targets[0].MinimumEmPX)
			if wanted > baseSize && wanted <= 26 {
				var resize func([]*model.CompositePart)
				resize = func(parts []*model.CompositePart) {
					for _, p := range parts {
						if p == nil {
							continue
						}
						resize(p.Parts)
						authored := scene.FindPart(source, p.ID)
						if authored != nil && authored.Style != nil && authored.Style.Text != nil && authored.Style.Text.Size != nil {
							continue
						}
						p.Style = style.MergeStyle(nil, p.Style)
						if p.Style == nil {
							p.Style = &model.Style{}
						}
						text := model.Text{}
						if p.Style.Text != nil {
							text = *p.Style.Text
						}
						v := wanted
						text.Size = &v
						p.Style.Text = &text
					}
				}
				resize(trial.Scene().Parts)
				changed = true
			}
		}
		if !changed {
			return best
		}
		drawn, report := evaluate(trial)
		if len(drawn.Errors) > 0 {
			return best
		}
		space := observeDesignOutput(drawn, &report, width)
		defects := diagnostics.SceneVisualDefectsObserved(trial.Scene(), trial.Theme, trial.Canvas, &drawn)
		if !defects.NoWorseThan(best.defects) || report.Display == nil || report.Display.Targets[0].MinimumEmPX <= display.Targets[0].MinimumEmPX {
			return best
		}
		next := *best
		next.doc, next.scene, next.report, next.defects, next.space = trial, drawn, report, defects, space
		best = &next
	}
	return best
}
