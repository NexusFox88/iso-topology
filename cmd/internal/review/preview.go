package review

import (
	"context"
	"encoding/json"
	"fmt"
	iso "github.com/NexusFox88/iso-topology"
	"reflect"
)

// PreviewSession belongs to a single browser worker. Only the reference
// drawing is retained across edits. Its key includes the saved positions.
type PreviewSession struct {
	project  iso.DesignProject
	original snapshot
	drawing  iso.DesignResult
}

// VerifyPreview accepts the renderer's own output, never a client-provided
// report. Reuse a render only when its inputs match the CLI replay exactly.
// A reflow or a changed layout state requires replaying the saved candidate.
func (s *PreviewSession) VerifyPreview(ctx context.Context, base iso.DesignProject, expect []byte, source string, doc *iso.Document, design iso.DesignResult, options iso.DesignOptions) (Verdict, iso.DesignResult, error) {
	fail := func(err error) (Verdict, iso.DesignResult, error) { return Verdict{}, iso.DesignResult{}, err }
	rules, err := parseExpect(expect)
	if err != nil {
		return fail(err)
	}
	if len(doc.Nodes) != 1 || doc.Scene() == nil || doc.Scene().Shape != "composite" {
		return fail(fmt.Errorf("review requires one composite scene"))
	}
	candidate := iso.DesignProject{Version: 1, Format: "yaml", Source: source, State: design.State}
	var after snapshot
	reuse := !options.Reflow && options.Width == 0 && options.Purpose == "" && reflect.DeepEqual(options.Previous, &design.State)
	if reuse {
		after, err = observe(ctx, candidate, doc, design)
	} else {
		raw, e := json.Marshal(candidate)
		if e != nil {
			return fail(e)
		}
		after, err = read(ctx, raw)
	}
	if err != nil {
		return fail(err)
	}
	if !reflect.DeepEqual(s.project, base) || s.original.doc == nil {
		before, drawing := after, design
		if !reflect.DeepEqual(base, candidate) || !reuse {
			raw, e := json.Marshal(base)
			if e != nil {
				return fail(e)
			}
			before, err = replay(ctx, raw, &drawing)
			if err != nil {
				return fail(err)
			}
		}
		s.project, s.original, s.drawing = base, before, drawing
	}
	v, err := verifySnapshots(s.original, after, rules)
	return v, s.drawing, err
}
