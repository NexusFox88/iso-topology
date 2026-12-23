package style

import (
	"testing"

	"github.com/NexusFox88/iso-topology/internal/geometry"
)

func TestCloudPlanIconRounding(t *testing.T) {
	// The ALB caption in alibaba-zones leaves 58.95px for its icon.
	// Rounding the caption height before subtraction moves x by 0.01px
	// in the exported SVG on platforms without implicit fusion.
	size, reserve := PlanIcon(geometry.PlanRect{
		ServiceIcon: "cloud://alibaba@1/alb", Label: "负载均衡", W: 135, D: 136, FontSize: 23,
	})
	if size != 58.95 || reserve != 64.95 {
		t.Fatalf("icon %.18f, reservation %.18f", size, reserve)
	}
}
