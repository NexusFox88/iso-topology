package evidence

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"gopkg.in/yaml.v3"
)

// Rules bind resources to stable IDs. Many resources may share one part.
// An explicit reason is required for each out-of-scope resource.
type Rules struct {
	Version int
	Bind    map[string]string
	Ignore  map[string]string
}

type Report struct {
	Status   string    `json:"status"`
	Matched  int       `json:"matched"`
	Ignored  int       `json:"ignored"`
	Skipped  int       `json:"unsupported_or_data"`
	Findings []Finding `json:"findings"`
}
type Finding struct {
	Resource string `json:"resource"`
	Problem  string `json:"problem"`
	Part     string `json:"part,omitempty"`
}

func (i Inventory) Check(data, source []byte) (Report, error) {
	var r Rules
	d := yaml.NewDecoder(bytes.NewReader(data))
	d.KnownFields(true)
	if err := d.Decode(&r); err != nil || r.Version != 1 || d.Decode(new(any)) != io.EOF {
		return Report{}, errors.New("expected a version 1 map with bind and optional ignore")
	}
	for id, reason := range r.Ignore {
		_, bound := r.Bind[id]
		if bound || strings.TrimSpace(reason) == "" {
			return Report{}, fmt.Errorf("%q needs one binding or one reason to ignore it", id)
		}
	}
	for id, part := range r.Bind {
		if strings.TrimSpace(part) == "" {
			return Report{}, fmt.Errorf("empty binding for %q", id)
		}
	}
	if len(i.resources) == 0 && len(r.Bind)+len(r.Ignore) == 0 {
		return Report{}, errors.New("cannot verify empty inventory and empty rules")
	}
	var probe map[string]any
	if err := yaml.Unmarshal(source, &probe); err != nil {
		return Report{}, errors.New("invalid diagram input")
	}
	if _, ok := probe["layout_state"]; ok {
		p, err := iso.ParseDesignProject(source)
		if err != nil || p.Format == "d2" {
			return Report{}, errors.New("expected a YAML or JSON diagram project")
		}
		source = []byte(p.Source)
	}
	doc, err := iso.Parse(source)
	if err != nil || doc.Scene() == nil || len(doc.Nodes) != 1 {
		return Report{}, errors.New("expected a single diagram scene")
	}
	ids := map[string]int{}
	scene.WalkPartTree(doc.Scene().Parts, func(p *model.CompositePart) { ids[p.ID]++ })
	report := Report{Status: "pass", Skipped: i.skipped, Findings: []Finding{}}
	for id := range i.resources {
		part, ok := r.Bind[id]
		switch {
		case r.Ignore[id] != "":
			report.Ignored++
		case !ok:
			report.Findings = append(report.Findings, Finding{id, "unmapped", ""})
		case ids[part] != 1:
			report.Findings = append(report.Findings, Finding{id, "missing_or_ambiguous_part", part})
		default:
			report.Matched++
		}
	}
	for id, part := range r.Bind {
		if !i.resources[id] {
			report.Findings = append(report.Findings, Finding{id, "missing_resource", part})
		}
	}
	for id := range r.Ignore {
		if !i.resources[id] {
			report.Findings = append(report.Findings, Finding{id, "stale_ignore", ""})
		}
	}
	slices.SortFunc(report.Findings, func(a, b Finding) int { return strings.Compare(a.Resource, b.Resource) })
	if len(report.Findings) > 0 {
		report.Status = "drift"
	}
	return report, nil
}
