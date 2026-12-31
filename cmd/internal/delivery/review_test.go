package delivery

import (
	"bytes"
	"encoding/xml"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/editing"
)

func TestReviewIsSupplementary(t *testing.T) {
	doc, err := iso.ParseYAML([]byte(`nodes:
  scene:
    shape: composite
    parts:
    - {id: left, label: Editor, shape: rectangle}
    - {id: right, label: Runtime, shape: rectangle}
    connectors:
    - {from: left, to: right, label: Execute, arrow: triangle}
    - {from: right, to: left, label: Return, arrow: triangle, stroke: {dash: "5 4"}}
`))
	if err != nil {
		t.Fatal(err)
	}
	opts := iso.DesignOptions{}
	if err = editing.RequestReadingGrid(&opts); err != nil {
		t.Fatal(err)
	}
	r, err := iso.DesignScene(doc, opts)
	if err != nil {
		t.Fatal(err)
	}
	g := Inventory(doc)
	before := r.Scene.SVG
	plain, review := map[string][]byte{}, map[string][]byte{}
	_, err = reader(g, r, Review{}, plain)
	if err != nil {
		t.Fatal(err)
	}
	page, err := reader(g, r, Review{Title: "Diagram </title><script>1</script>", Summary: "One & two"}, review)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(page, []byte("<script>1")) || plain["review.svg"] != nil || len(review["plan.svg"]) == 0 || !bytes.Equal(plain["plan.svg"], review["plan.svg"]) || before != r.Scene.SVG || !bytes.Contains(review["review.svg"], []byte(before)) {
		t.Fatal("unsafe title or mutated scene")
	}
	var svg pageSVG
	if err := xml.Unmarshal(review["review.svg"], &svg); err != nil {
		t.Fatal(err)
	}
	if labels := legend(before, g); len(labels) != 1 || labels[0] != "Return" {
		t.Fatalf("legend from actual dash: %v", labels)
	}
	if string(review["plan.svg"]) != r.Preview("top").SVG {
		t.Fatal("reader plan differs from interactive view")
	}
	paths := planTraces(g, r, review)
	if len(paths) != 2 || paths[0][0] == paths[1][len(paths[1])-1] {
		t.Fatal("opposite arrows share a lane")
	}
	if !strings.Contains(string(page), "Return") || !strings.Contains(string(page), "Execute") {
		t.Fatal("missing directions")
	}
}
