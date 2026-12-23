package diagnostics

import (
	"fmt"
	"math"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/internal/typography"
	"github.com/NexusFox88/iso-topology/iso25d"
)

func ContrastRatio(l1, l2 float64) float64 {
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

// visuallySeparated reports whether a part carries its own separation from the
// canvas — a drop shadow, a silhouette outline, or a stroke. Such a part never
// "vanishes into the background" even when its top fill nearly matches the
// canvas (the intentional white-card-on-light-grey design language), so the
// background-contrast heuristic must not fire on it.
func visuallySeparated(st *model.Style) bool {
	if st == nil {
		return false
	}
	if st.Stroke != nil && st.Stroke.Color != "" {
		return true
	}
	if st.Effects != nil && (st.Effects.DropShadow != nil || st.Effects.Outline != nil || st.Effects.Backglow != nil) {
		return true
	}
	return false
}

func TextColor(st *model.Style) string {
	if st != nil && st.Text != nil && st.Text.Color != "" {
		return st.Text.Color
	}
	return "#1E293B"
}

// VisualContrastIssues checks colour contrast ratios:
//
//   - top face fill vs label text colour (< 3.0 → warning)
//   - top face fill vs canvas background (< 1.5 → warning)
//   - group/boundary top fill vs direct child top fill (< 1.3 → warning)
//   - iso:// icon with default ink on a dark top fill (luminance < 0.18, no /light or /RRGGBB suffix → warning)
//
// It also appends cloudFaceIssues — the cloud-specific "right face is dropped"
// lint — so cloud styling feedback rides the same wired entry point.
func VisualContrastIssues(doc *model.Document) []model.Issue {
	if doc == nil {
		return nil
	}
	var issues []model.Issue

	// Canvas background luminance
	canvasBg := "#F8FAFC"
	if doc.Canvas != nil && doc.Canvas.Background != "" {
		canvasBg = doc.Canvas.Background
	}
	bgLum, bgOK := style.LumOf(canvasBg)

	for nodeID, n := range doc.Nodes {
		prefix := fmt.Sprintf("nodes.%s", nodeID)
		var walkContrast func(parts []*model.CompositePart, pathPrefix string)
		walkContrast = func(parts []*model.CompositePart, pathPrefix string) {
			for _, p := range parts {
				if p == nil {
					continue
				}
				pPath := fmt.Sprintf("%s.parts[%s]", pathPrefix, p.ID)
				if p.ID == "" {
					pPath = pathPrefix + ".parts[?]"
				}

				// Resolve the EFFECTIVE style the renderer actually paints
				// (theme → per-shape → preset → node overrides) before reading
				// colours — otherwise preset-/gradient-sourced fills are invisible
				// here and the check false-flags them against the default box fill.
				eff := style.ResolveStyleWithRole(doc.Theme, p.Shape, p.Role, p.Preset, p.Style)
				fill := style.TopFillColor(eff)
				fillLum, fillOK := style.LumOf(fill)

				if fillOK {
					// a) top fill vs label text — only meaningful when the part
					// actually carries a label on its face. Test the WORST top-face
					// fill (a gradient is readable at one stop, invisible at the
					// other), and escalate a near-invisible result to an error:
					// such a label is gone in the render, not merely cramped.
					txt := TextColor(eff)
					serviceCaption := doc.Canvas != nil && doc.Canvas.IconMode != "" && p.Label != "" && p.Appearance == nil &&
						(eff != nil && eff.Text != nil && eff.Text.Orient == "screen" || p.Icon != "" && iso25d.ServiceIconOverlay(p.Shape, doc.Canvas.IconMode))
					if txtLum, ok := style.LumOf(txt); serviceCaption {
						// The top view supplies its own tile-aware ink.
						if doc.Canvas.Projection != "top" && eff != nil && eff.Text != nil && eff.Text.Color != "" {
							back := eff.Text.BoxBg
							if back == "" || back == "transparent" || back == "none" {
								back = doc.Canvas.Background
							}
							fg, fgKnown := style.CaptionLuminance(txt)
							bg, bgKnown := style.CaptionLuminance(back)
							if fgKnown && bgKnown && ContrastRatio(fg, bg) < 3 {
								issues = append(issues, model.Issue{Severity: model.SeverityWarning, Path: pPath + ".style.text.color",
									Message: fmt.Sprintf("low contrast between service caption %s and background %s (ratio %.2f < 3.0)", txt, back, ContrastRatio(fg, bg))})
							}
						}
					} else if ok && p.Label != "" && isPersonShape(p.Shape) {
						// A person's label renders in SCREEN SPACE below the
						// figure — never on a face — so the readable pairing
						// is text vs the CANVAS, not text vs the body fill
						// (same reasoning as the iso_text exemption in (b)).
						if bgOK {
							if cr := ContrastRatio(bgLum, txtLum); cr < 3.0 {
								issues = append(issues, model.Issue{
									Severity: model.SeverityWarning,
									Path:     pPath + ".style.text.color",
									Message:  fmt.Sprintf("low contrast between canvas background %s and person label text %s (ratio %.2f < 3.0) — person labels render on the canvas below the figure", canvasBg, txt, cr),
								})
							}
						}
					} else if ok && p.Label != "" {
						// Track the worst stop (for the warning) AND the best (for
						// the error). A gradient is flagged if ANY stop is low
						// contrast, but only escalated to an error when EVEN ITS
						// MOST READABLE stop is near-invisible — so a small light
						// sheen highlight over an otherwise-dark face (where the
						// label is plainly readable) stays a warning, while a solid
						// dark-on-dark face (every stop fails) is an error.
						worst, best, worstFill := math.Inf(1), math.Inf(-1), fill
						for _, f := range style.TopFillColors(eff) {
							if fl, ok := style.LumOf(f); ok {
								cr := ContrastRatio(fl, txtLum)
								if cr < worst {
									worst, worstFill = cr, f
								}
								if cr > best {
									best = cr
								}
							}
						}
						if !math.IsInf(worst, 1) && worst < 3.0 {
							sev, bound := model.SeverityWarning, "3.0"
							if best < 1.5 {
								sev, bound = model.SeverityError, "1.5 across the whole face — text is effectively invisible"
							}
							issues = append(issues, model.Issue{
								Severity: sev,
								Path:     pPath + ".style.fill",
								Message:  fmt.Sprintf("low contrast between top fill %s and text %s (ratio %.2f < %s)", worstFill, txt, worst, bound),
							})
						}
					}

					// b) top fill vs canvas background — skipped when the part
					// separates itself from the canvas via shadow/outline/stroke,
					// or is an iso_text (text-only: it has no real box, so its fill
					// is deliberately the background; its readability is the
					// text-vs-background contrast tested in (a), not this).
					if bgOK && !visuallySeparated(eff) && p.Shape != "iso_text" {
						cr := ContrastRatio(fillLum, bgLum)
						if cr < 1.5 {
							issues = append(issues, model.Issue{
								Severity: model.SeverityWarning,
								Path:     pPath + ".style.fill",
								Message:  fmt.Sprintf("top fill %s is nearly indistinguishable from canvas background %s (ratio %.2f < 1.5)", fill, canvasBg, cr),
							})
						}
					}

					// c) icon vs top fill — the default ink color (#1F2937) is used
					// when no /light or /RRGGBB suffix is present. On a dark top face
					// that ink is invisible. Warn so authors add /light (or /RRGGBB).
					if p.Icon != "" && fillLum < 0.18 {
						uri := p.Icon
						hasSuffix := strings.Contains(uri, "/light") ||
							style.IconHasColorSuffix(uri)
						isBuiltin := strings.HasPrefix(uri, "iso://glyph/") ||
							strings.HasPrefix(uri, "iso://si/") ||
							strings.HasPrefix(uri, "iso://brand/")
						if isBuiltin && !hasSuffix {
							issues = append(issues, model.Issue{
								Severity: model.SeverityWarning,
								Path:     pPath + ".icon",
								Message:  fmt.Sprintf("icon %q uses default ink color on a dark top fill %s — add /light or /RRGGBB suffix (e.g. %s/light) so the icon is visible", uri, fill, uri),
								Suggest:  uri + "/light",
							})
						} else if !isBuiltin && fillLum < 0.18 {
							issues = append(issues, model.Issue{
								Severity: model.SeverityWarning,
								Path:     pPath + ".icon",
								Message:  fmt.Sprintf("external icon on dark top fill %s — verify the icon has a light-colored or transparent background so it is visible (isotopo cannot check external icon colors)", fill),
							})
						}
					}
				}

				// c) group/boundary vs direct children — skipped when the child
				// separates itself from the tray by a NON-fill channel (border,
				// drop shadow, glow). Premium card styles (e.g. white card on a
				// white tray) read fine via the shadow/border; only a child with
				// no such channel actually melts into the slab.
				if model.IsContainerShape(p.Shape) && fillOK {
					for _, child := range p.Parts {
						if child == nil {
							continue
						}
						childEff := style.ResolveStyleWithRole(doc.Theme, child.Shape, child.Role, child.Preset, child.Style)
						if visuallySeparated(childEff) {
							continue
						}
						childFill := style.TopFillColor(childEff)
						if childLum, ok := style.LumOf(childFill); ok {
							cr := ContrastRatio(fillLum, childLum)
							if cr < 1.3 {
								childPath := fmt.Sprintf("%s.parts[%s]", pPath, child.ID)
								issues = append(issues, model.Issue{
									Severity: model.SeverityWarning,
									Path:     childPath + ".style.fill",
									Message:  fmt.Sprintf("child top fill %s has low contrast against group fill %s (ratio %.2f < 1.3) and no border/shadow to separate them", childFill, fill, cr),
								})
							}
						}
					}
					walkContrast(p.Parts, pPath)
				} else {
					walkContrast(p.Parts, pPath)
				}
			}
		}
		walkContrast(n.Parts, prefix)
	}
	issues = append(issues, cloudFaceIssues(doc)...)
	issues = append(issues, bodyOcclusionIssues(doc)...)
	return issues
}

// LabelIssues checks label truncation risk (item 2) and label length (item 3).
func LabelIssues(doc *model.Document) []model.Issue {
	if doc == nil {
		return nil
	}
	var issues []model.Issue

	for nodeID, n := range doc.Nodes {
		prefix := fmt.Sprintf("nodes.%s", nodeID)
		var walkLabel func(parts []*model.CompositePart, pathPrefix string)
		walkLabel = func(parts []*model.CompositePart, pathPrefix string) {
			for _, p := range parts {
				if p == nil {
					continue
				}
				pPath := fmt.Sprintf("%s.parts[%s]", pathPrefix, p.ID)
				if p.ID == "" {
					pPath = pathPrefix + ".parts[?]"
				}

				// Only leaf parts (non-container, or container but we still check label)
				if p.Label != "" {
					// Item 3: label length
					runes := []rune(p.Label)
					if len(runes) > 40 {
						issues = append(issues, model.Issue{
							Severity: model.SeverityWarning,
							Path:     pPath + ".label",
							Message:  fmt.Sprintf("label is long (%d chars); consider using a shorter label or splitting into label+sublabel", len(runes)),
						})
					}

					// Item 2: truncation risk
					if p.Geom != nil && p.Geom.W > 0 {
						// Rune-aware estimate — byte counting inflated
						// CJK labels ~3× (3 bytes per ideograph).
						estPx := typography.EstimateLabelPx(p.Label)
						availPx := int(p.Geom.W * 40 * 0.9 * 0.95)
						if estPx > availPx {
							issues = append(issues, model.Issue{
								Severity: model.SeverityWarning,
								Path:     pPath + ".label",
								Message:  fmt.Sprintf("label may be truncated: estimated width %dpx exceeds node width %dupx", estPx, int(p.Geom.W*40)),
							})
						}
					}
				}

				walkLabel(p.Parts, pPath)
			}
		}
		walkLabel(n.Parts, prefix)
	}
	return issues
}
