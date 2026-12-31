package integration_test

import (
	"context"
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Count actual direction changes, not redundant collinear SVG control points.
func isoVisibleBends(p [][2]float64) int {
	n := 0
	for i := 1; i+1 < len(p); i++ {
		a, b, c := p[i-1], p[i], p[i+1]
		ux, uy, vx, vy := b[0]-a[0], b[1]-a[1], c[0]-b[0], c[1]-b[1]
		den := math.Hypot(ux, uy) * math.Hypot(vx, vy)
		if den > 1e-6 && (math.Abs(ux*vy-uy*vx)/den > .01 || ux*vx+uy*vy < 0) {
			n++
		}
	}
	return n
}

func TestIsoDocumentationRoutingBenchmarks(t *testing.T) {
	var cases []struct {
		Source   string
		Before   []int
		MaxBends []int `json:"max_bends"`
	}
	data, err := os.ReadFile("tests/integration/testdata/iso-doc-routing-benchmarks.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Examples []struct {
			Source      string
			Design      bool
			SavedLayout bool `json:"savedLayout"`
			Width       int
			Purpose     string
		}
	}
	data, err = os.ReadFile("tools/gen-doc-images/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	if len(cases) != len(manifest.Examples) || len(cases) < 20 {
		t.Fatal("maintained image coverage drift")
	}
	improved := 0
	for i, tc := range cases {
		if tc.Source != manifest.Examples[i].Source {
			t.Fatal("manifest source mismatch")
		}
		t.Run(tc.Source, func(t *testing.T) {
			doc, err := documentationInput(tc.Source)
			if err != nil {
				t.Fatal(err)
			}
			// Like the plan benchmark, exercise this projection for every
			// maintained source, including assets published as top-down views.
			if doc.Canvas == nil {
				doc.Canvas = &iso.Canvas{}
			}
			doc.Canvas.Projection = "iso"
			saved, _ := json.Marshal(doc)
			svg, routes := iso.RenderWithRouteInfo(doc.Scene(), doc.Theme, doc.Canvas, doc.Annotations)
			again, repeat := iso.RenderWithRouteInfo(doc.Scene(), doc.Theme, doc.Canvas, doc.Annotations)
			example := manifest.Examples[i]
			if example.Design || example.SavedLayout {
				opts := iso.DesignOptions{Width: float64(example.Width), Purpose: example.Purpose}
				if example.SavedLayout {
					data, err := os.ReadFile(tc.Source)
					if err != nil {
						t.Fatal(err)
					}
					project, err := iso.ParseDesignProject(data)
					if err != nil {
						t.Fatal(err)
					}
					opts.Previous = &project.State
				}
				first, err := iso.DesignScene(doc, opts)
				if err != nil {
					t.Fatal(err)
				}
				second, err := iso.DesignScene(doc, opts)
				if err != nil {
					t.Fatal(err)
				}
				svg, routes, again, repeat = first.Scene.SVG, first.Scene.Routes, second.Scene.SVG, second.Scene.Routes
			}
			if svg != again || !reflect.DeepEqual(routes, repeat) {
				t.Fatal("nondeterministic rendering")
			}
			after, _ := json.Marshal(doc)
			if string(saved) != string(after) {
				t.Fatal("render mutated source")
			}
			if len(routes) != len(tc.MaxBends) || len(routes) != len(doc.Scene().Connectors) {
				t.Fatal("lost edge")
			}
			old, total := 0, 0
			for j, r := range routes {
				d := r.Drawing
				if d == nil || len(d.Points) < 2 || d.Attachments == nil {
					t.Fatalf("edge %d lost submitted geometry", j)
				}
				if d.SourceRef != doc.Scene().Connectors[j].From || d.TargetRef != doc.Scene().Connectors[j].To {
					t.Fatal("changed semantic endpoints")
				}
				if d.Attachments.Source.InstanceID != d.Attachments.Source.LogicalInstanceID || d.Attachments.Target.InstanceID != d.Attachments.Target.LogicalInstanceID {
					t.Fatal("substituted endpoint")
				}
				bends := isoVisibleBends(d.Points)
				if bends > tc.MaxBends[j] {
					t.Fatalf("edge %d bends=%d, max=%d", j, bends, tc.MaxBends[j])
				}
				total += bends
				old += tc.Before[j]
				hidden := 0.0
				for _, s := range d.Coverage.Spans {
					if len(s.OpaqueParts) > 0 {
						a, b := d.Points[s.Segment], d.Points[s.Segment+1]
						hidden += math.Hypot(a[0]-b[0], a[1]-b[1]) * (s.T1 - s.T0)
					}
				}
				if hidden > 1 {
					t.Fatalf("edge %d hidden for %.2fpx", j, hidden)
				}
				if doc.Scene().Connectors[j].Arrow == "triangle" && len(d.Arrow) != 3 {
					t.Fatal("lost arrow")
				}
			}
			if total < old {
				improved++
			}
			t.Logf("actual turns %d -> %d", old, total)
			if strings.Contains(tc.Source, "microservice/") {
				if total > 1 {
					t.Fatal("simple microservices regression")
				}
				label := routes[1].Drawing.Label
				if label == nil {
					t.Fatal("enqueue label missing")
				}
				d := routes[1].Drawing
				a, b := d.Points[0], d.Points[len(d.Points)-1]
				dx, dy := b[0]-a[0], b[1]-a[1]
				distance := math.Abs((label.Anchor[0]-a[0])*dy-(label.Anchor[1]-a[1])*dx) / math.Hypot(dx, dy)
				if distance > 40 {
					t.Fatalf("enqueue detached from route: %.1fpx", distance)
				}
			}
		})
	}
	if improved < 11 {
		t.Fatalf("only %d examples improved", improved)
	}
}

func documentationInput(path string) (*iso.Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	format := strings.TrimPrefix(filepath.Ext(path), ".")
	if strings.HasSuffix(path, ".isotopo.json") {
		project, err := iso.ParseDesignProject(data)
		if err != nil {
			return nil, err
		}
		format, data = project.Format, []byte(project.Source)
	}
	return iso.LoadInput(context.Background(), format, data, iso.LayoutDagre)
}
