package isotopo

import (
	"github.com/NexusFox88/iso-topology/internal/catalog"
	"github.com/NexusFox88/iso-topology/internal/engine"
	"github.com/NexusFox88/iso-topology/internal/layout"
)

// WorkflowCap describes a supported high-level design workflow in capabilities.
type WorkflowCap = catalog.WorkflowCap

// DesignOptions controls the versioned architecture-first drawing workflow.
// Persist Previous separately from source. Reflow releases soft position
// preferences but retains locks. Width is the intended display width in pixels.
type DesignOptions = engine.DesignOptions

// DesignResult returns one selected drawing, its interaction model and observed
// quality report, plus explicit state for the next edit. A successful call does
// not guarantee a defect-free graph: inspect Report for residual issues.
type DesignResult = engine.DesignResult

// LayoutState is serializable parent-local layout history keyed by escaped ID
// paths. It is separate from authored source, and contains no process cache.
type LayoutState = layout.LayoutState

// LayoutPosition records dimensions and parent-local world position. Locked
// prevents automatic position changes, including Reflow; newly authored source
// coordinates take precedence. A lock does not prevent content-driven resizing.
type LayoutPosition = layout.LayoutPosition

// DesignScene chooses a content-measured, routed composition and supplies the
// technical-v1 presentation for an unthemed document. Explicit author styling,
// dimensions, layout rules, ports and waypoints remain authoritative. Source is
// never mutated. Use the returned state with the next source revision to keep
// existing parts stable; save source and state together for undo or reopen.
func DesignScene(doc *Document, options DesignOptions) (DesignResult, error) {
	return engine.DesignScene(doc, options)
}
