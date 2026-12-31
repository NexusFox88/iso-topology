package editing

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
)

// RestoreRequiredEdges is copy-on-write. Only explicit, uniquely authorized
// direct relations in this edit may be added. The caller still has to check
// the resulting layout, visible paths and revision before publishing.
func RestoreRequiredEdges(src []byte, q diagnostics.Requirements, allowed map[int]bool, previous *layout.LayoutState) ([]byte, []int, error) {
	doc, err := input.Parse(src)
	if err != nil {
		return src, nil, err
	}
	report := diagnostics.CheckRequirements(q, doc)
	for _, issue := range report.Problems {
		if issue.Code != "missing_edge" {
			return src, nil, fmt.Errorf("%s %s: %s", issue.Code, issue.Item, issue.Detail)
		}
	}
	locked := map[string]bool{}
	if previous != nil {
		for key, p := range previous.Positions {
			if !p.Locked {
				continue
			}
			parts := strings.Split(key, "/")
			id, _ := url.PathUnescape(parts[len(parts)-1])
			locked[id] = true
		}
	}
	out := src
	var added []int
	for i, e := range q.Edges {
		if report.Instances[i] >= 0 || (e.Kind != "" && e.Kind != "direct") {
			continue
		}
		a, b := report.Resolve(e.From), report.Resolve(e.To)
		if !allowed[i] || locked[model.EdgeEndpointBase(a)] || locked[model.EdgeEndpointBase(b)] {
			return src, nil, fmt.Errorf("missing_edge edges[%d] %s → %s: no unique repair authority or endpoint locked", i, a, b)
		}
		// A required direct link has a direction. Keep it explicit so both
		// projections show the target even when the theme omits arrows.
		out, err = ApplyOpText("yaml", out, EditOp{Kind: "add-edge", Fields: map[string]string{"from": a, "to": b, "arrow": "triangle"}})
		if err != nil {
			return src, nil, err
		}
		if e.Label != "" {
			out, err = ApplyOpText("yaml", out, EditOp{Kind: "set-field", Target: "edge", CI: len(doc.Scene().Connectors) + len(added), Fields: map[string]string{"label": e.Label}})
			if err != nil {
				return src, nil, err
			}
		}
		added = append(added, i)
	}
	check, err := input.Parse(out)
	if err != nil {
		return src, nil, err
	}
	if v := diagnostics.CheckRequirements(q, check); len(v.Problems) > 0 {
		return src, nil, fmt.Errorf("repair rejected: %v", v.Problems)
	}
	return out, added, nil
}
