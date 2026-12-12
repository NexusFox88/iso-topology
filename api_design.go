package isotopo

import (
	"github.com/NexusFox88/iso-topology/internal/catalog"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/engine"
	"github.com/NexusFox88/iso-topology/internal/layout"
	"github.com/NexusFox88/iso-topology/internal/render"
)

// WorkflowCap describes a supported high-level design workflow in capabilities.
type WorkflowCap = catalog.WorkflowCap

// DesignProject is a portable versioned source/state pair. Format defaults to
// YAML for compatibility with browser exports that omit it. Serialize as JSON.
type DesignProject = editing.DesignProject

// ParseDesignProject reads an .isotopo.json project and validates its format,
// version and state geometry. DesignScene validates the contained architecture.
func ParseDesignProject(data []byte) (DesignProject, error) {
	return editing.ParseDesignProject(data)
}

// DesignOptions controls the versioned architecture-first drawing workflow.
// Persist Previous separately from source. Reflow releases soft position
// preferences but retains locks. Purpose selects a reading budget; Width
// overrides it. Both persist in LayoutState for subsequent edits and reopen.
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

// ApplyDesignOpText applies an edit against the design the user saw. Direct
// node drags update explicit layout state instead of freezing every node into
// source coordinates. Save the returned source and state together; errors return
// the original source and no candidate to accept.
func ApplyDesignOpText(format string, src []byte, op EditOp, options DesignOptions) ([]byte, DesignResult, error) {
	return engine.ApplyDesignOpText(format, src, op, options)
}

// DesignTopologyHTML creates Studio markup for a portable source/state project.
func DesignTopologyHTML(svg, sourceText, sourceLang, sourceFilename string, state LayoutState) string {
	return render.DesignTopologyHTML(svg, sourceText, sourceLang, sourceFilename, state)
}

// ReadingBundle is a set of same-source detail views with explicit object and
// relationship coverage. It supplements, and never replaces, the full project.
type ReadingBundle = editing.ReadingBundle
type ReadingView = editing.ReadingView

// BuildReadingBundle creates bounded readable neighborhoods at a target width.
// Complete=false identifies uncovered objects; success is not visual approval.
// Source and the full diagram's layout history remain unchanged.
func BuildReadingBundle(doc *Document, width float64) (ReadingBundle, error) {
	return engine.BuildReadingBundle(doc, width)
}
