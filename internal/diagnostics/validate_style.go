package diagnostics

import (
	"fmt"
	"sort"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
)

// faceSplitIssues warns when a style flag is set that the target shape will
// silently drop, so no styling is a silent no-op:
//
//   - effects.faceSplit applies only to the rounded box family (needs
//     cornerRadius>0): a sharp box already shades its faces independently,
//     and a non-box shape ignores it entirely.
//   - style.faces / effects.pattern on a person: the person renderer has no
//     face polygons / top face for them — use palette (+ gradients) instead.
func faceSplitIssues(doc *model.Document) []model.Issue {
	if doc == nil {
		return nil
	}
	var issues []model.Issue
	for nodeID, n := range doc.Nodes {
		prefix := fmt.Sprintf("nodes.%s", nodeID)
		var walk func(parts []*model.CompositePart, path string)
		walk = func(parts []*model.CompositePart, path string) {
			for _, p := range parts {
				if p == nil {
					continue
				}
				pPath := fmt.Sprintf("%s.parts[%s]", path, p.ID)
				eff := style.ResolveStyleWithRole(doc.Theme, p.Shape, p.Role, p.Preset, p.Style)
				if eff != nil && eff.Effects != nil && eff.Effects.FaceSplit != nil && *eff.Effects.FaceSplit {
					cr := 0.0
					if eff.Effects.CornerRadius != nil {
						cr = *eff.Effects.CornerRadius
					}
					switch {
					case !style.BoxFamilyShape(p.Shape):
						issues = append(issues, model.Issue{
							Severity: model.SeverityWarning,
							Path:     pPath + ".style.effects.faceSplit",
							Message:  fmt.Sprintf("faceSplit applies only to the rounded box family; shape %q ignores it", p.Shape),
						})
					case cr <= 0:
						issues = append(issues, model.Issue{
							Severity: model.SeverityWarning,
							Path:     pPath + ".style.effects.faceSplit",
							Message:  "faceSplit has no effect without cornerRadius>0 — a sharp box already shades its left/right faces independently",
						})
					}
				}
				// person style-support lint rides the same "unsupported style
				// on shape" pass. The person renderer takes palette fills /
				// gradients and the silhouette effects (outline / dropShadow /
				// backglow), but has no face polygons for style.faces or a top
				// face for effects.pattern — both are silently dropped, so an
				// author who styled a person that way should hear about it.
				if isPersonShape(p.Shape) && eff != nil {
					if len(eff.Faces) > 0 {
						issues = append(issues, model.Issue{
							Severity: model.SeverityWarning,
							Path:     pPath + ".style.faces",
							Message:  fmt.Sprintf("style.faces is ignored on shape %q — style the body with palette.left/right (or leftGradient/rightGradient; topGradient shades both halves)", p.Shape),
						})
					}
					if eff.Effects != nil && eff.Effects.Pattern != nil && eff.Effects.Pattern.Kind != "" {
						issues = append(issues, model.Issue{
							Severity: model.SeverityWarning,
							Path:     pPath + ".style.effects.pattern",
							Message:  fmt.Sprintf("effects.pattern is not supported on shape %q (no top face to tile) and is ignored", p.Shape),
						})
					}
				}
				walk(p.Parts, pPath)
			}
		}
		walk(n.Parts, prefix)
	}
	return issues
}

// isPersonShape reports whether a shape name lowers to the person renderer
// (mirrors the alias set in translate.go / fields.go).
func isPersonShape(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "person", "c4-person", "c4_person":
		return true
	}
	return false
}

