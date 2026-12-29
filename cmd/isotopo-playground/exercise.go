package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/cmd/internal/review"
	"github.com/NexusFox88/iso-topology/internal/engine"
)

// A browser check is practice, not CI. A protected CI checkout supplies its
// own baseline and policy independently of the downloaded project.
type exercise struct {
	Name   string            `json:"name"`
	Before iso.DesignProject `json:"before"`
	Expect json.RawMessage   `json:"expect"`
	Apply  bool              `json:"apply"`
	Device string            `json:"device"`
	Switch string            `json:"switch"`
	Top    bool              `json:"top"`
}

type comparison struct {
	Verdict  *review.Verdict `json:"verdict,omitempty"`
	Error    string          `json:"error,omitempty"`
	Original string          `json:"original"`
}

func (ex exercise) edit(doc *iso.Document, src []byte) ([]byte, error) {
	var edits []iso.EditOp
	rename := func(id, label string) {
		edits = append(edits, iso.EditOp{Kind: "set-field", Target: "node", ID: id, Fields: map[string]string{"label": label}})
	}
	switch ex.Name {
	case "queue":
		return insertQueue(doc, string(src))
	case "store":
		if (ex.Device != "lane1" && ex.Device != "lane2") || (ex.Switch != "new" && ex.Switch != "old") {
			return nil, fmt.Errorf("select a till and a switch")
		}
		// Resolve the connector afresh: users can reorder the YAML between clicks.
		index := -1
		for i, e := range doc.Scene().Connectors {
			if !strings.HasPrefix(e.To, ex.Device+".") {
				continue
			}
			if index >= 0 || !(strings.HasPrefix(e.From, "old.") || strings.HasPrefix(e.From, "new.")) {
				return nil, fmt.Errorf("expected one existing cable from a switch to the selected till")
			}
			index = i
		}
		if index < 0 {
			return nil, fmt.Errorf("the selected till has no switch connection")
		}
		from, to := ex.Switch+".port-right", ex.Device+".port-left"
		if ex.Switch == "old" && ex.Device == "lane2" {
			from, to = "old.port-front", "lane2.port-back"
		}
		if e := doc.Scene().Connectors[index]; e.From == from && e.To == to {
			return nil, fmt.Errorf("this till is already connected to that switch")
		}
		edits = append(edits, iso.EditOp{Kind: "set-field", Target: "edge", CI: index, Fields: map[string]string{"from": from, "to": to}})
	case "sql":
		rename("check", "Compile")
	case "team":
		rename("orders", "Delivery")
		rename("returns", "Policy FAQ")
	default:
		return nil, fmt.Errorf("unknown exercise")
	}
	for _, op := range edits {
		updated, err := iso.ApplyOpText("yaml", src, op)
		if err != nil {
			return nil, err
		}
		src = updated
	}
	return src, nil
}

type browserSession struct {
	baseline review.PreviewSession
}

func (p *browserSession) compare(ex exercise, result *response, doc *iso.Document, design iso.DesignResult, options iso.DesignOptions) *comparison {
	c := &comparison{}
	v, baseline, err := p.baseline.VerifyPreview(context.Background(), ex.Before, ex.Expect, result.Source, doc, design, options)
	if err != nil {
		c.Error = err.Error()
		return c
	}
	c.Verdict = &v
	c.Original = baseline.Scene.SVG
	if ex.Top {
		prior, _ := engine.PreviewDesignWithReport(baseline, "top")
		current, report := engine.PreviewDesignWithReport(design, "top")
		if prior.SVG == "" || current.SVG == "" {
			c.Error = "Top-down preview unavailable."
			return c
		}
		c.Original = prior.SVG
		result.SVG = current.SVG
		result.Report = &report
	}
	return c
}
