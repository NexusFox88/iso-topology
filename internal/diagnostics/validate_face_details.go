package diagnostics

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/iso25d"
)

func faceDetailIssues(doc *model.Document) []model.Issue {
	var issues []model.Issue
	check := func(shape, role, preset string, own *model.Style, path string) {
		eff := style.ResolveStyleWithRole(doc.Theme, shape, role, preset, own)
		if eff == nil {
			return
		}
		rounded, split := false, false
		if eff.Effects != nil {
			rounded = eff.Effects.CornerRadius != nil && *eff.Effects.CornerRadius > 0
			split = eff.Effects.FaceSplit != nil && *eff.Effects.FaceSplit
		}
		var names []string
		for name := range eff.Faces {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			face := eff.Faces[name]
			if face == nil || len(face.Details) == 0 {
				continue
			}
			at := path + ".style.faces." + name + ".details"
			supported := style.BoxFamilyShape(shape) && (name == "top" || name == "left" || name == "right" || name == "*") && (!rounded || split || name == "top")
			if shape == "cylinder" || shape == "queue" || shape == "stored_data" {
				supported = name == "top" || name == "left" || name == "right" || name == "*"
			}
			sides := map[string]int{"triprism": 3, "hexprism": 6, "octprism": 8}[shape]
			if sides > 0 {
				k, err := strconv.Atoi(strings.TrimPrefix(name, "side"))
				supported = name == "top" || name == "*" || (strings.HasPrefix(name, "side") && err == nil && k >= 0 && k < sides)
			}
			if !supported {
				issues = append(issues, model.Issue{Severity: model.SeverityWarning, Path: at, Message: "surface details require box/cylinder top/left/right or prism top/sideN; rounded side faces need effects.faceSplit: true"})
			}
			for i, d := range style.FlattenFaceDetails(face.Details) {
				if message := iso25d.FaceDetailError(d); message != "" {
					issues = append(issues, model.Issue{Severity: model.SeverityError, Path: fmt.Sprintf("%s[%d]", at, i), Message: message})
				}
			}
		}
	}
	var walk func([]*model.CompositePart, string)
	walk = func(parts []*model.CompositePart, path string) {
		for i, p := range parts {
			if p == nil {
				continue
			}
			at := fmt.Sprintf("%s.parts[%d]", path, i)
			check(p.Shape, p.Role, p.Preset, p.Style, at)
			walk(p.Parts, at)
		}
	}
	var ids []string
	for id := range doc.Nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		n := doc.Nodes[id]
		if n == nil {
			continue
		}
		check(n.Shape, n.Role, n.Preset, n.Style, "nodes."+id)
		walk(n.Parts, "nodes."+id)
	}
	return issues
}
