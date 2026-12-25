package main

import (
	"context"
	"encoding/base64"
	"encoding/xml"
	"os"
	"reflect"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func loadEditorialCase(t *testing.T, name string) *iso.Document {
	t.Helper()
	b, err := os.ReadFile("../../docs/assets/cases/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	d, err := iso.LoadInput(context.Background(), "json", b, iso.LayoutDagre)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestAWSProjectionComparisonKeepsSourceControls(t *testing.T) {
	a, b := loadEditorialCase(t, "aws-failure-domains"), loadEditorialCase(t, "aws-failure-domains-top")
	if a.Canvas.Projection != "iso" || b.Canvas.Projection != "top" {
		t.Fatal("missing projection comparison")
	}
	b.Canvas.Projection = "iso"
	if !reflect.DeepEqual(a, b) {
		t.Fatal("comparison changed more than projection")
	}
	// These icons remain AWS's original vectors, not recolored approximations.
	for _, tc := range []struct{ file, part string }{{"alb.svg", "alb"}, {"ecs.svg", "api_a"}} {
		raw, err := os.ReadFile("../aws-example/icons/" + tc.file)
		if err != nil {
			t.Fatal(err)
		}
		want := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(raw)
		var found bool
		for _, p := range a.Scene().Parts {
			if p.ID == tc.part {
				found = p.Icon == want
			}
			for _, child := range p.Parts {
				if child.ID == tc.part {
					found = child.Icon == want
				}
			}
		}
		if !found {
			t.Fatalf("%s lost original AWS icon", tc.part)
		}
	}
}

func TestMigrationStagesKeepExistingComponentIdentity(t *testing.T) {
	current, canary, target := loadEditorialCase(t, "migration-current"), loadEditorialCase(t, "migration-transition"), loadEditorialCase(t, "migration-target")
	n := len(current.Scene().Parts)
	if len(canary.Scene().Parts) != n+1 || !reflect.DeepEqual(current.Scene().Parts, canary.Scene().Parts[:n]) {
		t.Fatal("canary moved or restyled existing components")
	}
	if !reflect.DeepEqual(canary.Scene().Parts, target.Scene().Parts) {
		t.Fatal("target changed component identity or placement")
	}
	if len(canary.Scene().Connectors) != len(target.Scene().Connectors) {
		t.Fatal("target silently changed graph")
	}
	changes := 0
	for i, e := range canary.Scene().Connectors {
		other := *target.Scene().Connectors[i]
		if e.Label != other.Label {
			changes++
		}
		other.Label = e.Label
		if !reflect.DeepEqual(e, &other) {
			t.Fatal("target changed more than traffic policy")
		}
	}
	if changes != 2 {
		t.Fatal("both traffic policies must explain the cutover")
	}
}

func TestPlanBackdropDoesNotInheritHostStroke(t *testing.T) {
	for _, name := range []string{"aws-failure-domains-top", "migration-current"} {
		t.Run(name, func(t *testing.T) {
			d := loadEditorialCase(t, name)
			d.Canvas.Projection = "top"
			svg, _ := iso.RenderWithRouteInfo(d.Scene(), d.Theme, d.Canvas, d.Annotations)
			if err := auditSVG(svg); err != nil {
				t.Fatal(err)
			}
			var root svgElement
			if err := xml.Unmarshal([]byte(svg), &root); err != nil {
				t.Fatal(err)
			}
			if len(root.Children) == 0 || root.Children[0].XMLName.Local != "rect" || root.Children[0].attr("stroke") != "none" {
				t.Fatal("plan ground can inherit embedding-page stroke")
			}
			// Explicit paint isolation must survive adding a host presentation attribute.
			hosted := strings.Replace(svg, "<svg ", `<svg stroke="red" stroke-width="8" `, 1)
			if err := auditSVG(hosted); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAzureViewsKeepAppIdentityAndEndpointPlacement(t *testing.T) {
	runtime, deployment := loadEditorialCase(t, "azure-private-runtime"), loadEditorialCase(t, "azure-private-deployment")
	var apps []*iso.CompositePart
	for _, d := range []*iso.Document{runtime, deployment} {
		var app *iso.CompositePart
		endpointInSubnet := false
		for _, p := range d.Scene().Parts {
			if p.ID == "app" {
				app = p
			}
			for _, c := range p.Parts {
				if c.ID == "app_pe" {
					endpointInSubnet = true
				}
			}
		}
		if app == nil || !endpointInSubnet {
			t.Fatal("app must be outside subnet groups; shared private endpoint must be inside")
		}
		apps = append(apps, app)
	}
	if apps[0].Label != apps[1].Label || apps[0].Icon != apps[1].Icon || !reflect.DeepEqual(apps[0].Style, apps[1].Style) {
		t.Fatal("deployment view changed the app's visual identity")
	}
}

func TestEditorialCasesValidateWithoutWarnings(t *testing.T) {
	for _, name := range []string{"aws-failure-domains", "aws-failure-domains-top", "azure-private-runtime", "azure-private-deployment", "migration-current", "migration-transition", "migration-target"} {
		t.Run(name, func(t *testing.T) {
			if issues := iso.Validate(loadEditorialCase(t, name)); len(issues) != 0 {
				t.Fatalf("downloaded example produces validation issues: %+v", issues)
			}
		})
	}
}

// Decorative face paint and curved silhouettes used to leave these diagrams
// with uncertain coverage, even when the arrows looked clear in a thumbnail.
func TestLangChainDownloads(t *testing.T) {
	t.Chdir("../..")
	for slug, want := range map[string]int{"sql-agent": 6, "multi-agent": 5} {
		t.Run(slug, func(t *testing.T) {
			base := "docs/assets/field-notes/langchain-" + slug
			e := Example{Source: base + ".isotopo.json"}
			doc, err := e.document()
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range []float64{576, 1280} {
				result, err := iso.DesignScene(doc, iso.DesignOptions{Purpose: "explanation", Width: w})
				if err != nil {
					t.Fatal(err)
				}
				if got := len(result.Scene.Routes); got != want {
					t.Fatalf("got %d routes, want %d", got, want)
				}
				if q := result.Report.IsoRouteCrowding; q == nil || q.Status != "complete" || len(q.Conflicts) > 0 {
					t.Fatalf("width %.0f: %+v", w, q)
				}
				if len(result.Report.Defects) > 0 {
					t.Fatalf("width %.0f: %+v", w, result.Report.Defects)
				}
				if result.Scene.SVG != string(read(base+".svg")) {
					t.Fatalf("width %.0f: downloaded project diverges from the published diagram", w)
				}
			}
		})
	}
}
