package iso25d

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"github.com/NexusFox88/iso-topology/meshasset"
	"image"
	"image/color"
	"image/png"
	"math"
)

// RenderModel renders real geometry at the diagram's orthographic camera. The
// SVG contains a lossless raster surface; labels/connectors remain independent
// vector elements in the scene. This is intentionally not advertised as a fully
// vector mesh export. No external executable or GPU is needed, including WASM.
func RenderModel(o ConvertOpts) (string, error) { return renderModel(o, false) }

// RenderModelPlan projects the same model from above; it never substitutes a box.
func RenderModelPlan(o ConvertOpts) (string, error) { return renderModel(o, true) }

func renderModel(o ConvertOpts, plan bool) (string, error) {
	if !o.Model.IsNativeAssembly() {
		return renderModelUncached(o, plan)
	}
	// The cache key includes actual geometry, not a caller-controlled asset hash.
	// Concurrent misses may compute twice; immutable strings are published only
	// after successful rendering and failures never replace earlier artifacts.
	key, err := nativeRasterKey(o, plan)
	if err != nil {
		return "", err
	}
	if svg, ok := nativeRasters.get(key); ok {
		return svg, nil
	}
	svg, err := renderModelUncached(o, plan)
	if err == nil {
		nativeRasters.put(key, svg)
	}
	return svg, err
}

