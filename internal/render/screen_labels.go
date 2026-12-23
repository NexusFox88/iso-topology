package render

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
	"github.com/NexusFox88/iso-topology/internal/typography"
	"github.com/NexusFox88/iso-topology/iso25d"
	"github.com/NexusFox88/iso-topology/textmetrics"
)

// InjectScreenLabels appends screen-space horizontal label boxes for any
// part flagged with `style.text.orient: screen`. The label sits centred
// horizontally on the part's projected (top-face centre) and slightly
// below the iso shape's projected bounding box.
func InjectScreenLabels(svg string, infos []scene.PartInfo, extraObstacles []geometry.ScreenRect) (string, []geometry.ScreenRect) {
	return InjectScreenLabelsWithInfo(svg, infos, extraObstacles, nil)
}

func InjectScreenLabelsWithInfo(svg string, infos []scene.PartInfo, extraObstacles []geometry.ScreenRect, labels *[]typography.ScreenLabel) (string, []geometry.ScreenRect) {
	return injectScreenLabelsProtected(svg, infos, extraObstacles, labels, routing.ScreenLabelProtection{})
}

func injectScreenLabelsProtected(svg string, infos []scene.PartInfo, extraObstacles []geometry.ScreenRect, labels *[]typography.ScreenLabel, protection routing.ScreenLabelProtection) (string, []geometry.ScreenRect) {
	var observed []typography.ScreenLabel
	project := geometry.ProjectIso
	any := false
	for _, p := range infos {
		if p.ScreenLabel != "" || protection.Icons[p.Id] != "" {
			any = true
			break
		}
	}
	if !any {
		return svg, nil
	}
	tx, ty := scene.PartsScreenOrigin(infos)

	// v2.8 — screen-space text contract: labels must not cross or
	// touch any part's projection, and prefer the picture's periphery.
	partRects := routing.CaptionScreenRects(infos, protection.ServiceDiagram)
	sceneCx, sceneCy := routing.SceneCenter(partRects)
	obstacles := append(append([]geometry.ScreenRect(nil), partRects...), extraObstacles...)
	var placed []geometry.ScreenRect

	byID := make(map[string]scene.PartInfo, len(infos))
	for _, p := range infos {
		if p.Id != "" {
			byID[p.Id] = p
		}
	}
	// Prepare optional content envelopes before using precise model placement.
	// Unsupported visual effects keep the conservative fallback.
	if protection.ModelPrecise && protection.Prepare != nil {
		protection.Prepare(&protection)
		protection.Prepare = nil
	}
	protection.ModelPrecise = protection.ModelPrecise && !protection.ModelUncertain
	regions := make([]geometry.ScreenRegion, len(infos))
	if protection.ModelPrecise {
		for i, p := range infos {
			if p.Id != "" {
				regions[i] = routing.PartBodyRegion(p, tx, ty)
			}
		}
	}
	var placements []routing.ScreenLabelPlacement
	surfaceLabels := map[int]bool{}
	for i, p := range infos {
		if p.ScreenLabel == "" && protection.Icons[p.Id] == "" {
			continue
		}
		// Preferred (legacy) spot: under the part's bottom-front corner.
		bottomFrontX, bottomFrontY := project(p.OffWX+p.W/2, p.OffWY+p.D, p.OffWZ)
		cx := bottomFrontX + tx
		baseY := bottomFrontY + ty + 14 // 14px gap under the part

		if protection.ServiceDiagram && (p.Shape == "circle" || p.Shape == "person") {
			cx = (partRects[i].X0 + partRects[i].X1) / 2
			baseY = partRects[i].Y1 + 6
		}

		text := p.ScreenLabel
		family := p.LabelFamily
		if family == "" {
			family = "Inter, sans-serif"
		}
		weight := p.LabelWeight
		if weight == "" {
			weight = "600"
		}
		fontSize := p.LabelFontSize
		block := typography.LayoutScreenText(text, family, weight, fontSize)
		if _, native := protection.SurfaceLabels[p.Id]; native {
			block = typography.LayoutAssemblyCaption(text, family, weight, fontSize)
		}
		if protection.Icons[p.Id] != "" {
			iconSize := math.Max(16, block.Size*1.2)
			block.Width += iconSize + 6
			height := math.Max(block.Height, iconSize+10)
			for line := range block.Lines {
				block.Lines[line].Baseline += (height - block.Height) / 2
			}
			block.Height = height
		}
		boxW, boxH := block.Width, block.Height
		if block.Font != nil {
			family, weight, fontSize = "Source Sans Pro", block.Font.Weight(), block.Size
		}

		// Bound-font chips reserve their full measured area, including clearance
		// from their own projected body. Legacy estimates retain the existing
		// hanging-caption policy for the owning part.
		// A containing tray is the floor the node stands on, not an obstacle
		// that should eject its caption from the entire group. Keep sibling
		// trays, actual node bodies, group captions and settled text protected.
		supports := map[string]bool{}
		localCaption := p.Shape == "model" || p.ParentID != "" && (protection.ServiceDiagram || p.LabelBg == "" && p.LabelBorder == "")
		if localCaption {
			for parent := p.ParentID; parent != "" && !supports[parent]; parent = byID[parent].ParentID {
				supports[parent] = true
			}
		}
		others := make([]geometry.ScreenRect, 0, len(obstacles))
		for j, o := range obstacles {
			if j < len(infos) && infos[j].IsSubstrate && supports[infos[j].Id] {
				continue
			}
			if j == i && block.Font == nil {
				continue
			}
			others = append(others, o)
		}
		bx, by := routing.PlaceTextBox(boxW, boxH, partRects[i], cx-boxW/2, baseY, sceneCx, sceneCy, others)
		if localCaption && block.Font != nil {
			bx, by = routing.PlaceModelCaption(boxW, boxH, partRects[i], cx-boxW/2, baseY, others)
			if protection.ModelPrecise {
				blocked := func(box geometry.ScreenRect) bool {
					if geometry.Collides(box, protection.ModelRects) || routing.ConnectorTextStrokeHits(box, protection.ModelStrokes) {
						return true
					}
					for _, prior := range placements {
						if box.Intersects(prior.Rect()) {
							return true
						}
					}
					for j, peer := range infos {
						if peer.IsSubstrate && supports[peer.Id] {
							continue
						}
						if len(regions[j]) == 0 {
							if box.Intersects(partRects[j]) {
								return true
							}
							continue
						}
						if routing.ModelCaptionBodyHits(box, regions[j]) {
							return true
						}
					}
					return false
				}
				if x, y, ok := routing.PlaceModelCaptionClear(boxW, boxH, partRects[i], cx-boxW/2, baseY, blocked); ok {
					bx, by = x, y
				}
			}
		}
		// A surface caption is explicit. Its measured rectangle must fit the
		// visible owner and avoid every foreign body and previously placed label.
		// Failed fits retain the ordinary external caption; no font is shrunk.
		surface := false
		if protection.SurfaceLabels[p.Id] && p.Body != nil && p.Body.TopAnchor != nil && block.Font != nil {
			a, mounted := routing.ModelCaptionMount(p.Body)
			x, y := project(p.OffWX+a[0], p.OffWY+a[1], p.OffWZ+a[2])
			candidate := geometry.ScreenRect{X0: x + tx - boxW/2, Y0: y + ty - boxH/2, X1: x + tx + boxW/2, Y1: y + ty + boxH/2}
			originX, originY := project(p.OffWX, p.OffWY, p.OffWZ)
			localBox := geometry.ScreenRect{X0: candidate.X0 - originX - tx, Y0: candidate.Y0 - originY - ty, X1: candidate.X1 - originX - tx, Y1: candidate.Y1 - originY - ty}
			fits := mounted && routing.ModelCaptionFits(p.Body, a[2], localBox)
			for j, peer := range infos {
				if j != i && !(peer.IsSubstrate && supports[peer.Id]) && routing.ModelCaptionBodyHits(candidate, routing.PartBodyRegion(peer, tx, ty)) {
					fits = false
				}
			}
			for _, prior := range placements {
				if candidate.Intersects(prior.Rect()) {
					fits = false
				}
			}
			if geometry.Collides(candidate, protection.ModelRects) || routing.ConnectorTextStrokeHits(candidate, protection.ModelStrokes) {
				fits = false
			}
			if fits {
				bx, by, surface = candidate.X0, candidate.Y0, true
				surfaceLabels[i] = true
			}
		}
		placements = append(placements, routing.ScreenLabelPlacement{Index: i, Block: block, Family: family, Weight: weight, X: bx, Y: by, Preferred: surface || bx == cx-boxW/2 && by == baseY})
		obstacles = append(obstacles, geometry.ScreenRect{X0: bx, Y0: by, X1: bx + boxW, Y1: by + boxH})
	}
	routing.CompactScreenLabels(placements, partRects, obstacles[:len(partRects)+len(extraObstacles)], protection)
	var sb strings.Builder
	sb.WriteString(`<g data-layer="screen-labels">`)
	boundFonts := map[string]bool{}
	for _, f := range textmetrics.FontsInSVG(svg) {
		boundFonts[f.Hash()] = true
	}
	maxLabelY, maxLabelX := 0.0, 0.0
	minLabelX, minLabelY := math.Inf(1), math.Inf(1)
	for _, placement := range placements {
		i, block := placement.Index, placement.Block
		p := infos[i]
		text, family, weight := p.ScreenLabel, placement.Family, placement.Weight
		boxW, boxH, fontSize := block.Width, block.Height, block.Size
		cx, baseY := placement.X+boxW/2, placement.Y
		if block.Font != nil && !boundFonts[block.Font.Hash()] {
			sb.WriteString(block.Font.CSS())
			boundFonts[block.Font.Hash()] = true
		}
		if labels != nil {
			textCX := cx
			if protection.Icons[p.Id] != "" {
				textCX += (math.Max(16, block.Size*1.2) + 6) / 2
			}
			observation := ObserveScreenLabel(i, p, block, textCX, baseY, family, weight)
			observation.Bounds.X = geometry.SvgCoord(cx - block.Width/2)
			observed = append(observed, observation)
		}
		placed = append(placed, geometry.ScreenRect{X0: placement.X, Y0: placement.Y, X1: placement.X + boxW, Y1: placement.Y + boxH})
		bg := p.LabelBg
		_, nativeCaption := protection.SurfaceLabels[p.Id]
		if (surfaceLabels[i] || nativeCaption) && bg == "" {
			bg = "#FCFCFA"
			if lum, ok := style.LumOf(p.LabelColor); ok && lum > .4 || strings.EqualFold(p.LabelColor, "white") {
				bg = "#18232D"
			}
		}
		if bg == "" {
			bg = "transparent"
		}
		border := p.LabelBorder
		if border == "" {
			border = "none"
		}
		color := p.LabelColor
		if color == "" {
			color = "#FFFFFF"
			// The legacy default is white. For service labels with a
			// known opaque backing, choose the higher contrast ink.
			if protection.ServiceDiagram {
				if lum, ok := style.LumOf(bg); ok && (lum+0.05)/0.05 > 1.05/(lum+0.05) || strings.EqualFold(bg, "white") {
					color = "#000000"
				}
			}
		}
		// v2.10 — a screen-space label is now a first-class interactive node:
		// wrap it in a <g data-part-id> (so Studio's hover/click/drag wiring
		// picks it up) and lay a transparent full-box hit-rect under it with
		// pointer-events:all, so the WHOLE label area is grabbable — not just
		// the glyph strokes — and clicks map back to this part's id/source.
		gidAttr := ""
		if p.Id != "" {
			gidAttr = fmt.Sprintf(` data-part-id="%s"`, svgdoc.EscAttr(p.Id))
		}
		fmt.Fprintf(&sb, `<g data-screen-label="1"%s>`, gidAttr)
		fmt.Fprintf(&sb,
			`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="transparent" pointer-events="all"/>`,
			cx-boxW/2, baseY, boxW, boxH,
		)
		if bg != "transparent" || border != "none" {
			strokeAttr := ""
			if border != "none" {
				strokeAttr = fmt.Sprintf(` stroke="%s" stroke-width="1"`, border)
			}
			fmt.Fprintf(&sb,
				`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="2" ry="2" fill="%s"%s/>`,
				cx-boxW/2, baseY, boxW, boxH, bg, strokeAttr,
			)
		}
		textCX := cx
		if icon := protection.Icons[p.Id]; icon != "" {
			size := math.Max(16, block.Size*1.2)
			textCX += (size + 6) / 2
			fmt.Fprintf(&sb, `<image data-caption-icon="1" x="%.2f" y="%.2f" width="%.2f" height="%.2f" href="%s"/>`, cx-boxW/2+8, baseY+(boxH-size)/2, size, size, svgdoc.EscAttr(iso25d.ResolveBrandIcon(icon)))
		}
		if len(block.Lines) > 0 {
			for _, line := range block.Lines {
				fmt.Fprintf(&sb,
					`<text x="%.2f" y="%.2f" font-family="%s" font-size="%.2f" font-weight="%s" fill="%s" text-anchor="middle" xml:space="preserve" xml:lang="en" lang="en" style="white-space:pre;font-kerning:normal;font-variant-ligatures:normal">%s</text>`,
					textCX, baseY+line.Baseline, svgdoc.EscAttr(family), fontSize, svgdoc.EscAttr(weight), color, svgdoc.EscapeXML(line.Text),
				)
			}
		} else {
			fmt.Fprintf(&sb,
				`<text x="%.2f" y="%.2f" dy=".35em" font-family="%s" font-size="%.1f" font-weight="%s" fill="%s" text-anchor="middle">%s</text>`,
				textCX, baseY+boxH/2, svgdoc.EscAttr(family), fontSize, svgdoc.EscAttr(weight), color, svgdoc.EscapeXML(text),
			)
		}
		sb.WriteString(`</g>`)
		if labelBottom := baseY + boxH; labelBottom > maxLabelY {
			maxLabelY = labelBottom
		}
		if labelRight := cx + boxW/2; labelRight > maxLabelX {
			maxLabelX = labelRight
		}
		minLabelX = math.Min(minLabelX, cx-boxW/2)
		minLabelY = math.Min(minLabelY, baseY)
	}
	sb.WriteString(`</g>`)
	idx := strings.LastIndex(svg, "</svg>")
	if idx < 0 {
		return svg, placed
	}
	const pad = 12.0
	out := svgdoc.GrowViewBox(svg[:idx]+sb.String()+svg[idx:], maxLabelX+pad, maxLabelY+pad)
	// Periphery placement can spill past the LEFT/TOP origin too.
	if minLabelX < pad || minLabelY < pad {
		out = svgdoc.GrowViewBoxAround(out, svgdoc.MinSvgRect{
			MinX: minLabelX - pad, MinY: minLabelY - pad,
			MaxX: maxLabelX + pad, MaxY: maxLabelY + pad,
		})
	}
	if labels != nil {
		*labels = append(*labels, observed...)
	}
	return out, placed
}

