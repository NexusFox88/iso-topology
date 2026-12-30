package main

import (
	"context"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func TestPlanReviewRejectsMissingOrUnsupportedStrokes(t *testing.T) {
	base := `<svg data-projection="top"><path d="M10.00 20.00 L90.00 20.00" stroke-width="2" marker-end="url(#planarrow)"/></svg>`
	connectors := []*iso.Connector{{Arrow: "triangle"}}
	_, routes, err := planExampleRoutes(base, connectors)
	if err != nil || len(routes) != 1 || len(routes[0].Drawing.Points) != 2 {
		t.Fatalf("valid stroke: %v %v", routes, err)
	}
	for name, bad := range map[string]string{
		"missing arrow": strings.Replace(base, ` marker-end="url(#planarrow)"`, "", 1),
		"curve":         strings.Replace(base, "L90.00 20.00", "Q40.00 10.00 90.00 20.00", 1),
		"zero terminal": strings.Replace(base, "L90.00 20.00", "L10.00 20.00", 1),
		"extra stroke":  strings.Replace(base, "</svg>", `<path d="M0 0 L5 5" marker-end="url(#planarrow)"/></svg>`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := planExampleRoutes(bad, connectors); err == nil {
				t.Fatal("accepted broken plan")
			}
		})
	}
}

func TestPlanReviewDetectsCoveredArrowPixels(t *testing.T) {
	if _, err := exec.LookPath("resvg"); err != nil {
		t.Skip("resvg required")
	}
	base := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 140 60" data-projection="top"><rect width="140" height="60" fill="white"/><defs><marker id="planarrow" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="9" markerHeight="9" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" fill="black"/></marker></defs><path d="M10.00 30.00 L110.00 30.00" fill="none" stroke="black" stroke-width="2" marker-end="url(#planarrow)"/></svg>`
	_, routes, err := planExampleRoutes(base, []*iso.Connector{{Arrow: "triangle"}})
	if err != nil {
		t.Fatal(err)
	}
	args := fontArgs(t.TempDir())
	e := Example{SVG: "docs/assets/plan-test.svg"}
	if err := reviewExample(e, base, routes, t.TempDir(), args); err != nil {
		t.Fatal(err)
	}
	covered := strings.Replace(base, "</svg>", `<rect x="80" y="10" width="50" height="40" fill="white"/></svg>`, 1)
	if err := reviewExample(e, covered, routes, t.TempDir(), args); err == nil || !strings.Contains(err.Error(), "plan arrow has no visible ink") {
		t.Fatalf("covered arrow should fail independently of line: %v", err)
	}
}

func TestProposalComparisonPreservesItsControls(t *testing.T) {
	load := func(name string) *iso.Document {
		b, err := os.ReadFile("../../docs/assets/" + name + ".yaml")
		if err != nil {
			t.Fatal(err)
		}
		d, err := iso.LoadInput(context.Background(), "yaml", b, iso.LayoutDagre)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	before, after, top := load("proposal-queue"), load("proposal-queue-reviewed"), load("proposal-queue-reviewed-top")
	if len(after.Scene().Parts) != len(before.Scene().Parts)+1 || len(after.Scene().Connectors) != len(before.Scene().Connectors)+1 {
		t.Fatal("review must add exactly one component and edge")
	}
	if !reflect.DeepEqual(before.Scene().Parts, after.Scene().Parts[:len(before.Scene().Parts)]) || !reflect.DeepEqual(before.Scene().Connectors, after.Scene().Connectors[:len(before.Scene().Connectors)]) {
		t.Fatal("review changed existing components or edges")
	}
	if top.Canvas.Projection != "top" || after.Canvas.Projection != "iso" {
		t.Fatal("comparison must exercise different projections")
	}
	top.Canvas.Projection = "iso"
	if !reflect.DeepEqual(after, top) {
		t.Fatal("projection comparison changed more than the projection")
	}
}

func TestPlanLabelMaskBelongsOnlyToItsOwnConnector(t *testing.T) {
	svg := `<svg><path d="M0 10 L100 10" marker-end="url(#planarrow)"/><path d="M0 40 L100 40" marker-end="url(#planarrow)"/><g data-connector-label="1"><rect x="30" y="32" width="40" height="16"/></g></svg>`
	_, routes, err := planExampleRoutes(svg, []*iso.Connector{{Arrow: "triangle"}, {Arrow: "triangle"}})
	if err != nil {
		t.Fatal(err)
	}
	if routes[0].Drawing.Label != nil || routes[1].Drawing.Label == nil || routes[1].Drawing.Label.Rect != [4]float64{30, 32, 40, 16} {
		t.Fatal("label mask leaked to a neighboring route", routes)
	}
	for _, bad := range []string{strings.Replace(svg, `data-connector-label="1"`, `data-connector-label="2"`, 1), strings.Replace(svg, `width="40"`, `width="NaN"`, 1)} {
		if _, _, err := planExampleRoutes(bad, []*iso.Connector{{Arrow: "triangle"}, {Arrow: "triangle"}}); err == nil {
			t.Fatal("accepted invalid mask")
		}
	}
}

func TestLegacyPlanLabelOwnership(t *testing.T) {
	svg := `<rect x="181.80" y="190.00" width="82.40" height="30.00" rx="4" ry="4" fill="#ffffff"/><text x="223.00" y="205.00" font-size="22.00">HTTPS</text>`
	c := &iso.Connector{Label: "HTTPS", LabelFontSize: 22}
	points := [][2]float64{{161, 205}, {285, 205}}
	if legacyPlanLabel(svg, c, points) == nil {
		t.Fatal("missing own label")
	}
	for _, bad := range []string{svg + svg, strings.Replace(svg, "HTTPS", "query", 1), strings.Replace(svg, "181.80", "180.80", 1), strings.Replace(svg, "82.40", "100.00", 1), strings.Replace(svg, "<text", "<rect/><text", 1)} {
		if legacyPlanLabel(bad, c, points) != nil {
			t.Fatal("unrelated obstruction counted as own label")
		}
	}
}