func renderModelUncached(o ConvertOpts, plan bool) (string, error) {
	surfaces, err := modelSurfaces(o, plan)
	if err != nil {
		return "", err
	}
	w, d, h := modelDimensions(o)
	m := o.Margin
	if m <= 0 {
		m = 24
	}
	width, height := (w+d)*cos30+2*m, (w+d)*sin30+h+2*m
	originX, originY := d*cos30+m, h+m
	if plan {
		width, height = w+2*m, d+2*m
		originX, originY = m, m
	}
	// Limit both memory and fragment work. Two samples per logical pixel give
	// small node silhouettes clean edges without disproportionate SVG size.
	scale := math.Min(2, 1024/math.Max(width, height))
	px, py := max(1, int(math.Ceil(width*scale))), max(1, int(math.Ceil(height*scale)))
	img := image.NewNRGBA(image.Rect(0, 0, px, py))
	depth := make([]float64, px*py)
	for i := range depth {
		depth[i] = math.Inf(-1)
	}
	work := 16000000
	light := modelUnit([3]float64{-.4, .8, 1.5})
	view := modelUnit([3]float64{1, 1, 1})
	if plan {
		view = [3]float64{0, 0, 1}
	}
	half := modelUnit([3]float64{light[0] + view[0], light[1] + view[1], light[2] + view[2]})
	shadow, shadowErr := newAssemblyShadow(o, light)
	if shadowErr != nil {
		return "", shadowErr
	}
	for _, f := range surfaces {
		var p [3][2]float64
		var z [3]float64
		for i := 0; i < 3; i++ {
			p[i] = [2]float64{(f.Screen[i][0] + originX) * scale, (f.Screen[i][1] + originY) * scale}
			z[i] = f.World[i][0] + f.World[i][1] + f.World[i][2]
			if plan {
				z[i] = f.World[i][2]
			}
		}
		area := modelEdge(p[0], p[1], p[2])
		if math.Abs(area) < 1e-10 {
			continue
		}
		minX, maxX := px, 0
		minY, maxY := py, 0
		for _, p := range p {
			minX = min(minX, int(math.Floor(p[0])))
			maxX = max(maxX, int(math.Ceil(p[0])))
			minY = min(minY, int(math.Floor(p[1])))
			maxY = max(maxY, int(math.Ceil(p[1])))
		}
		minX, maxX = max(0, minX), min(px-1, maxX)
		minY, maxY = max(0, minY), min(py-1, maxY)
		work -= (maxX - minX + 1) * (maxY - minY + 1)
		if work < 0 {
			return "", fmt.Errorf("node model exceeds render work budget")
		}
		// Flat faces revisit a small set of exactly equal normalized normals.
		// Cache exact floating-point keys only: no quantization or material
		// approximation. Smooth faces keep the ordinary per-pixel calculation.
		flat := f.Normals[0] == f.Normals[1] && f.Normals[1] == f.Normals[2]
		var normals [8][3]float64
		var colors [8]color.NRGBA
		count, next := 0, 0
		for y := minY; y <= maxY; y++ {
			for x := minX; x <= maxX; x++ {
				q := [2]float64{float64(x) + .5, float64(y) + .5}
				a := modelEdge(p[1], p[2], q) / area
				b := modelEdge(p[2], p[0], q) / area
				c := 1 - a - b
				if a < -1e-9 || b < -1e-9 || c < -1e-9 {
					continue
				}
				dz := a*z[0] + b*z[1] + c*z[2]
				index := y*px + x
				epsilon := 0.0
				if o.Model.IsNativeAssembly() {
					epsilon = 1e-8 * math.Max(w, math.Max(d, h))
				}
				if (epsilon == 0 && dz <= depth[index]) || (epsilon > 0 && dz < depth[index]-epsilon) {
					continue
				}
				depth[index] = dz
				n := modelUnit([3]float64{a*f.Normals[0][0] + b*f.Normals[1][0] + c*f.Normals[2][0], a*f.Normals[0][1] + b*f.Normals[1][1] + c*f.Normals[2][1], a*f.Normals[0][2] + b*f.Normals[1][2] + c*f.Normals[2][2]})
				var rgba color.NRGBA
				found := false
				if flat {
					for i := 0; i < count; i++ {
						if normals[i] == n {
							rgba, found = colors[i], true
							break
						}
					}
				}
				if !found {
					rgba = modelShadeHighlights(n, light, half, f.Material, !o.Model.IsNativeAssembly() || o.Model.AssemblyHighlightsEnabled())
					if flat {
						normals[next], colors[next] = n, rgba
						next = (next + 1) % len(normals)
						count = min(len(normals), count+1)
					}
				}
				if shadow != nil {
					point := [3]float64{}
					for axis := range point {
						point[axis] = a*f.World[0][axis] + b*f.World[1][axis] + c*f.World[2][axis]
					}
					shade := shadow.visibility(point, n)
					if shade < 1 {
						rgba = shadeModelShadow(rgba, shade)
					}
				}
				img.SetNRGBA(x, y, rgba)
			}
		}
	}
	// Downsample premultiplied color so silhouettes never pick up dark fringes
	// from the transparent background. Store unassociated PNG colors afterwards.
	out := img
	if scale > 1 {
		out = image.NewNRGBA(image.Rect(0, 0, (px+1)/2, (py+1)/2))
		for y := 0; y < out.Bounds().Dy(); y++ {
			for x := 0; x < out.Bounds().Dx(); x++ {
				var r, g, b, a, n int
				for oy := 0; oy < 2; oy++ {
					for ox := 0; ox < 2; ox++ {
						sx, sy := 2*x+ox, 2*y+oy
						if sx >= px || sy >= py {
							continue
						}
						v := img.NRGBAAt(sx, sy)
						r += int(v.R) * int(v.A)
						g += int(v.G) * int(v.A)
						b += int(v.B) * int(v.A)
						a += int(v.A)
						n++
					}
				}
				if a > 0 {
					out.SetNRGBA(x, y, color.NRGBA{uint8(r / a), uint8(g / a), uint8(b / a), uint8(a / n)})
				}
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return "", err
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.4f %.4f" width="%.4f" height="%.4f"><image x="0" y="0" width="%.4f" height="%.4f" href="data:image/png;base64,%s"/></svg>`, width, height, width, height, width, height, base64.StdEncoding.EncodeToString(buf.Bytes())), nil
}
func modelEdge(a, b, p [2]float64) float64 { return (b[0]-a[0])*(p[1]-a[1]) - (b[1]-a[1])*(p[0]-a[0]) }
func modelSRGB(v float64) uint8 {
	v = math.Max(0, math.Min(1, v))
	if v <= .0031308 {
		v *= 12.92
	} else {
		v = 1.055*math.Pow(v, 1/2.4) - .055
	}
	return uint8(math.Round(255 * v))
}

// modelShade retains the same linear-light material calculation for flat and
// smooth surfaces; renderModel only memoizes identical inputs within a face.
func modelShade(n, light, half [3]float64, material meshasset.Material) color.NRGBA {
	return modelShadeHighlights(n, light, half, material, true)
}

func modelShadeHighlights(n, light, half [3]float64, material meshasset.Material, highlights bool) color.NRGBA {
	// Broad studio key and hemisphere fill in linear light. Metallic and
	// roughness modulate a restrained highlight, not a fake outline/glow.
	diffuse := .42 + .48*math.Max(0, modelDot(n, light)) + .10*math.Max(0, n[2])
	rough := math.Max(.12, material.Roughness)
	spec := math.Pow(math.Max(0, modelDot(n, half)), 2/(rough*rough)) * (.08 + .35*material.Metallic)
	if !highlights {
		spec = 0
	}
	rgba := color.NRGBA{A: 255}
	channels := []*uint8{&rgba.R, &rgba.G, &rgba.B}
	for k, ch := range channels {
		base := material.BaseColor[k]
		*ch = modelSRGB(base*diffuse + spec*(1-material.Metallic+base*material.Metallic) + material.Emissive[k])
	}
	return rgba
}
