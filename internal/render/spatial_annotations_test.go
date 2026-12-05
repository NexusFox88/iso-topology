package render

import (
	"reflect"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/routing"
)

func TestSpatialCylinderFallbackRetainsAnnotationInk(t *testing.T) {
	// A caption shares its owner's semantic ID. It must remain separate from
	// that owner's physical volume and keep nested transforms and text intact.
	caption := `<g data-part="1" data-part-id="store"><g transform="translate(3 4)"><text>A &amp; B</text></g></g>`
	body := `<g data-part="0" data-part-id="store"><ellipse cx="10" cy="10" rx="9" ry="4"/></g>`
	line := `<g data-layer="connectors"><path data-connector="0" d="M 0 0 L 20 20" clip-path="url(#conn-visible-0)"/></g>`
	svg := `<svg xmlns="http://www.w3.org/2000/svg">` + caption + body + line + `</svg>`
	rc := &RouteCollector{Paint: make([]routing.ConnectorPaintPart, 2), Routes: []routing.ConnectorRoute{{Index: 0, Drawing: &routing.ConnectorDrawing{}}}}
	scene := routing.ConnectorSpatialScene{Boxes: []geometry.SpatialBox{{Id: "store"}, {Id: "store", NonSolid: true}}}
	got, order, layer, why := spatialAnnotationsLast(svg, rc, scene, 2)
	if why != "" || layer != 1 || !reflect.DeepEqual(order, []int{0, 1}) {
		t.Fatalf("wrong layer commit %v %d %s", order, layer, why)
	}
	if got != `<svg xmlns="http://www.w3.org/2000/svg">`+body+line+caption+`</svg>` {
		t.Fatal("fallback changed ink or lost the submitted clip", got)
	}
	if strings.Count(got, caption) != 1 {
		t.Fatal("caption duplicated")
	}
	// A malformed identity cannot cause partial output to be committed.
	broken := strings.Replace(svg, `data-part="1"`, `data-part="99"`, 1)
	got, _, _, why = spatialAnnotationsLast(broken, rc, scene, 2)
	if why == "" || got != broken {
		t.Fatal("invalid fallback was not atomic")
	}
}
