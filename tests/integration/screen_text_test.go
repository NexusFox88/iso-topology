package integration_test

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/render"
	routingpkg "github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
	"github.com/MarkovWangRR/iso-topology/internal/typography"
	"github.com/MarkovWangRR/iso-topology/textmetrics"
)

type screenTestElement struct {
	X    float64 `xml:"x,attr"`
	Y    float64 `xml:"y,attr"`
	W    float64 `xml:"width,attr"`
	H    float64 `xml:"height,attr"`
	Size float64 `xml:"font-size,attr"`
	Dy   string  `xml:"dy,attr"`
	Text string  `xml:",chardata"`
}

type screenTestLabel struct {
	ID    string              `xml:"data-part-id,attr"`
	Rects []screenTestElement `xml:"rect"`
	Texts []screenTestElement `xml:"text"`
}

func screenTestLabels(t *testing.T, svg string) []screenTestLabel {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(svg))
	var labels []screenTestLabel
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		start, ok := tok.(xml.StartElement)
		if !ok || start.Name.Local != "g" {
			continue
		}
		for _, a := range start.Attr {
			if a.Name.Local == "data-screen-label" {
				var label screenTestLabel
				if err := dec.DecodeElement(&label, &start); err != nil {
					t.Fatal(err)
				}
				labels = append(labels, label)
				break
			}
		}
	}
	return labels
}

const screenTestSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300" width="400" height="300"></svg>`

func screenTestInfo(label string, size float64, weight string) scene.PartInfo {
	return scene.PartInfo{Id: "label", W: 100, D: 60, H: 20, ScreenLabel: label, LabelFamily: "Source Sans Pro", LabelWeight: weight, LabelFontSize: size, LabelBg: "white", LabelColor: "black"}
}

func screenTestInk(e screenTestElement, f *textmetrics.BuiltinFont) geometry.ScreenRect {
	m := f.Measure(e.Text)
	dy, _ := strconv.ParseFloat(strings.TrimSuffix(e.Dy, "em"), 64)
	baseline := e.Y + dy*e.Size
	return geometry.ScreenRect{X0: e.X + (m.Left-m.Advance/2)*e.Size, Y0: baseline + m.Top*e.Size, X1: e.X + (m.Right-m.Advance/2)*e.Size, Y1: baseline + m.Bottom*e.Size}
}

func TestBoundFontScreenLabelGeometry(t *testing.T) {
	labels := []string{"WWWWWWWW", "iiiiiiiiiiii", "Ǘgj", "gyp\nÁgj", "Á\n\ngj", "AV office", "  A   B  ", "Ελληνικά", "Привет"}
	for _, weight := range []string{"400", "600", "700"} {
		for _, size := range []float64{9.75, 13.237, 20, 40} {
			for index, label := range labels {
				t.Run(fmt.Sprintf("%s/%.3f/%d", weight, size, index), func(t *testing.T) {
					p := screenTestInfo(label, size, weight)
					svg, placed := render.InjectScreenLabels(screenTestSVG, []scene.PartInfo{p}, nil)
					fonts := textmetrics.FontsInSVG(svg)
					if len(fonts) != 1 || fonts[0].Weight() != weight {
						t.Fatalf("screen-only label lost its bound font: %d resources", len(fonts))
					}
					got := screenTestLabels(t, svg)
					if len(got) != 1 || len(placed) != 1 || len(got[0].Rects) != 2 {
						t.Fatal("chip, hit target or label missing")
					}
					g := got[0]
					rect := g.Rects[0]
					if geometry.Collides(placed[0], routingpkg.PartScreenRects([]scene.PartInfo{p})) {
						t.Fatal("measured chip overlaps its owning body")
					}
					if rect != g.Rects[1] {
						t.Fatal("visible and interactive boxes differ")
					}
					if g.ID != p.Id {
						t.Fatal("source identity lost")
					}
					var text []string
					last := -1
					for i, line := range g.Texts {
						text = append(text, line.Text)
						if math.Abs(line.Size-math.Round(size*100)/100) > 1e-9 {
							t.Fatal("font geometry differs from serialized size")
						}
						m := fonts[0].Measure(line.Text)
						if !m.HasInk {
							continue
						}
						b := screenTestInk(line, fonts[0])
						if b.X0 < rect.X+7.99 || b.X1 > rect.X+rect.W-7.99 || b.Y0 < rect.Y+4.99 || b.Y1 > rect.Y+rect.H-4.99 {
							t.Fatalf("ink escapes chip padding: %q ink=%+v rect=%+v", line.Text, b, rect)
						}
						if last >= 0 {
							prev := screenTestInk(g.Texts[last], fonts[0])
							if b.Y0-prev.Y1 < .12*line.Size-.01 {
								t.Fatal("actual ink line gap too small")
							}
						}
						last = i
					}
					if strings.Join(text, "\n") != label {
						t.Fatalf("authored text changed: %q", strings.Join(text, "\n"))
					}
				})
			}
		}
	}
}

func TestBoundFontScreenTextObstacleClearance(t *testing.T) {
	p := screenTestInfo("WWWWWWWW", 20, "600")
	tx, ty := scene.PartsScreenOrigin([]scene.PartInfo{p})
	cx, base := geometry.ProjectIso(p.W/2, p.D, 0)
	cx += tx
	base += ty + 14
	oldWidth := textmetrics.TextPxWideBytes(p.ScreenLabel, 20, textmetrics.NarrowScreenLabel) + 16
	obstacle := geometry.ScreenRect{X0: cx + oldWidth/2 + 8, Y0: base, X1: cx + oldWidth/2 + 20, Y1: base + 30}
	svg, placed := render.InjectScreenLabels(screenTestSVG, []scene.PartInfo{p}, []geometry.ScreenRect{obstacle})
	label := screenTestLabels(t, svg)[0]
	f := textmetrics.ResolveBuiltin(p.LabelFamily, p.LabelWeight)
	for _, line := range label.Texts {
		if screenTestInk(line, f).Intersects(obstacle.Inflate(geometry.TextClearance)) {
			t.Fatal("measured text collides outside the estimated label box")
		}
	}
	if geometry.Collides(placed[0], []geometry.ScreenRect{obstacle}) {
		t.Fatal("placement ignored its chip")
	}
}

func TestBoundFontScreenResourceAndFallback(t *testing.T) {
	f := textmetrics.ResolveBuiltin("Source Sans Pro", "600")
	infos := []scene.PartInfo{screenTestInfo("AV office", 18, "600"), screenTestInfo("Ǘgj", 18, "600")}
	infos[1].OffWX = 200
	svg, _ := render.InjectScreenLabels(strings.Replace(screenTestSVG, "</svg>", f.CSS()+"</svg>", 1), infos, nil)
	if strings.Count(svg, `data-isotopo-font=`) != 1 {
		t.Fatal("screen labels duplicated existing font resource")
	}
	for _, s := range []string{"中文", "👩🏽‍💻", "A\tB", "עברית"} {
		b := typography.LayoutScreenText(s, "Source Sans Pro", "600", 18)
		if b.Font != nil || b.Width != textmetrics.TextPxWideBytes(s, 18, textmetrics.NarrowScreenLabel)+16 || b.Height != 28 {
			t.Fatalf("fallback incorrectly certified: %q", s)
		}
	}
	if b := typography.LayoutScreenText("WWWWWWWW", "Inter, sans-serif", "600", 18); b.Font != nil {
		t.Fatal("system font treated as bound")
	}
}
