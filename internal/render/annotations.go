package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
	"github.com/MarkovWangRR/iso-topology/internal/svgdoc"
	"github.com/MarkovWangRR/iso-topology/textmetrics"
)

func injectAnnotations(svg string, anns []*model.Annotation, infos []scene.PartInfo, extraObstacles []geometry.ScreenRect) string {
	if len(anns) == 0 || len(infos) == 0 {
		return svg
	}
	project := geometry.ProjectIso
	tx, ty := scene.PartsScreenOrigin(infos)

	// v2.8 — same screen-space contract as labels: never cross or
	// touch a part; pick the most peripheral collision-free spot.
	partRects := routing.PartScreenRects(infos)
	sceneCx, sceneCy := routing.SceneCenter(partRects)
	obstacles := append(append([]geometry.ScreenRect(nil), partRects...), extraObstacles...)

	byID := make(map[string]scene.PartInfo, len(infos))
	anchorRectByID := make(map[string]geometry.ScreenRect, len(infos))
	for i, p := range infos {
		if p.Id != "" {
			byID[p.Id] = p
			anchorRectByID[p.Id] = partRects[i]
		}
	}

	var sb strings.Builder
	sb.WriteString(`<g data-layer="annotations" font-family="Inter, sans-serif">`)
	maxRightX, maxBottomY := 0.0, 0.0
	minAnnX, minAnnY := math.Inf(1), math.Inf(1)
	for _, a := range anns {
		p, ok := byID[a.Anchor]
		if !ok {
			continue
		}
		// Anchor on the top-face centre — visually the part's "head".
		ax, ay := project(p.OffWX+p.W/2, p.OffWY+p.D/2, p.OffWZ+p.H)
		ax += tx
		ay += ty
		// v3.0 — box positions are measured from the part's projected
		// RECT edges. Measuring every side from the top-face centre made
		// side:bottom land inside the body (a part extends far below its
		// top centre), so the collision search always bounced it to the
		// top — side: bottom literally behaved like side: top.
		ar := anchorRectByID[a.Anchor]
		acx, acy := (ar.X0+ar.X1)/2, (ar.Y0+ar.Y1)/2

		side := a.Side
		if side == "" {
			side = "right"
		}
		dist := a.Distance
		if dist <= 0 {
			dist = 28
		}
		fontSize := a.FontSize
		if fontSize <= 0 {
			fontSize = 12
		}
		bg := a.Bg
		if bg == "" {
			bg = "#FFFFFF"
		}
		border := a.Border
		if border == "" {
			border = "#1F2937"
		}
		color := a.Color
		if color == "" {
			color = "#1F2937"
		}

		lines := strings.Split(a.Text, "\n")
		// v3.1 — measure display width, not bytes: CJK and box-drawing
		// glyphs are multi-byte AND wider than latin, so byte counting
		// over- and under-sizes the box depending on script.
		widest := 0.0
		for _, l := range lines {
			w := 0.0
			for _, rn := range l {
				if rn >= 0x2500 && rn <= 0x257F { // box-drawing rules
					w += textmetrics.BoxDrawingEm
				} else {
					w += textmetrics.RuneEm(rn, textmetrics.NarrowAnnotation)
				}
			}
			if w > widest {
				widest = w
			}
		}
		boxW := widest*fontSize + 20
		boxH := float64(len(lines))*(fontSize+4) + 14

		posFor := func(s string, d float64) (float64, float64) {
			switch s {
			case "top":
				return acx - boxW/2, ar.Y0 - d - boxH
			case "bottom":
				return acx - boxW/2, ar.Y1 + d
			case "left":
				return ar.X0 - d - boxW, acy - boxH/2
			default: // right
				return ar.X1 + d, acy - boxH/2
			}
		}
		// Candidate order is SIDE-major for consistency: the author's
		// side is exhausted at every distance before any other side is
		// tried; fallback sides are ordered periphery-first.
		outX, outY := ax-sceneCx, ay-sceneCy
		sideScore := func(s string) float64 {
			switch s {
			case "top":
				return -outY
			case "bottom":
				return outY
			case "left":
				return -outX
			default:
				return outX
			}
		}
		sides := []string{side}
		for _, s2 := range []string{"top", "right", "bottom", "left"} {
			if s2 != side {
				sides = append(sides, s2)
			}
		}
		rest := sides[1:]
		for i := 0; i < len(rest); i++ {
			for j := i + 1; j < len(rest); j++ {
				if sideScore(rest[j]) > sideScore(rest[i])+1e-9 {
					rest[i], rest[j] = rest[j], rest[i]
				}
			}
		}
		bx, by := posFor(side, dist)
		found := false
		for _, s2 := range sides {
			for _, d := range []float64{dist, dist + 45, dist + 90, dist + 140} {
				cx2, cy2 := posFor(s2, d)
				c := geometry.ScreenRect{X0: cx2, Y0: cy2, X1: cx2 + boxW, Y1: cy2 + boxH}
				if !geometry.Collides(c, obstacles) {
					bx, by, side = cx2, cy2, s2
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		obstacles = append(obstacles, geometry.ScreenRect{X0: bx, Y0: by, X1: bx + boxW, Y1: by + boxH})

		// Leader line: from the silhouette edge FACING the box to the
		// box's nearest edge — never across the node's own body.
		var lx2, ly2 float64
		switch side {
		case "top":
			lx2, ly2 = bx+boxW/2, by+boxH
		case "bottom":
			lx2, ly2 = bx+boxW/2, by
		case "left":
			lx2, ly2 = bx+boxW, by+boxH/2
		default:
			lx2, ly2 = bx, by+boxH/2
		}
		lx1, ly1 := routing.LeaderStart(anchorRectByID[a.Anchor], lx2, ly2)
		fmt.Fprintf(&sb,
			`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="%s" stroke-width="1" stroke-dasharray="3 3"/>`,
			lx1, ly1, lx2, ly2, svgdoc.EscAttr(border),
		)
		fmt.Fprintf(&sb,
			`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="6" ry="6" fill="%s" stroke="%s" stroke-width="1"/>`,
			bx, by, boxW, boxH, svgdoc.EscAttr(bg), svgdoc.EscAttr(border),
		)
		for i, line := range lines {
			ty := by + 12 + float64(i+1)*(fontSize+1) - 4
			fmt.Fprintf(&sb,
				`<text x="%.2f" y="%.2f" font-size="%.2f" fill="%s" text-anchor="middle">%s</text>`,
				bx+boxW/2, ty, fontSize, svgdoc.EscAttr(color), svgdoc.EscapeXML(line),
			)
		}

		if r := bx + boxW; r > maxRightX {
			maxRightX = r
		}
		if b := by + boxH; b > maxBottomY {
			maxBottomY = b
		}
		if bx < minAnnX {
			minAnnX = bx
		}
		if by < minAnnY {
			minAnnY = by
		}
	}
	sb.WriteString(`</g>`)
	if math.IsInf(minAnnX, 1) {
		minAnnX = 0
	}
	if math.IsInf(minAnnY, 1) {
		minAnnY = 0
	}

	// Annotations on top/left side spill PAST the viewBox origin, so
	// growing only width/height won't help. Re-expand the viewBox in all
	// four directions (and shift the canvas-bg rect to match) before
	// splicing the layer in just before </svg>.
	svg = svgdoc.GrowViewBoxAround(svg, svgdoc.MinSvgRect{
		MinX: minAnnX - 8, MinY: minAnnY - 8,
		MaxX: maxRightX + 8, MaxY: maxBottomY + 8,
	})
	closeIdx := strings.LastIndex(svg, "</svg>")
	if closeIdx < 0 {
		return svg
	}
	return svg[:closeIdx] + sb.String() + svg[closeIdx:]
}
