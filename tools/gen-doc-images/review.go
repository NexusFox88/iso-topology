package main

import (
	"encoding/json"
	"fmt"
	iso "github.com/NexusFox88/iso-topology"
	"image"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Every topology asset is owned by the generator or explicitly classified.
// Historical evidence is excluded: regenerating it would falsify past runs.
func auditInventory(inv Inventory) error {
	owned := map[string]bool{}
	for _, e := range inv.Examples {
		outputs := append([]string{e.SVG}, e.PNG...)
		if e.Thumbnail != "" {
			outputs = append(outputs, e.Thumbnail)
		}
		for _, p := range outputs {
			if owned[p] {
				return fmt.Errorf("duplicate image ownership: %s", p)
			}
			owned[p] = true
		}
	}
	for p, reason := range inv.Excluded {
		if reason == "" {
			return fmt.Errorf("missing exclusion reason: %s", p)
		}
		owned["docs/assets/"+p] = true
	}
	return filepath.WalkDir("docs/assets", func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p == "docs/assets/icons" || p == "docs/assets/evidence" {
				return filepath.SkipDir
			}
			return nil
		}
		switch strings.ToLower(filepath.Ext(p)) {
		case ".svg", ".png", ".jpg", ".webp":
			if !owned[filepath.ToSlash(p)] {
				return fmt.Errorf("unmanaged documentation image: %s; add its source or an explicit classification", p)
			}
		}
		return nil
	})
}

var viewbox = regexp.MustCompile(`viewBox="([-0-9.]+) ([-0-9.]+) ([-0-9.]+) ([-0-9.]+)"`)

func decodePNG(path string) (image.Image, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	im, _, e := image.Decode(f)
	return im, e
}
func changed(a, b image.Image, x, y, r int) bool {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			p := image.Pt(x+dx, y+dy)
			if !p.In(a.Bounds()) {
				continue
			}
			ar, ag, ab, aa := a.At(p.X, p.Y).RGBA()
			br, bg, bb, ba := b.At(p.X, p.Y).RGBA()
			for _, v := range []int{int(ar) - int(br), int(ag) - int(bg), int(ab) - int(bb), int(aa) - int(ba)} {
				if v > 8*257 || v < -8*257 {
					return true
				}
			}
		}
	}
	return false
}

// Difference against the SAME image with exactly one stroke removed detects
// opaque fills, translucent effects and labels after SVG composition. Unlike
// looking for a stroke color, it cannot pass by seeing a different connector.
func pixelCoverage(full, without image.Image, d *iso.ConnectorDrawing, origin [2]float64, scale float64) (float64, int) {
	var points [][2]float64
	if d.Kind == "quadratic" && len(d.Points) == 3 {
		a, b, c := d.Points[0], d.Points[1], d.Points[2]
		for i := 0; i <= 128; i++ {
			t := float64(i) / 128
			u := 1 - t
			points = append(points, [2]float64{u*u*a[0] + 2*u*t*b[0] + t*t*c[0], u*u*a[1] + 2*u*t*b[1] + t*t*c[1]})
		}
	} else {
		points = d.Points
	}
	total, seen, gap, maxGap := 0, 0, 0, 0
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		n := max(1, int(math.Ceil(math.Hypot(b[0]-a[0], b[1]-a[1])*scale)))
		for j := 0; j < n; j++ {
			t := float64(j) / float64(n)
			x, y := a[0]+t*(b[0]-a[0]), a[1]+t*(b[1]-a[1])
			if l := d.Label; l != nil {
				r := l.Rect
				if x >= r[0]-2 && x <= r[0]+r[2]+2 && y >= r[1]-2 && y <= r[1]+r[3]+2 {
					gap = 0
					continue
				}
			}
			total++
			if changed(full, without, int(math.Round((x-origin[0])*scale)), int(math.Round((y-origin[1])*scale)), 2) {
				seen++
				gap = 0
			} else {
				gap++
				maxGap = max(maxGap, gap)
			}
		}
	}
	if total == 0 {
		return 0, maxGap
	}
	return float64(seen) / float64(total), maxGap
}
func reviewFolder(e Example, dir string) string {
	// Keep the asset's directory: separate tutorials often use before.svg and
	// after.svg. A basename-only directory silently overwrites earlier reviews.
	name := strings.TrimPrefix(filepath.ToSlash(e.SVG), "docs/assets/")
	return filepath.Join(dir, filepath.FromSlash(strings.TrimSuffix(name, ".svg")))
}

