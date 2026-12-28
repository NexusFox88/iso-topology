package handoff

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func TestNamedAudienceViews(t *testing.T) {
	src, err := os.ReadFile("../../../docs/assets/checkout-views/payments.yaml")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := os.ReadFile("../../../docs/assets/checkout-views/views.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := iso.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	design, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	project := iso.DesignProject{Version: 1, Format: "yaml", Source: string(src), State: design.State}
	raw, _ := json.Marshal(project)
	ctx := context.Background()
	b, err := Build(ctx, raw, Options{Views: spec})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Files["project.isotopo.json"], raw) || !bytes.Equal(b.Files["views.yaml"], spec) {
		t.Fatal("view edits mutated source")
	}
	if len(b.Manifest.Audiences) != 5 {
		t.Fatal("missing views")
	}
	for name, v := range b.Manifest.Audiences {
		if len(v.Defects) != 0 || len(v.Issues) != 0 {
			t.Fatalf("%s issues: %v %v", name, v.Defects, v.Issues)
		}
		if len(v.SourceEdges) != len(v.Edges) || b.Manifest.Files["view-"+name+".svg"] == "" {
			t.Fatalf("missing provenance: %s", name)
		}
	}
	view := b.Manifest.Audiences["briefing"]
	if !slices.Equal(view.SourceEdges, []int{2, 3, 4, 6}) || view.Labels["api"] != "Checkout" || view.Edges[0].From != "api.port-front" || view.Edges[3].From != "verify.port-left" {
		t.Fatal(view)
	}
	if b.Manifest.Views["iso"].Labels["api"] != "Pay API" {
		t.Fatal("label changed outside view")
	}
	project.Source = strings.Replace(project.Source, "Pay API", "API v2", 1)
	updated, _ := json.Marshal(project)
	changed, err := Build(ctx, updated, Options{Views: spec})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"payment", "overview", "dependencies"} {
		if changed.Manifest.Audiences[name].Labels["api"] != "API v2" {
			t.Fatalf("stale view %s", name)
		}
	}
	if !bytes.Equal(b.Files["view-writes.svg"], changed.Files["view-writes.svg"]) {
		t.Fatal("unrelated payment edit affected writes")
	}
}

func TestRejectInvalidAudienceRules(t *testing.T) {
	project, err := iso.ParseDesignProject(sample(t, "solutions/checkout"))
	if err != nil {
		t.Fatal(err)
	}
	for _, view := range []string{
		"{name: ../invalid, projection: iso}", "{name: test, projection: bottom}", "{name: a, projection: iso, include: [missing]}",
		"{name: a, projection: top, hide: [orders], labels: {orders: Billing}}",
		"{name: a, projection: top, hide: [pay], include: [pay]}",
		"{name: a, projection: top, collapse: {orders: events, events: orders}}",
		"{name: a, projection: top, hidden: [pay]}",
	} {
		b := Bundle{Files: map[string][]byte{}}
		if err := b.audiences(context.Background(), project, []byte("version: 1\nviews:\n  - "+view)); err == nil {
			t.Errorf("accepted %s", view)
		}
	}
}