// cloudFaceIssues warns when a cloud part's OWN style sets a right-face colour
// (palette.right or palette.rightGradient). The cloud renders exactly two
// surfaces — the crown (palette.top / topGradient) and one wrap-around side
// band (palette.left / leftGradient); there is no discrete right face, so a
// right value is silently dropped by the renderer. Only the node's own style
// is read (not the theme-resolved one): a theme-wide palette legitimately
// carries `right` for the box family, and flagging every themed cloud for it
// would be noise, whereas a right colour written on the cloud itself is an
// authoring mistake worth surfacing.
func cloudFaceIssues(doc *model.Document) []model.Issue {
	if doc == nil {
		return nil
	}
	var issues []model.Issue
	nodeIDs := make([]string, 0, len(doc.Nodes))
	for id := range doc.Nodes {
		nodeIDs = append(nodeIDs, id)
	}
	sort.Strings(nodeIDs) // stable issue order regardless of map iteration
	for _, nodeID := range nodeIDs {
		n := doc.Nodes[nodeID]
		if n == nil {
			continue
		}
		prefix := fmt.Sprintf("nodes.%s", nodeID)
		var walk func(parts []*model.CompositePart, pathPrefix string)
		walk = func(parts []*model.CompositePart, pathPrefix string) {
			for _, p := range parts {
				if p == nil {
					continue
				}
				pPath := fmt.Sprintf("%s.parts[%s]", pathPrefix, p.ID)
				if p.ID == "" {
					pPath = pathPrefix + ".parts[?]"
				}
				if p.Shape == "cloud" && p.Style != nil && p.Style.Palette != nil {
					pal := p.Style.Palette
					if pal.Right != "" {
						issues = append(issues, model.Issue{
							Severity: model.SeverityWarning,
							Path:     pPath + ".style.palette.right",
							Message:  fmt.Sprintf("palette.right %q is ignored on a cloud — it renders only a top crown and one wrap-around side band (palette.top/left, topGradient/leftGradient). Move the colour into palette.left or a leftGradient.", pal.Right),
							Suggest:  "move the colour into palette.left / leftGradient",
						})
					}
					if g := pal.RightGradient; g != nil && (g.From != "" || g.To != "") {
						issues = append(issues, model.Issue{
							Severity: model.SeverityWarning,
							Path:     pPath + ".style.palette.rightGradient",
							Message:  "palette.rightGradient is ignored on a cloud — it renders only a top crown and one wrap-around side band (palette.top/left, topGradient/leftGradient). Use leftGradient for the side band.",
							Suggest:  "use palette.leftGradient for the cloud's side band",
						})
					}
				}
				walk(p.Parts, pPath)
			}
		}
		walk(n.Parts, prefix)
	}
	return issues
}

