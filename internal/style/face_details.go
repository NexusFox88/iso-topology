package style

import (
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// FlattenFaceDetails is shared by rendering and validation, keeping the
// normalized component contract at the SVG primitive boundary.
func FlattenFaceDetails(details []model.FaceDetail) []iso25d.FaceDetail {
	var out []iso25d.FaceDetail
	for _, d := range details {
		out = append(out, iso25d.FaceDetail{Kind: d.Kind, RadiusLimit: d.RadiusLimit, MinSpacing: d.MinSpacing, X: d.X, Y: d.Y, W: d.W, H: d.H,
			Fill: d.Fill, Stroke: d.Stroke, StrokeWidth: d.StrokeWidth, Radius: d.Radius, Count: d.Count})
	}
	return out
}
