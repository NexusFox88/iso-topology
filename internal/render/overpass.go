package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
)

// A bridge is paint on a continuous upper wire. It never cuts the path
// followed by hit testing, motion or the editable route.
type bridgeWire struct {
	index, layer int
	width        float64
	points       [][2]float64
}

// Identify the actual pair of submitted segments, not just two node IDs.
func bridgeTag(below, above, lowerSegment, upperSegment int, x, y float64) string {
	return fmt.Sprintf(`<path data-overpass="%d:%d/%d:%d@%.2f,%.2f"`, below, lowerSegment, above, upperSegment, x, y)
}

func HasOverpass(svg string, below, above, lowerSegment, upperSegment int, x, y float64) bool {
	return strings.Contains(svg, bridgeTag(below, above, lowerSegment, upperSegment, x, y))
}

func (wire bridgeWire) separate(sb *strings.Builder, prior []bridgeWire, background string, unitsPerPixel float64) {
	if background == "" || background == "transparent" || background == "none" {
		return
	}
	for _, other := range prior {
		if other.layer > wire.layer {
			continue
		}
		for j, b := range wire.points[1:] {
			a := wire.points[j]
			for k, d := range other.points[1:] {
				c := other.points[k]
				// Stay clear of elbows, junctions and both arrowheads.
				span := max(5, 3.6*unitsPerPixel, wire.width*1.65, other.width*1.65)
				x, y, t, u, ok := geometry.InteriorContact(a, b, c, d, span*1.25)
				if !ok {
					continue
				}
				dx, dy := b[0]-a[0], b[1]-a[1]
				l, m := math.Hypot(dx, dy), math.Hypot(d[0]-c[0], d[1]-c[1])
				if math.Abs(dx*(d[1]-c[1])-dy*(d[0]-c[0])) < .68*l*m ||
					(j+2 == len(wire.points) && (1-t)*l < 3*span) ||
					(k+2 == len(other.points) && (1-u)*m < 3*span) {
					continue
				}
				dx, dy = dx*span/l, dy*span/l
				fmt.Fprintf(sb, `%s pointer-events="none" d="M%.2f,%.2f L%.2f,%.2f" stroke="%s" stroke-width="%.2f" stroke-linecap="round" fill="none"/>`,
					bridgeTag(other.index, wire.index, k, j, x, y), x-dx, y-dy, x+dx, y+dy, svgdoc.EscAttr(background), wire.width+span*1.35)
			}
		}
	}
}
