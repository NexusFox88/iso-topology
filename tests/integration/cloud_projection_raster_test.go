//go:build !js

package integration_test

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/render"
)

// An asymmetric, non-square mark. The horizontal and vertical arms have
// lengths 80 and 32. Measure their actual rasterized axes independently of
// the SVG metadata, including the sign of both directions.
func TestCloudIconRasterAxes(t *testing.T) {
	bin, err := exec.LookPath("resvg")
	if err != nil {
		t.Skip("requires resvg")
	}
	dir := t.TempDir()
	art := image.NewRGBA(image.Rect(0, 0, 100, 52))
	for i, p := range []image.Point{{10, 10}, {90, 10}, {10, 42}} {
		c := color.RGBA{A: 255}
		switch i {
		case 0:
			c.R = 255
		case 1:
			c.G = 255
		case 2:
			c.B = 255
		}
		draw.Draw(art, image.Rect(p.X-5, p.Y-5, p.X+5, p.Y+5), image.NewUniform(c), image.Point{}, draw.Src)
	}
	var raw bytes.Buffer
	if err := png.Encode(&raw, art); err != nil {
		t.Fatal(err)
	}
	for _, probe := range []struct {
		kind string
		data []byte
	}{
		{"png", raw.Bytes()},
		{"svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 52"><rect x="5" y="5" width="10" height="10" fill="red"/><rect x="85" y="5" width="10" height="10" fill="lime"/><rect x="5" y="37" width="10" height="10" fill="blue"/></svg>`)},
	} {
		src := fmt.Sprintf(`canvas: {iconMode: face, background: '#FFFFFF'}
nodes:
  scene:
    shape: composite
    parts:
      - id: mark
        shape: rectangle
        geom: {w: 180, d: 120, h: 16}
        icon: data:image/%s;base64,%s
        style:
          palette: {top: '#FFFFFF', left: '#AAAAAA', right: '#CCCCCC'}
`, probe.kind, base64.StdEncoding.EncodeToString(probe.data))
		doc, err := input.ParseYAML([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		for _, view := range []string{"iso", "top", "upright", "floating"} {
			t.Run(probe.kind+"/"+view, func(t *testing.T) {
				doc.Canvas.IconMode = "face"
				doc.Canvas.Projection = "iso"
				switch view {
				case "top":
					doc.Canvas.Projection = view
				case "upright", "floating":
					doc.Canvas.IconMode = view
				}
				svg := render.RenderScene(doc).SVG
				source := filepath.Join(dir, "probe.svg")
				target := filepath.Join(dir, "probe.png")
				if err := os.WriteFile(source, []byte(svg), 0600); err != nil {
					t.Fatal(err)
				}
				if out, err := exec.Command(bin, "--width", "1440", source, target).CombinedOutput(); err != nil {
					t.Fatalf("%v: %s", err, out)
				}
				f, err := os.Open(target)
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				img, err := png.Decode(f)
				if err != nil {
					t.Fatal(err)
				}
				var x, y, n [3]float64
				for row := 0; row < img.Bounds().Dy(); row++ {
					for col := 0; col < img.Bounds().Dx(); col++ {
						r, g, b, a := img.At(col, row).RGBA()
						if a < 60000 {
							continue
						}
						idx := -1
						switch {
						case r > 60000 && g < 5000 && b < 5000:
							idx = 0
						case g > 60000 && r < 5000 && b < 5000:
							idx = 1
						case b > 60000 && g < 5000 && r < 5000:
							idx = 2
						}
						if idx >= 0 {
							x[idx] += float64(col)
							y[idx] += float64(row)
							n[idx]++
						}
					}
				}
				for i := range n {
					if n[i] < 25 {
						t.Fatalf("missing or clipped marker %d: %v", i, n)
					}
					x[i] /= n[i]
					y[i] /= n[i]
				}
				ax, ay, bx, by := x[1]-x[0], y[1]-y[0], x[2]-x[0], y[2]-y[0]
				angleA, angleB := 0., math.Pi/2
				if view == "iso" {
					angleA, angleB = math.Pi/6, 5*math.Pi/6
				}
				if math.Abs(math.Atan2(ay, ax)-angleA) > .01 || math.Abs(math.Atan2(by, bx)-angleB) > .01 || math.Abs(math.Hypot(ax, ay)/math.Hypot(bx, by)/2.5-1) > .01 {
					t.Fatalf("unexpected projected arms: (%g,%g) (%g,%g)", ax, ay, bx, by)
				}
			})
		}
	}
}

// Measure the painted circle, not its SVG viewport. A top-face circle has
// projected horizontal/vertical diameter ratio sqrt(3). A top view must
// restore a circle. Check contrast on the detached caption in the same PNG.
func TestCloudCircleAndCaptionPixels(t *testing.T) {
	bin, err := exec.LookPath("resvg")
	if err != nil {
		t.Skip("requires resvg")
	}
	dir := t.TempDir()
	mark := base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><circle cx="50" cy="50" r="43" fill="#ff00ff"/></svg>`))
	for _, bg := range []string{"#ffffff", "#000000", "transparent"} {
		doc, err := input.ParseYAML([]byte(fmt.Sprintf(`canvas: {iconMode: face, background: '%s'}
nodes:
  scene:
    shape: composite
    parts:
      - id: service
        shape: circle
        label: Web
        icon: data:image/svg+xml;base64,%s
        style:
          text: {orient: screen, family: Source Sans Pro, size: 20}
`, bg, mark)))
		if err != nil {
			t.Fatal(err)
		}
		for _, view := range []string{"iso", "top"} {
			doc.Canvas.Projection = view
			drawn := render.RenderScene(doc)
			path := filepath.Join(dir, "mark.svg")
			if err := os.WriteFile(path, []byte(drawn.SVG), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command(bin, "--width", "1440", path, "-c").Output()
			if err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(bytes.NewReader(out))
			if err != nil {
				t.Fatal(err)
			}
			r, g, b, a := img.At(5, 5).RGBA()
			if bg == "transparent" && a != 0 || bg != "transparent" && a < 65000 || bg == "#ffffff" && r+g+b < 190000 || bg == "#000000" && r+g+b > 0 {
				t.Fatalf("%s/%s: viewport margin has unexpected paint %v", bg, view, img.At(5, 5))
			}
			var disk image.Rectangle
			var ink int
			for y := 0; y < img.Bounds().Dy(); y++ {
				for x := 0; x < img.Bounds().Dx(); x++ {
					r, g, b, a := img.At(x, y).RGBA()
					if a < 62000 {
						continue
					}
					if r > 60000 && b > 60000 && g < 5000 {
						disk = disk.Union(image.Rect(x, y, x+1, y+1))
					}
					// Only the separate label has neutral ink outside the
					// coloured sphere and its equatorial service mark.
					if view == "top" && y > img.Bounds().Dy()*2/3 && r>>8 == 15 && g>>8 == 23 && b>>8 == 42 {
						ink++
					}
					if view == "iso" && y > img.Bounds().Dy()*2/3 && (bg == "#000000" && r > 62000 && g > 62000 && b > 62000 ||
						bg != "#000000" && r < 3000 && g < 3000 && b < 3000) {
						ink++
					}
				}
			}
			want := 1.
			if view == "iso" {
				want = math.Sqrt(3)
			}
			if disk.Empty() || math.Abs(float64(disk.Dx())/float64(disk.Dy())/want-1) > .01 || ink < 50 {
				t.Errorf("%s/%s: mark %v, caption pixels %d", bg, view, disk, ink)
			}
			t.Logf("%s/%s: mark %dx%d, lower ink %d", bg, view, disk.Dx(), disk.Dy(), ink)
		}
	}
}
