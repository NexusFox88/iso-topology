package integration_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/meshasset"
)

func portableModelDocument(t *testing.T) *isotopo.Document {
	t.Helper()
	data, e := os.ReadFile("meshasset/testdata/device.glb")
	if e != nil {
		t.Fatal(e)
	}
	a, e := meshasset.NewAsset(data, "Gateway", meshasset.Limits{})
	if e != nil {
		t.Fatal(e)
	}
	return &isotopo.Document{Assets: meshasset.Library{a.ID(): a}, Nodes: map[string]*isotopo.Node{"scene": {Shape: "composite", Parts: []*isotopo.CompositePart{{ID: "gateway", Shape: "rectangle", Appearance: &isotopo.Appearance{Asset: a.ID()}, Label: "Gateway"}, {ID: "service", Shape: "rectangle", Label: "Service", Offset: &isotopo.WorldPoint{WX: 260}}}, Connectors: []*isotopo.Connector{{From: "gateway", To: "service", Routing: "orthogonal", Label: "request"}}}}}
}
func TestModelProjectReopenAndFragments(t *testing.T) {
	doc := portableModelDocument(t)
	src, e := json.Marshal(doc)
	if e != nil {
		t.Fatal(e)
	}
	project := isotopo.DesignProject{Version: 1, Format: "json", Source: string(src), State: isotopo.LayoutState{Version: 1}}
	bytes, e := json.Marshal(project)
	if e != nil {
		t.Fatal(e)
	}
	restored, e := isotopo.ParseDesignProject(bytes)
	if e != nil {
		t.Fatal(e)
	}
	if restored.Source != project.Source {
		t.Fatal("project changed authored source")
	}
	parsed, e := isotopo.ParseJSON([]byte(restored.Source))
	if e != nil {
		t.Fatal(e)
	}
	for _, view := range []string{"iso", "top"} {
		parsed.Canvas = &isotopo.Canvas{Projection: view}
		svg := isotopo.RenderDocument(parsed)["scene"]
		if !strings.Contains(svg, "data:image/png;base64,") || !strings.Contains(svg, "Gateway") || !strings.Contains(svg, "request") {
			t.Fatalf("%s view lost model, caption or connector", view)
		}
	}
	fragments := isotopo.PartFragments(parsed)
	fragment, e := json.Marshal(fragments["gateway"])
	if e != nil {
		t.Fatal(e)
	}
	independent, e := isotopo.ParseJSON(fragment)
	if e != nil {
		t.Fatal(e)
	}
	svg := isotopo.RenderDocument(independent)["gateway"]
	if !strings.Contains(svg, "data:image/png;base64,") || !strings.Contains(svg, "Gateway") {
		t.Fatal("standalone model fragment is not portable or lost caption")
	}
}
func TestModelGoBindingAndStaleReference(t *testing.T) {
	doc := portableModelDocument(t)
	if e := isotopo.ResolveModelAssets(doc); e != nil {
		t.Fatal(e)
	}
	for _, issue := range isotopo.Validate(doc) {
		if issue.Severity == isotopo.SeverityError {
			t.Fatalf("valid model rejected: %v", issue)
		}
	}
	original := doc.Nodes["scene"].Parts[0]
	original.Appearance.Asset = "sha256:missing"
	issues := isotopo.Validate(doc)
	found := false
	for _, issue := range issues {
		if strings.Contains(issue.Path, "appearance.asset") && issue.Severity == isotopo.SeverityError {
			found = true
		}
	}
	if !found {
		t.Fatal("changed asset reference reused a stale model")
	}
}