func ObserveScreenLabel(index int, p scene.PartInfo, block typography.ScreenTextBlock, cx, y float64, family, weight string) typography.ScreenLabel {
	out := typography.ScreenLabel{PartID: p.Id, PartIndex: index,
		Bounds:     typography.ScreenLabelRect{X: geometry.SvgCoord(cx - block.Width/2), Y: geometry.SvgCoord(y), Width: geometry.SvgCoord(block.Width), Height: geometry.SvgCoord(block.Height)},
		FontFamily: family, FontWeight: weight, TextMetrics: "estimated-advance"}
	if block.Font == nil {
		// Legacy text is emitted at one decimal, while its box was computed
		// with the requested size. Observe that real contract without fixing it
		// by silently inventing known glyph bounds for an arbitrary font.
		out.FontSize, _ = strconv.ParseFloat(strconv.FormatFloat(block.Size, 'f', 1, 64), 64)
		if len(block.Lines) > 0 {
			out.FontSize = geometry.SvgCoord(block.Size)
			for _, line := range block.Lines {
				out.Lines = append(out.Lines, typography.ScreenLabelLine{Text: line.Text, X: geometry.SvgCoord(cx), Baseline: geometry.SvgCoord(y + line.Baseline)})
			}
		} else {
			out.Lines = []typography.ScreenLabelLine{{Text: p.ScreenLabel, X: geometry.SvgCoord(cx), Baseline: geometry.SvgCoord(y+block.Height/2) + .35*out.FontSize}}
		}
		return out
	}
	out.FontSize, out.TextMetrics, out.FontHash = block.Size, "shaped-ink", block.Font.Hash()
	for _, line := range block.Lines {
		x, baseline := geometry.SvgCoord(cx), geometry.SvgCoord(y+line.Baseline)
		m := block.Font.Measure(line.Text)
		advance := m.Advance * out.FontSize
		l := typography.ScreenLabelLine{Text: line.Text, X: x, Baseline: baseline, Advance: &advance}
		if m.HasInk {
			l.InkBounds = &typography.ScreenLabelRect{X: x + (m.Left-m.Advance/2)*out.FontSize, Y: baseline + m.Top*out.FontSize,
				Width: (m.Right - m.Left) * out.FontSize, Height: (m.Bottom - m.Top) * out.FontSize}
		}
		out.Lines = append(out.Lines, l)
	}
	return out
}
