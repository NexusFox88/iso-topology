package editing

import (
	"context"
	"fmt"

	"github.com/NexusFox88/iso-topology/internal/d2input"
	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/input"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/yamledit"
)

// EditOp describes one direct-manipulation edit. It mirrors the operations the
// Studio canvas produces; Kind selects which fields are read.
//
//		move       — Target node|edge + DWX/DWY world drag delta (+ Snap grid step,
//		             or Waypoints for a drawio-style per-segment edge edit)
//		move-segment — CI + Segment (pre-clip route index) + DWX/DWY: move an
//		             orthogonal leg, preserving world Z and docked endpoints.
//		move-multi — IDs + DWX/DWY: apply the SAME world delta to every listed node
//		             in ONE text surgery (Studio group-move). Atomic: any id that
//		             fails aborts the whole op and the source is returned unchanged.
//		set-field  — Target node|edge|canvas + Fields: dotted YAML path → value
//		add        — append a rectangle; Fields.sizing=auto leaves dimensions unset
//		delete     — Target node|edge (a node also drops its connectors)
//		delete-multi — IDs: delete every listed node in one atomic surgery
//	 scope      — ID + selected IDs and Fields.action: create, update, hide,
//	              show, raise, lower or remove a cross-group scope.
//	 arrange    — IDs + Fields.action: group, ungroup, align, distribute,
//	              scale or reorder a group.
//	 clone      — ID or IDs: copy a subgraph with its internal connections.
//	 service    — Fields.ref: add a catalog service or replace the icon at ID.
//	 duplicate  — Target node: clone it with a fresh id, offset down-right
//		set-appearance — ID + Fields.asset (validated asset JSON); empty resets the appearance
type EditOp struct {
	Kind      string            `json:"kind"`
	Target    string            `json:"target,omitempty"`  // node | edge | canvas
	ID        string            `json:"id,omitempty"`      // part id
	IDs       []string          `json:"ids,omitempty"`     // move-multi / delete-multi: batch part ids
	CI        int               `json:"ci,omitempty"`      // connector index
	Segment   int               `json:"segment,omitempty"` // move-segment: pre-clip route segment
	Fields    map[string]string `json:"fields,omitempty"`  // set-field: path → value
	DWX       float64           `json:"dwx,omitempty"`     // move: world drag delta
	DWY       float64           `json:"dwy,omitempty"`
	Snap      float64           `json:"snap,omitempty"`      // move: grid step (0 = none)
	Waypoints [][2]float64      `json:"waypoints,omitempty"` // edge move: interior corners
}

// RenderSource validates and renders a DSL document to one topology SVG. Parse
// and validation errors are returned as Issues (with an error-severity entry),
// not as err — err is reserved for future I/O paths and is currently always nil.
// The layout engine is the default (dagre); d2 auto-layout honours it, YAML/JSON
// have no layout step.
func RenderSource(format string, src []byte) (svg string, issues []model.Issue, err error) {
	doc, derr := input.LoadInput(context.Background(), format, src, d2input.LayoutDagre)
	if derr != nil {
		return "", []model.Issue{{Severity: model.SeverityError, Path: "$", Message: derr.Error()}}, nil
	}
	issues = diagnostics.Validate(doc)
	if format != "d2" {
		issues = append(issues, diagnostics.UnknownKeyIssues(src)...)
	}
	for _, i := range issues {
		if i.Severity == model.SeverityError {
			return "", issues, nil
		}
	}
	if scene := doc.Scene(); scene != nil {
		svg = render.RenderWithCanvas(scene, doc.Theme, doc.Canvas, doc.Annotations)
	}
	if svg == "" {
		issues = append(issues, model.Issue{
			Severity: model.SeverityError, Path: "$",
			Message: "document renders no scene — it has no nodes (or the scene resolves empty)",
		})
	}
	return svg, issues, nil
}

// ApplyOp applies a direct-manipulation edit to DSL text and re-renders it:
// newSrc is the rewritten document (comments and formatting preserved), svg and
// issues are RenderSource of that result. The operation is stateless — newSrc
// is a pure function of (format, src, op). err is non-nil only when the op
// itself can't be applied (e.g. the target id isn't in the source).
func ApplyOp(format string, src []byte, op EditOp) (newSrc []byte, svg string, issues []model.Issue, err error) {
	newSrc, err = ApplyOpText(format, src, op)
	if err != nil {
		return src, "", nil, err
	}
	svg, issues, _ = RenderSource(format, newSrc)
	return newSrc, svg, issues, nil
}

