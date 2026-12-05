package geometry

import (
	"fmt"

	"github.com/NexusFox88/iso-topology/meshasset"
)

type modelVolume struct {
	solid         *meshasset.Volume
	origin, scale [3]float64
}

// WithModelVolume retains the box as a broad-phase bound and identity only.
// Exact interior queries use the closed source model in its own coordinates.
func WithModelVolume(box SpatialBox, solid *meshasset.Volume, min, size [3]float64) (SpatialBox, error) {
	if solid == nil {
		return box, fmt.Errorf("missing verified model volume")
	}
	v := &modelVolume{solid: solid}
	for k := range size {
		if !ConnectorFinite(size[k]) || size[k] <= 0 {
			return box, fmt.Errorf("invalid model volume dimensions")
		}
		v.scale[k] = (box.Hi[k] - box.Lo[k]) / size[k]
		v.origin[k] = box.Lo[k] - min[k]*v.scale[k]
		if !ConnectorFinite(v.scale[k]) || v.scale[k] <= 0 || !ConnectorFinite(v.origin[k]) {
			return box, fmt.Errorf("invalid model volume transform")
		}
	}
	box.model = v
	return box, nil
}
func (b SpatialBox) HasModelVolume() bool { return b.model != nil }
func (b SpatialBox) ModelIntervals(a, c [3]float64) ([][2]float64, error) {
	if b.model == nil {
		return nil, fmt.Errorf("body has no model volume")
	}
	var from, to meshasset.Vec3
	for k := range a {
		from[k] = (a[k] - b.model.origin[k]) / b.model.scale[k]
		to[k] = (c[k] - b.model.origin[k]) / b.model.scale[k]
	}
	return b.model.solid.Intervals(from, to)
}
