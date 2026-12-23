package main

import (
	"bytes"
	iso "github.com/NexusFox88/iso-topology"
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestReviewRetainsSameNamedImagesFromDifferentArticles(t *testing.T) {
	if _, err := exec.LookPath("resvg"); err != nil {
		t.Skip("resvg required")
	}
	dir := t.TempDir()
	args := fontArgs(t.TempDir())
	for _, tc := range []struct{ path, color string }{
		{"articles/queue-edit/before", "red"}, {"aws-agent/before", "blue"},
	} {
		e := Example{SVG: "docs/assets/" + tc.path + ".svg"}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10"><rect width="10" height="10" fill="` + tc.color + `"/></svg>`
		if err := reviewExample(e, svg, nil, dir, args); err != nil {
			t.Fatal(err)
		}
	}
	for _, size := range []string{"320.png", "576.png", "1600.png"} {
		first, err := os.ReadFile(filepath.Join(dir, "articles/queue-edit/before", size))
		if err != nil {
			t.Fatal(err)
		}
		second, err := os.ReadFile(filepath.Join(dir, "aws-agent/before", size))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(first, second) {
			t.Fatal("one review overwrote the other")
		}
	}
}

func healthyRoute() iso.ConnectorRoute {
	return iso.ConnectorRoute{Index: 0, Drawing: &iso.ConnectorDrawing{
		Kind: "polyline", Points: [][2]float64{{10, 10}, {110, 10}}, SourceRef: "a", TargetRef: "b",
		Arrow:       [][2]float64{{110, 10}, {103, 6}, {103, 14}},
		Attachments: &iso.ConnectorAttachments{Source: iso.ConnectorEndpointAttachment{InstanceID: "a", LogicalInstanceID: "a"}, Target: iso.ConnectorEndpointAttachment{InstanceID: "b", LogicalInstanceID: "b"}},
	}}
}
func TestRejectBrokenGalleryRoutes(t *testing.T) {
	if err := auditRoutes([]iso.ConnectorRoute{healthyRoute()}); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(*iso.ConnectorDrawing){
		"missing stroke":  func(d *iso.ConnectorDrawing) { d.Points = nil },
		"promoted source": func(d *iso.ConnectorDrawing) { d.Attachments.Source.InstanceID = "platform" },
		"hidden stroke": func(d *iso.ConnectorDrawing) {
			d.Coverage.Spans = []iso.ConnectorCoverSpan{{Segment: 0, T0: .1, T1: .8, OpaqueParts: []string{"cover"}}}
		},
		"floating arrow": func(d *iso.ConnectorDrawing) { d.Arrow[0] = [2]float64{120, 10} },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			r := healthyRoute()
			mutate(r.Drawing)
			if auditRoutes([]iso.ConnectorRoute{r}) == nil {
				t.Fatal("accepted broken diagram")
			}
		})
	}
}
func TestPixelsDetectOcclusionIndependentlyOfMetadata(t *testing.T) {
	base := image.NewRGBA(image.Rect(0, 0, 130, 30))
	line := func(gap bool) *image.RGBA {
		im := image.NewRGBA(base.Bounds())
		for x := 10; x <= 110; x++ {
			if gap && x > 40 && x < 80 {
				continue
			}
			im.Set(x, 10, color.RGBA{0, 255, 0, 255})
		}
		return im
	}
	d := healthyRoute().Drawing
	f, g := pixelCoverage(line(false), base, d, [2]float64{}, 1)
	if f < .99 || g != 0 {
		t.Fatalf("healthy line: %v %v", f, g)
	}
	f, g = pixelCoverage(line(true), base, d, [2]float64{}, 1)
	if f >= .85 || g <= 8 {
		t.Fatalf("did not detect covered middle: %v %v", f, g)
	}
	f, _ = pixelCoverage(base, base, d, [2]float64{}, 1)
	if f != 0 {
		t.Fatal("invisible line passed")
	}
}
func TestInventoryRejectsUnmanagedAssets(t *testing.T) {
	old, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(old) })
	root := t.TempDir()
	_ = os.Chdir(root)
	if err := os.MkdirAll("docs/assets", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("docs/assets", "forgotten.png"), []byte("not important"), 0644); err != nil {
		t.Fatal(err)
	}
	if auditInventory(Inventory{}) == nil {
		t.Fatal("unmanaged diagram escaped the inventory")
	}
	if err := auditInventory(Inventory{Excluded: map[string]string{"forgotten.png": "UI screenshot"}}); err != nil {
		t.Fatal(err)
	}
}

func TestArrowVisibilityCannotBorrowNeighboringRouteInk(t *testing.T) {
	base := image.NewRGBA(image.Rect(0, 0, 130, 30))
	for x := 10; x <= 110; x++ {
		base.Set(x, 10, color.RGBA{0, 255, 0, 255})
	}
	d := healthyRoute().Drawing
	if arrowInk(base, base, d.Arrow, [2]float64{}, 1) != 0 {
		t.Fatal("the visible route hid an invisible arrow")
	}
	full := image.NewRGBA(base.Bounds())
	copy(full.Pix, base.Pix)
	full.Set(104, 8, color.RGBA{0, 255, 0, 255})
	full.Set(104, 12, color.RGBA{0, 255, 0, 255})
	if arrowInk(full, base, d.Arrow, [2]float64{}, 1) != 2 {
		t.Fatal("visible arrow wings were not measured independently")
	}
}

func TestReviewChecksThumbnailAtItsPublishedSize(t *testing.T) {
	if _, err := exec.LookPath("resvg"); err != nil {
		t.Skip("resvg required")
	}
	dir := t.TempDir()
	e := Example{SVG: "docs/assets/plates/demo.svg", Thumbnail: filepath.Join(dir, "demo.thumb.png")}
	args := fontArgs(dir)
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="0 0 20 10"><rect width="20" height="10" fill="red"/></svg>`
	if err := raster(svg, e.Thumbnail, 320, args); err != nil {
		t.Fatal(err)
	}
	if err := reviewExample(e, svg, nil, dir, args); err != nil {
		t.Fatal(err)
	}
	if err := raster(svg, e.Thumbnail, 576, args); err != nil {
		t.Fatal(err)
	}
	if err := reviewExample(e, svg, nil, dir, args); err == nil {
		t.Fatal("full-size artwork used for thumbnail")
	}
}
