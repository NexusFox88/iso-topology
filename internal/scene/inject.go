package scene

import (
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/iso25d"
)

// PartsScreenOrigin returns the (tx, ty) translation that maps world-projected
// coords into the composite's screen space. It derives from the SAME
// iso25d.ProjectedBounds that RenderComposite uses, so the overlay layers
// (connectors, screen labels, annotations) can never drift from the parts.
func PartsScreenOrigin(infos []PartInfo) (tx, ty float64) {
	boxes := make([][6]float64, len(infos))
	for i, p := range infos {
		boxes[i] = [6]float64{p.OffWX, p.OffWY, p.OffWZ, p.W, p.D, p.H}
	}
	minX, minY, _, _ := iso25d.ProjectedBounds(boxes)
	const pad = 12.0
	return -minX + pad, -minY + pad
}

// PrismSidesFor resolves the side count for a prism-family shape:
// named variants carry their count in the NAME; bare "prism" reads
// geom.sides. Returning 0 means "not a prism".
func PrismSidesFor(shape string, geomSides int) int {
	switch shape {
	case "diamond":
		return 4
	case "triprism":
		return 3
	case "hexprism":
		return 6
	case "octprism":
		return 8
	case "prism":
		if geomSides >= 3 {
			if geomSides > model.MaxPrismSides {
				return model.MaxPrismSides // cap: a huge side count is a render-time DoS
			}
			return geomSides
		}
		return 6
	}
	return 0
}
