package scene

import (
	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

// PlanEdge is one connector resolved to a world-space orthogonal route between
// two footprints — the shared geometry the renderer draws and the evaluator
// measures.
type PlanEdge struct {
	Ci       int // index in the scene's Connectors (matches data-connector)
	C        *model.Connector
	From, To geometry.PlanRect
	Pts      [][2]float64 // world route, source→target
	Refined  bool         // content-aware detours also contribute their ink to export bounds
	FramePts [][2]float64 // retain the baseline coordinate origin for fixed-port detours
}
