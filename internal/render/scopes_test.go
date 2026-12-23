package render

import (
	"strings"
	"testing"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

func TestCloudScopeLegendRepeatedTemplate(t *testing.T) {
	const base = `<svg viewBox="0 0 720 480"></svg>`
	bodies := map[string]scopeBody{"a": {w: 100, d: 100}, "b": {x: 200, w: 100, d: 100}}
	scopes := []model.Scope{
		{ID: "pool", Label: "Autoscale", Color: "#006655", Members: []string{"a"}},
		{ID: "pool-1", Label: "Autoscale", Color: "#006655", Members: []string{"b"}},
		{ID: "other", Label: "Autoscale", Color: "#444444", Members: []string{"a"}},
		{ID: "hidden", Label: "Other", Hidden: true, Members: []string{"a"}},
	}
	for _, iso := range []bool{true, false} {
		svg := drawScopes(base, scopes, bodies, 0, 0, iso)
		if strings.Count(svg, ">Autoscale</text>") != 2 || strings.Count(svg, "data-scope-member=") != 3 || !strings.Contains(svg, `data-scope="pool-1"`) || strings.Contains(svg, "Other") {
			t.Fatalf("iso=%v: expected separate memberships and one legend per label and color: %s", iso, svg)
		}
	}
}
