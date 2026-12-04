package diagnostics_test

import (
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/input"
)

func TestStructuredContentFitsAndAuthorConstraints(t *testing.T) {
	source := `theme: {use: technical}
nodes:
  service:
    shape: rectangle
    content:
      header: Order service
      rows: [POST /orders, Publishes OrderCreated, 'Owner: Commerce']
`
	for _, explicit := range []bool{false, true} {
		src := source
		if explicit {
			src = strings.Replace(src, "shape: rectangle", "shape: rectangle\n    geom: {w: 168, d: 104, h: 18}", 1)
		}
		doc, err := input.ParseYAML([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		seen := false
		for _, fit := range diagnostics.ContentFits(doc) {
			if fit.Fit.Face == "right" {
				seen = true
				if explicit != (fit.Fit.Status == "estimated-overflow") {
					t.Fatalf("wrong side budget: %+v", fit)
				}
				issue, ok := diagnostics.ContentFitIssue(fit)
				if explicit && (!ok || !strings.Contains(issue.Message, "right-face")) {
					t.Fatal("side overflow mislabeled as top face")
				}
			}
		}
		if !seen {
			t.Fatal("body rows invisible to diagnostics")
		}
		if explicit && doc.Nodes["service"].Geom.H != 18 {
			t.Fatal("authored height overwritten")
		}
	}
	doc, err := input.ParseYAML([]byte(strings.Replace(source, "shape: rectangle", "shape: cylinder", 1)))
	if err != nil {
		t.Fatal(err)
	}
	warned := false
	for _, issue := range diagnostics.Validate(doc) {
		if strings.Contains(issue.Message, "does not render body rows") {
			warned = true
		}
	}
	if !warned {
		t.Fatal("unsupported rows were silently accepted")
	}
}

func TestStructuredCellsAutomaticSizing(t *testing.T) {
	src := `theme: {use: technical}
nodes:
  table:
    shape: rectangle
    content:
      header: Order table
      cells: [[Column, Type], [order_id, uuid], [customerAccountIdentifier, string]]
      cellColors: [['#eef0ed', '#eef0ed']]
`
	doc, err := input.ParseYAML([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, obs := range diagnostics.ContentFits(doc) {
		if strings.HasPrefix(obs.Fit.Face, "top.cell") {
			count++
		}
		if obs.Fit.Status != "estimated-fit" {
			t.Fatalf("table failed fit: %+v", obs)
		}
		for _, item := range obs.Fit.Items {
			if item.Kind == "text" && item.FontSize < 15.99 {
				t.Fatalf("auto table shrunk text: %+v", item)
			}
		}
	}
	if count != 6 {
		t.Fatalf("flatten dropped cells: %d", count)
	}
	if doc.Nodes["table"].Geom.W <= 168 && doc.Nodes["table"].Geom.D <= 104 {
		t.Fatal("table did not grow")
	}
}
