package iso25d

import "sync"

var nativeBodies struct {
	sync.Mutex
	entries []nativeBodyEntry
}

type nativeBodyEntry struct {
	key  [32]byte
	body ProjectedBody
}

func cloneModelBody(b ProjectedBody) ProjectedBody {
	out := b
	out.Polygons = make([][][2]float64, len(b.Polygons))
	for i, p := range b.Polygons {
		out.Polygons[i] = append([][2]float64(nil), p...)
	}
	out.SurfaceTriangles = append([][3][3]float64(nil), b.SurfaceTriangles...)
	if b.TopAnchor != nil {
		a := *b.TopAnchor
		out.TopAnchor = &a
	}
	return out
}
func modelProjectedBody(o ConvertOpts) ProjectedBody {
	if !o.Model.IsNativeAssembly() {
		return modelProjectedBodyUncached(o)
	}
	key, err := nativeRasterKey(o, false)
	if err != nil {
		return modelProjectedBodyUncached(o)
	}
	nativeBodies.Lock()
	for i, e := range nativeBodies.entries {
		if e.key == key {
			copy(nativeBodies.entries[1:i+1], nativeBodies.entries[:i])
			nativeBodies.entries[0] = e
			nativeBodies.Unlock()
			return cloneModelBody(e.body)
		}
	}
	nativeBodies.Unlock()
	body := modelProjectedBodyUncached(o)
	// Bound storage as well as entry count; giant declarations remain uncached.
	if len(body.SurfaceTriangles) > 4096 || len(body.Polygons) == 0 {
		return body
	}
	nativeBodies.Lock()
	nativeBodies.entries = append([]nativeBodyEntry{{key, cloneModelBody(body)}}, nativeBodies.entries...)
	if len(nativeBodies.entries) > 32 {
		nativeBodies.entries = nativeBodies.entries[:32]
	}
	nativeBodies.Unlock()
	return body
}
