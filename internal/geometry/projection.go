package geometry

import (
	"math"

	"github.com/MarkovWangRR/iso-topology/iso25d"
)

// Single source: the projection constants live in iso25d; this package
// references them so the two can never drift (see iso25d.Cos30).
const (
	Cos30 = iso25d.Cos30
	Sin30 = iso25d.Sin30
)

// ProjectIso mirrors iso25d's project(), including its coordinate
// quantization — both must agree exactly or the connector/label layer
// drifts off the parts (see iso25d.Cos30's single-source-of-truth note).
func ProjectIso(wx, wy, wz float64) (float64, float64) {
	return quantIso(wx*Cos30 - wy*Cos30), quantIso(wx*Sin30 + wy*Sin30 - wz)
}

// quantIso quantizes a projected coordinate to the same 1e-6 quantum as
// iso25d.project, so sub-ULP FMA differences between Go toolchains can't
// flip threshold decisions (anchor picks, facing tests) between builds.
func quantIso(v float64) float64 { return math.Round(v*1e6) / 1e6 }

// IsoUnproject inverts projectIso at a known world z: given a screen-user
// point (sx, sy) WITHOUT the parts-origin translation, it returns the world
// (wx, wy) that projects there. Exact up to projectIso's 1e-6 quantization.
//
//	sx = wx·cos30 − wy·cos30   →  wx − wy = sx / cos30
//	sy = wx·sin30 + wy·sin30 − wz  →  wx + wy = (sy + wz) / sin30
func IsoUnproject(sx, sy, wz float64) (wx, wy float64) {
	a := sx / Cos30        // wx − wy
	b := (sy + wz) / Sin30 // wx + wy
	return (a + b) / 2, (b - a) / 2
}
