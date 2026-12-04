package iso25d

import (
	"fmt"
	"math"

	"github.com/NexusFox88/iso-topology/meshasset"
)

// ModelSurface is the shared physical triangle contract for model rendering,
// docking, hit regions and spatial visibility. Positions use the same bottom
// origin and projection as built-in shapes; they are never screenshot bounds.
type ModelSurface struct {
	World    [3][3]float64
	Normals  [3][3]float64
	Screen   [3][2]float64
	Material meshasset.Material
}

func modelDimensions(o ConvertOpts) (w, d, h float64) {
	if o.Model == nil {
		return 0, 0, 0
	}
	s := o.Model.Size()
	if s[0] <= 0 || s[1] <= 0 || s[2] <= 0 {
		return 0, 0, 0
	}
	// A single authored dimension scales uniformly. Additional dimensions are
	// explicit non-uniform constraints, never invented to match legacy boxes.
	scale := 120 / math.Max(s[0], math.Max(s[1], s[2]))
	if o.Width > 0 {
		scale = o.Width / s[0]
	} else if o.Depth > 0 {
		scale = o.Depth / s[1]
	} else if o.Height > 0 {
		scale = o.Height / s[2]
	}
	w, d, h = s[0]*scale, s[1]*scale, s[2]*scale
	if o.Width > 0 {
		w = o.Width
	}
	if o.Depth > 0 {
		d = o.Depth
	}
	if o.Height > 0 {
		h = o.Height
	}
	return
}

// ModelSurfaces resolves the same camera-facing facets used for raster output.
// It retains holes and disjoint islands; no convex or bounding-box replacement.
func ModelSurfaces(o ConvertOpts) ([]ModelSurface, error) { return modelSurfaces(o, false) }

func modelSurfaces(o ConvertOpts, plan bool) ([]ModelSurface, error) {
	if err := o.Model.Validate(); err != nil {
		return nil, err
	}
	w, d, h := modelDimensions(o)
	if w <= 0 || d <= 0 || h <= 0 || math.IsNaN(w+d+h) || math.IsInf(w+d+h, 0) || math.Max(w, math.Max(d, h)) > 100000 {
		return nil, fmt.Errorf("node model requires finite positive dimensions")
	}
	size := o.Model.Size()
	scale := [3]float64{w / size[0], d / size[1], h / size[2]}
	out := make([]ModelSurface, 0, len(o.Model.Triangles))
	for _, t := range o.Model.Triangles {
		f := ModelSurface{Material: o.Model.Materials[t.Material]}
		for j, i := range t.Vertices {
			for k := 0; k < 3; k++ {
				f.World[j][k] = (o.Model.Positions[i][k] - o.Model.Min[k]) * scale[k]
				f.Normals[j][k] = o.Model.Normals[i][k] / scale[k]
			}
			f.Normals[j] = modelUnit(f.Normals[j])
			f.Screen[j][0], f.Screen[j][1] = project(f.World[j][0], f.World[j][1], f.World[j][2])
			if plan {
				f.Screen[j] = [2]float64{f.World[j][0], f.World[j][1]}
			}
		}
		a, b, c := f.World[0], f.World[1], f.World[2]
		n := modelCross(modelSub(b, a), modelSub(c, a))
		facing := n[0] + n[1] + n[2]
		if plan {
			facing = n[2]
		}
		if math.Abs(facing) < 1e-10 {
			continue
		}
		if facing < 0 {
			if !f.Material.DoubleSided {
				continue
			}
			for i := range f.Normals {
				for k := 0; k < 3; k++ {
					f.Normals[i][k] = -f.Normals[i][k]
				}
			}
		}
		out = append(out, f)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("node model has no camera-facing surfaces")
	}
	return out, nil
}
func modelSub(a, b [3]float64) [3]float64 { return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func modelCross(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
func modelUnit(a [3]float64) [3]float64 {
	l := math.Sqrt(a[0]*a[0] + a[1]*a[1] + a[2]*a[2])
	if l == 0 {
		return a
	}
	return [3]float64{a[0] / l, a[1] / l, a[2] / l}
}
func modelDot(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
