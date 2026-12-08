package main

import (
	"encoding/base64"
	"image/color"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPortableSVGKeepsIconPixelsAndIsolatesRepeatedDefinitions(t *testing.T) {
	if _, err := exec.LookPath("resvg"); err != nil {
		t.Skip("resvg required")
	}
	icon := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20"><defs><linearGradient id="paint"><stop stop-color="#FDC83F"/><stop offset="1" stop-color="#EA563F"/></linearGradient></defs><rect width="20" height="20" fill="url(#paint)"/><circle cx="10" cy="10" r="5"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(icon))
	original := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 100 80" width="100" height="80"><g fill="red" stroke="green"><image x="8" y="7" width="30" height="40" transform="translate(3 4)" xlink:href="` + uri + `"/><image x="54" y="20" width="30" height="30" opacity="0.7" href="` + uri + `"/></g></svg>`
	portable, err := portableSVG(original)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(portable, "<image") || strings.Contains(portable, "data:image") {
		t.Fatal("icon still needs an image request")
	}
	if err = auditSVG(portable); err != nil {
		t.Fatal(err)
	}
	again, err := portableSVG(portable)
	if err != nil || again != portable {
		t.Fatal("delivery transformation is not idempotent", err)
	}
	dir := t.TempDir()
	a, b := filepath.Join(dir, "before.png"), filepath.Join(dir, "after.png")
	for path, svg := range map[string]string{a: original, b: portable} {
		if err = raster(svg, path, 400, nil); err != nil {
			t.Fatal(err)
		}
	}

	before, _ := decodePNG(a)
	after, _ := decodePNG(b)
	changed, maxDelta := 0, 0
	for y := before.Bounds().Min.Y; y < before.Bounds().Max.Y; y++ {
		for x := before.Bounds().Min.X; x < before.Bounds().Max.X; x++ {
			p := color.RGBAModel.Convert(before.At(x, y)).(color.RGBA)
			q := color.RGBAModel.Convert(after.At(x, y)).(color.RGBA)
			if p != q {
				changed++
			}
			for _, d := range []int{int(p.R) - int(q.R), int(p.G) - int(q.G), int(p.B) - int(q.B), int(p.A) - int(q.A)} {
				if d < 0 {
					d = -d
				}
				if d > maxDelta {
					maxDelta = d
				}
			}
		}
	}
	t.Logf("changed pixels %d max channel delta %d", changed, maxDelta)
	if maxDelta > 2 {
		t.Fatal("inlining changed icon pixels")
	}

}

func TestPortableSVGRejectsUnportableImages(t *testing.T) {
	for _, href := range []string{"https://example.com/icon.svg", "data:image/png;base64,AA==", "data:image/svg+xml;base64,invalid"} {
		if _, err := portableSVG(`<svg><image href="` + href + `"/></svg>`); err == nil {
			t.Fatal("silently retained blocked icon", href)
		}
	}
}
