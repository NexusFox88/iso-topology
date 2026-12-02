package render

import (
	"fmt"
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
)

func SpatialClipMarkup(id string, polys geometry.ScreenRegion, origin [2]float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<clipPath id="%s" clipPathUnits="userSpaceOnUse">`, id)
	// One nonzero path computes the union before antialiasing. Separate
	// polygon clip children leave seams along shared subdivision boundaries.
	b.WriteString(`<path clip-rule="nonzero" d="`)
	for _, poly := range polys {
		for i, p := range poly {
			if i == 0 {
				b.WriteByte('M')
			} else {
				b.WriteByte('L')
			}
			fmt.Fprintf(&b, "%.5f,%.5f", p[0]+origin[0], p[1]+origin[1])
		}
		b.WriteByte('Z')
	}
	b.WriteString(`"/>`)
	b.WriteString(`</clipPath>`)
	return b.String()
}