// ApplyOpText applies an edit and returns ONLY the rewritten DSL text — the
// comment-preserving transform, without rendering. Embedders that render
// separately (or with a non-default layout engine) use this.
func ApplyOpText(format string, src []byte, op EditOp) ([]byte, error) {
	out, err := applyOpText(format, src, op)
	if err != nil {
		return src, err
	}
	// Universal safety net: a text-surgery op must NEVER return a document it
	// made unparseable (the result is fed to the next edit in the chain, so a
	// silent corruption poisons the whole session). If the original parsed and
	// the result doesn't, surface it as an error on the ORIGINAL source instead.
	// Skips d2, whose source isn't YAML/JSON.
	if format != "d2" && string(out) != string(src) {
		if _, perr := input.Parse(out); perr != nil {
			if _, ok := input.Parse(src); ok == nil {
				return src, fmt.Errorf("%s: edit would make the document unparseable: %w", op.Kind, perr)
			}
		}
	}
	return out, nil
}

func applyOpText(format string, src []byte, op EditOp) ([]byte, error) {
	// Ops that LOCATE a nested child by line can't address children hidden in a
	// single-line inline `parts: [ {…} ]`; expand those to block form first so
	// the edit hits the right node (not the outer group). No-op without inline
	// lists; d2 is left alone.
	if format != "d2" {
		switch op.Kind {
		case "move", "move-multi", "set-field", "delete", "delete-multi", "duplicate", "reparent":
			src = []byte(yamledit.ExpandInlineParts(string(src)))
		}
	}
	switch op.Kind {
	case "scope":
		return applyScope(format, src, op)
	case "arrange":
		return arrange(format, src, op, nil)
	case "service":
		return applyService(format, src, op)
	case "set-appearance":
		return applyAppearance(format, src, op)
	case "move-segment":
		return applyMoveSegment(format, src, op)
	case "move":
		return applyMove(format, src, op)
	case "move-multi":
		return applyMoveMulti(format, src, op)
	case "delete-multi":
		return applyDeleteMulti(format, src, op)
	case "set-field":
		return applySetField(src, op)
	case "add":
		if op.Fields["sizing"] != "" && op.Fields["sizing"] != "auto" {
			return src, fmt.Errorf("add: sizing must be auto or omitted")
		}
		out, ok := yamledit.AddPart(string(src))
		if op.Fields["sizing"] == "auto" {
			out, ok = yamledit.AddAutoPart(string(src))
		}
		if !ok {
			return src, fmt.Errorf("add: scene parts block not found")
		}
		return []byte(out), nil
	case "add-edge":
		from, to := op.Fields["from"], op.Fields["to"]
		if from == "" || to == "" {
			return src, fmt.Errorf("add-edge: from and to are required")
		}
		// Validate both endpoints exist (mirrors set-field/delete) so we don't
		// silently append a dangling connector that blanks the whole render.
		doc, derr := input.Parse(src)
		if derr == nil {
			for _, endpoint := range []struct{ ref, anchor string }{{from, op.Fields["fromAnchor"]}, {to, op.Fields["toAnchor"]}} {
				if err := checkEditEndpoint(doc, endpoint.ref, endpoint.anchor); err != nil {
					return src, err
				}
			}
		}
		out, ok := yamledit.AddConnector(string(src), from, to, op.Fields["fromAnchor"], op.Fields["toAnchor"])
		if !ok {
			return src, fmt.Errorf("add-edge: connectors block not found and no parts block to anchor to")
		}
		// A directed drag in Studio must keep its direction in both views.
		// Older clients leave the arrow implicit.
		if op.Fields["arrow"] == "triangle" {
			if derr != nil || doc.Scene() == nil {
				return src, fmt.Errorf("add-edge: missing scene for directed edge")
			}
			directed, err := applySetField([]byte(out), EditOp{Target: "edge", CI: len(doc.Scene().Connectors), Fields: map[string]string{"arrow": "triangle"}})
			if err != nil {
				return src, err
			}
			return directed, nil
		}
		return []byte(out), nil
	case "delete":
		return applyDelete(format, src, op)
	case "clone":
		return cloneSubgraph(format, src, op, nil)
	case "duplicate":
		return applyDuplicate(format, src, op)
	case "reparent":
		return applyReparent(format, src, op)
	default:
		return src, fmt.Errorf("unknown op kind %q", op.Kind)
	}
}