func reviewExample(e Example, svg string, routes []iso.ConnectorRoute, dir string, args []string) error {
	name := e.SVG
	m := viewbox.FindStringSubmatch(svg)
	if m == nil {
		return fmt.Errorf("missing viewBox")
	}
	var x, y, w, h float64
	fmt.Sscan(strings.Join(m[1:], " "), &x, &y, &w, &h)
	if w <= 0 || h <= 0 {
		return fmt.Errorf("invalid viewBox")
	}
	folder := reviewFolder(e, dir)
	if err := os.MkdirAll(folder, 0755); err != nil {
		return err
	}
	type metric struct {
		Width, Connector int
		VisibleFraction  float64
		LongestGap       int
		ArrowPixels      int
	}
	var metrics []metric
	for _, width := range []int{320, 576, 1600} {
		path := filepath.Join(folder, fmt.Sprintf("%d.png", width))
		if err := raster(svg, path, width, args); err != nil {
			return err
		}
		full, err := decodePNG(path)
		if err != nil {
			return err
		}
		var committedPaths []string
		if width == 320 && e.Thumbnail != "" {
			committedPaths = []string{e.Thumbnail}
		} else if width == 1600 {
			committedPaths = e.PNG
		}
		for _, png := range committedPaths {
			committed, err := decodePNG(png)
			if err != nil {
				return err
			}
			if committed.Bounds() != full.Bounds() {
				return fmt.Errorf("stale PNG dimensions: %s", png)
			}
			bad := 0
			for y := 0; y < full.Bounds().Dy(); y++ {
				for x := 0; x < full.Bounds().Dx(); x++ {
					if changed(full, committed, x, y, 0) {
						bad++
					}
				}
			}
			if float64(bad)/float64(full.Bounds().Dx()*full.Bounds().Dy()) > .0001 {
				return fmt.Errorf("stale PNG pixels: %s (%d changed)", png, bad)
			}
		}
		for _, r := range routes {
			re := regexp.MustCompile(fmt.Sprintf(`<path\b[^>]*data-connector="%d"[^>]*/>`, r.Index))
			plan := strings.Contains(svg, `data-projection="top"`)
			if plan {
				var err error
				re, err = planStrokePattern(svg, r.Index)
				if err != nil {
					return err
				}
			}
			if len(re.FindAllStringIndex(svg, -1)) != 1 {
				return fmt.Errorf("%s connector %d: missing or duplicate SVG stroke", name, r.Index)
			}
			without := re.ReplaceAllString(svg, "")
			// The arrow covers the terminal stroke by design. Remove the
			// matching submitted polygon as well, so that overlap is measured
			// as visible connector ink instead of a false terminal gap.
			arrowPixels := 0
			if plan {
				noArrowSVG, window, err := planArrowProbe(svg, re.FindString(svg), r.Drawing.Points)
				if err != nil {
					return err
				}
				arrowPath := filepath.Join(folder, "without-arrow.png")
				if err := raster(noArrowSVG, arrowPath, width, args); err != nil {
					return err
				}
				noArrow, err := decodePNG(arrowPath)
				if err != nil {
					return err
				}
				arrowPixels = arrowInk(full, noArrow, window, [2]float64{x, y}, float64(width)/w)
				if arrowPixels == 0 {
					return fmt.Errorf("%s at %dpx, connector %d: plan arrow has no visible ink", name, width, r.Index)
				}
			}
			if a := r.Drawing.Arrow; len(a) == 3 {
				points := fmt.Sprintf("%.2f,%.2f %.2f,%.2f %.2f,%.2f", a[0][0], a[0][1], a[1][0], a[1][1], a[2][0], a[2][1])
				arrow := regexp.MustCompile(`<polygon points="` + regexp.QuoteMeta(points) + `"[^>]*/>`)
				if len(arrow.FindAllStringIndex(svg, -1)) != 1 {
					return fmt.Errorf("%s connector %d: arrow missing or ambiguous", name, r.Index)
				}
				without = arrow.ReplaceAllString(without, "")
				// Independently remove ONLY the arrow. A visible terminal
				// segment must not let an occluded arrow pass the route check.
				arrowPath := filepath.Join(folder, "without-arrow.png")
				if err := raster(arrow.ReplaceAllString(svg, ""), arrowPath, width, args); err != nil {
					return err
				}
				noArrow, err := decodePNG(arrowPath)
				if err != nil {
					return err
				}
				arrowPixels = arrowInk(full, noArrow, a, [2]float64{x, y}, float64(width)/w)
				if arrowPixels == 0 {
					return fmt.Errorf("%s at %dpx, connector %d: arrow has no visible ink", name, width, r.Index)
				}
			}

			scratch := filepath.Join(folder, "without.png")
			if err := raster(without, scratch, width, args); err != nil {
				return err
			}
			base, err := decodePNG(scratch)
			if err != nil {
				return err
			}
			fraction, gap := pixelCoverage(full, base, r.Drawing, [2]float64{x, y}, float64(width)/w)
			metrics = append(metrics, metric{width, r.Index, fraction, gap, arrowPixels})
			if fraction < .85 || gap > 8 {
				return fmt.Errorf("%s at %dpx, connector %d: visible fraction %.2f, gap %dpx", name, width, r.Index, fraction, gap)
			}
		}
	}
	_ = os.Remove(filepath.Join(folder, "without.png"))
	_ = os.Remove(filepath.Join(folder, "without-arrow.png"))
	b, _ := json.MarshalIndent(metrics, "", "  ")
	write(filepath.Join(folder, "visibility.json"), append(b, '\n'))
	return nil
}

// Count actual arrow contribution in its projected bounding box. The baseline
// keeps the route itself, so adjacent line ink cannot hide a missing arrow.
func arrowInk(full, without image.Image, arrow [][2]float64, origin [2]float64, scale float64) int {
	if len(arrow) != 3 {
		return 0
	}
	left, top, right, bottom := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range arrow {
		x, y := (p[0]-origin[0])*scale, (p[1]-origin[1])*scale
		left, top, right, bottom = math.Min(left, x), math.Min(top, y), math.Max(right, x), math.Max(bottom, y)
	}
	r := image.Rect(int(math.Floor(left))-1, int(math.Floor(top))-1, int(math.Ceil(right))+2, int(math.Ceil(bottom))+2).Intersect(full.Bounds())
	ink := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if changed(full, without, x, y, 0) {
				ink++
			}
		}
	}
	return ink
}
