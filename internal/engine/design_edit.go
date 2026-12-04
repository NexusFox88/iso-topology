package engine

import (
	"context"

	"github.com/NexusFox88/iso-topology/internal/d2input"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/input"
)

// ApplyDesignOpText coordinates source surgery with the submitted design. Failed
// edits return the original source and no new design for a client to accept.
func ApplyDesignOpText(format string, src []byte, op editing.EditOp, options DesignOptions) ([]byte, DesignResult, error) {
	doc, err := input.LoadInput(context.Background(), format, src, d2input.LayoutDagre)
	if err != nil {
		return src, DesignResult{}, err
	}
	before, err := DesignScene(doc, options)
	if err != nil {
		return src, DesignResult{}, err
	}
	out, state, err := editing.ApplyDesignEdit(format, src, op, before)
	if err != nil {
		return src, DesignResult{}, err
	}
	afterDoc, err := input.LoadInput(context.Background(), format, out, d2input.LayoutDagre)
	if err != nil {
		return src, DesignResult{}, err
	}
	options.Previous, options.Reflow = &state, false
	after, err := DesignScene(afterDoc, options)
	if err != nil {
		return src, DesignResult{}, err
	}
	return out, after, nil
}