// StyleConsistencyIssues finds clusters of nodes that share the same visual
// strategy (same preset, or same bucketed fill+stroke when no preset is used),
// then flags any node whose text color or icon suffix pattern is an outlier
// within its cluster.
//
// Algorithm:
//  1. Collect every non-container leaf part with resolved fill, textColor, icon.
//  2. Assign each a cluster key: preset name if set, else "<fillBucket>/<strokeBucket>".
//  3. For clusters of size ≥ 2, compute the majority text color and icon-suffix
//     pattern (none / light / hex).
//  4. Any part that disagrees with the majority emits a warning.
func StyleConsistencyIssues(doc *model.Document) []model.Issue {
	if doc == nil {
		return nil
	}

	type partInfo struct {
		id         string
		path       string
		clusterKey string
		textColor  string // resolved, lowercase #rrggbb
		iconSuffix string // "none", "light", or "hex"
	}

	var parts []partInfo

	for nodeID, n := range doc.Nodes {
		prefix := fmt.Sprintf("nodes.%s", nodeID)
		var walk func(ps []*model.CompositePart, pathPrefix string)
		walk = func(ps []*model.CompositePart, pathPrefix string) {
			for _, p := range ps {
				if p == nil {
					continue
				}
				pPath := fmt.Sprintf("%s.parts[%s]", pathPrefix, p.ID)
				if p.ID == "" {
					pPath = pathPrefix + ".parts[?]"
				}

				eff := style.ResolveStyleWithRole(doc.Theme, p.Shape, p.Role, p.Preset, p.Style)
				fill := style.TopFillColor(eff)

				// Cluster key
				key := ""
				if p.Preset != "" {
					key = "preset:" + p.Preset
				} else {
					key = "fill:" + luminanceBucket(fill) + "/stroke:" + resolvedStrokeBucket(eff)
				}

				// Cloud group titles and service captions have different roles,
				// even when both use the same light fill and stroke family.
				if doc.Canvas != nil && doc.Canvas.IconMode != "" && p.Shape == "group" {
					key = "group:" + key
				}

				// Icon suffix pattern
				suffix := "none"
				if p.Icon != "" {
					uri := p.Icon
					if strings.Contains(uri, "/light") {
						suffix = "light"
					} else if style.IconHasColorSuffix(uri) {
						suffix = "hex"
					}
				}

				parts = append(parts, partInfo{
					id:         p.ID,
					path:       pPath,
					clusterKey: key,
					textColor:  strings.ToLower(TextColor(eff)),
					iconSuffix: suffix,
				})

				walk(p.Parts, pPath)
			}
		}
		walk(n.Parts, prefix)
	}

	// Group by cluster key
	byCluster := map[string][]partInfo{}
	for _, pi := range parts {
		byCluster[pi.clusterKey] = append(byCluster[pi.clusterKey], pi)
	}

	var issues []model.Issue
	for _, cluster := range byCluster {
		if len(cluster) < 2 {
			continue
		}

		// Majority text color
		textFreq := map[string]int{}
		for _, pi := range cluster {
			if pi.textColor != "" {
				textFreq[pi.textColor]++
			}
		}
		majorityText := majorityKey(textFreq)

		// Majority icon suffix
		suffixFreq := map[string]int{}
		for _, pi := range cluster {
			if pi.iconSuffix != "none" {
				suffixFreq[pi.iconSuffix]++
			}
		}
		// Only consider suffix majority when most nodes in the cluster carry an icon
		iconsPresent := suffixFreq["light"] + suffixFreq["hex"]
		majorityIconSuffix := ""
		if iconsPresent*2 > len(cluster) { // strict majority have an icon
			majorityIconSuffix = majorityKey(suffixFreq)
		}

		for _, pi := range cluster {
			// Text color outlier
			if majorityText != "" && pi.textColor != "" && pi.textColor != majorityText {
				issues = append(issues, model.Issue{
					Severity: model.SeverityWarning,
					Path:     pi.path + ".style.text.color",
					Message: fmt.Sprintf(
						"node %q text color %s differs from the cluster majority %s — nodes sharing the same visual strategy (%s) should use consistent label colors",
						pi.id, pi.textColor, majorityText, pi.clusterKey),
				})
			}

			// Icon suffix outlier (only when the cluster has a clear majority)
			if majorityIconSuffix != "" && pi.iconSuffix != "none" && pi.iconSuffix != majorityIconSuffix {
				issues = append(issues, model.Issue{
					Severity: model.SeverityWarning,
					Path:     pi.path + ".icon",
					Message: fmt.Sprintf(
						"node %q uses icon suffix %q but cluster majority uses %q — nodes in the same visual group should use the same icon color convention",
						pi.id, pi.iconSuffix, majorityIconSuffix),
				})
			}
		}
	}
	return issues
}

// luminanceBucket buckets a hex fill colour into "dark", "mid", or "light"
// for cluster-key purposes when no preset is present.
func luminanceBucket(hex string) string {
	lum, ok := style.LumOf(hex)
	if !ok {
		return "unknown"
	}
	switch {
	case lum < 0.18:
		return "dark"
	case lum < 0.50:
		return "mid"
	default:
		return "light"
	}
}

// resolvedStrokeBucket returns the first two characters of the stroke color
// (enough to cluster by hue family) or "none" when no stroke is set.
func resolvedStrokeBucket(st *model.Style) string {
	if st == nil || st.Stroke == nil || st.Stroke.Color == "" {
		return "none"
	}
	c := strings.ToLower(strings.TrimPrefix(st.Stroke.Color, "#"))
	if len(c) >= 2 {
		return c[:2]
	}
	return c
}

// majorityKey returns the key with the highest count; ties go to lexically
// smaller key so the result is deterministic.
func majorityKey(freq map[string]int) string {
	best, bestCount := "", 0
	for k, cnt := range freq {
		if cnt > bestCount || (cnt == bestCount && k < best) {
			best, bestCount = k, cnt
		}
	}
	return best
}

// roundedSideBandMin is the cornerRadius at/above which a part's side renders as
// a single continuous "band" (one rounded silhouette) rather than discrete
// faces. Below it the rounding is a thin bevel where the dropped right face is
// visually negligible — so the warning below only fires once the band is real.
const roundedSideBandMin = 6.0

// roundedSideHueGap is the RGB distance above which a dropped right face is a
// real loss rather than normal iso shading. Bundled samples' left↔right shading
// tops out near 135 (same hue, different lightness); a clearly different right
// (e.g. green vs blue ≈ 361) is the footgun. 200 sits comfortably between.
const roundedSideHueGap = 200.0

// RoundedSideIgnoredIssues warns when an explicit solid palette.right is set on a
// part that renders ROUNDED (cornerRadius >= the band threshold, including the
// default-rounded group/boundary slab). The rounded renderer (iso25d/rounded.go)
// collapses the two side walls into one band whose colour comes from top + left
// (left = the band's bottom stop); it never reads the solid right face — so a
// right colour the author set is silently dropped. This is the negative feedback
// for that footgun: set cornerRadius:0 for distinct left/right faces, or fold the
// colour into palette.left / a side gradient.
func RoundedSideIgnoredIssues(doc *model.Document) []model.Issue {
	if doc == nil {
		return nil
	}
	var issues []model.Issue
	for nodeID, n := range doc.Nodes {
		if n == nil || n.Shape != "composite" {
			continue
		}
		walkRoundedSide(doc.Theme, n.Parts, fmt.Sprintf("nodes.%s", nodeID), &issues)
	}
	return issues
}

func walkRoundedSide(theme *model.Theme, parts []*model.CompositePart, path string, issues *[]model.Issue) {
	for i, p := range parts {
		if p == nil {
			continue
		}
		ppath := fmt.Sprintf("%s.parts[%d]", path, i)
		if p.ID != "" {
			ppath = fmt.Sprintf("%s.parts[%s]", path, p.ID)
		}
		merged := style.ResolveStyleWithRole(theme, p.Shape, p.Role, p.Preset, p.Style)
		if merged != nil && merged.Palette != nil {
			pal := merged.Palette
			// The band's bottom colour comes from left (or top if left is unset).
			// Only flag when the dropped right is FAR from that — normal iso
			// shading (right a shade off left) renders fine as the band.
			ref := pal.Left
			if ref == "" {
				ref = pal.Top
			}
			if pal.Right != "" && colorDistFar(pal.Right, ref) &&
				effectiveCornerRadius(p, merged) >= roundedSideBandMin {
				*issues = append(*issues, model.Issue{
					Severity: model.SeverityWarning,
					Path:     ppath + ".style.palette.right",
					Message: fmt.Sprintf("palette.right %q is ignored on a rounded part (cornerRadius >= %.0f) — the rounded side renders as one band driven by top + left; the right face is dropped. Set effects.cornerRadius: 0 for distinct left/right faces, or move the colour into palette.left / a side gradient.",
						pal.Right, roundedSideBandMin),
					Suggest: "set effects.cornerRadius: 0 for distinct left/right faces, or fold the colour into palette.left",
				})
			}
		}
		if len(p.Parts) > 0 {
			walkRoundedSide(theme, p.Parts, ppath, issues)
		}
	}
}

// effectiveCornerRadius is the radius the part will actually render at: the
// resolved style value if set, else the default-rounded slab for a preset-less
// group/boundary, else 0 (sharp).
func effectiveCornerRadius(p *model.CompositePart, merged *model.Style) float64 {
	if merged != nil && merged.Effects != nil && merged.Effects.CornerRadius != nil {
		return *merged.Effects.CornerRadius
	}
	if model.IsContainerShape(p.Shape) && p.Preset == "" {
		return scene.DefaultGroupCornerRadius
	}
	return 0
}

// colorDistFar reports whether two colours are perceptually far apart (Euclidean
// RGB distance > roundedSideHueGap). Non-#RRGGBB values (named colours, alpha,
// gradients) are unjudgeable → false, so the check stays quiet rather than
// guessing.
func colorDistFar(a, b string) bool {
	ar, ag, ab, oka := style.ParseHex6(a)
	br, bg, bb, okb := style.ParseHex6(b)
	if !oka || !okb {
		return false
	}
	dr, dg, db := float64(ar-br), float64(ag-bg), float64(ab-bb)
	return dr*dr+dg*dg+db*db > roundedSideHueGap*roundedSideHueGap
}
