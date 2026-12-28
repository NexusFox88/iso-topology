package diagnostics

import (
	"math"
	"sort"

	"github.com/NexusFox88/iso-topology/internal/svgdoc"
)

// DisplayReport assesses transformed font em sizes at final display widths.
// A complete measurement is not a legibility certificate: glyph ink, contrast,
// occlusion and device/font rasterization require their separate checks.
type DisplayReport struct {
	Status           string          `json:"status"`
	Scope            string          `json:"scope"`
	Reason           string          `json:"reason,omitempty"`
	SVGHeight        float64         `json:"svg_height,omitempty"`
	AspectRatio      float64         `json:"aspect_ratio,omitempty"`
	SVGWidth         float64         `json:"svg_width,omitempty"`
	ReferenceEmPX    float64         `json:"reference_em_px"`
	MeasuredText     int             `json:"measured_text"`
	UnmeasuredText   int             `json:"unmeasured_text"`
	RecommendedWidth float64         `json:"recommended_width,omitempty"`
	Targets          []DisplayTarget `json:"targets,omitempty"`
}
type DisplayTarget struct {
	Width          float64       `json:"width"`
	MinimumEmPX    float64       `json:"minimum_em_px"`
	BelowReference int           `json:"below_reference"`
	Smallest       []DisplayText `json:"smallest,omitempty"`
}
type DisplayText struct {
	ID            string  `json:"id,omitempty"`
	Text          string  `json:"text"`
	ProjectedEmPX float64 `json:"projected_em_px"`
}

// DefaultDisplayWidth is the final target of the standard readability report.
const DefaultDisplayWidth = 960

// ObserveDisplayReadability uses the actual submitted SVG, including viewport
// padding/aspect changes, nested transforms, body rows and connector labels.
// It never modifies the source, scene or SVG. The 12 px reference is a design
// target for the compressed em axis, not a normative accessibility threshold.
func ObserveDisplayReadability(svg string, widths ...float64) *DisplayReport {
	if svg == "" {
		return nil
	}
	out := &DisplayReport{Status: "complete", Scope: "submitted font em after SVG transforms and display-width scaling; excludes glyph ink, contrast, clipping and font fallback", ReferenceEmPX: 12}
	observed, err := svgdoc.InspectTypographyScale(svg)
	if err != nil {
		out.Status = "unsupported"
		out.Reason = err.Error()
		return out
	}
	out.SVGWidth = observed.Width
	out.SVGHeight = observed.Height
	if observed.Height > 0 {
		out.AspectRatio = roundDisplay(observed.Width / observed.Height)
	}
	out.MeasuredText = len(observed.Text)
	out.UnmeasuredText = observed.Unmeasured
	if observed.Unmeasured > 0 {
		out.Status = "partial"
		out.Reason = "some text uses unsupported sizing, nested spans or transforms"
	}
	if len(observed.Text) == 0 {
		if observed.Unmeasured == 0 {
			out.Status = "empty"
		}
		return out
	}
	min := math.Inf(1)
	for _, text := range observed.Text {
		min = math.Min(min, text.ProjectedEm)
	}
	out.RecommendedWidth = math.Ceil(observed.Width * out.ReferenceEmPX / min)
	if math.IsInf(out.RecommendedWidth, 0) || math.IsNaN(out.RecommendedWidth) {
		out.RecommendedWidth = 0
		out.Status, out.Reason = "partial", "display scale exceeds finite numeric range"
	}
	if len(widths) == 0 {
		widths = []float64{576, DefaultDisplayWidth}
	}
	for _, width := range widths {
		if width <= 0 || math.IsNaN(width) || math.IsInf(width, 0) {
			continue
		}
		minimum := min * (width / observed.Width)
		if math.IsNaN(minimum) || math.IsInf(minimum, 0) {
			out.Status, out.Reason = "partial", "display scale exceeds finite numeric range"
			continue
		}
		target := DisplayTarget{Width: width, MinimumEmPX: roundDisplay(minimum)}
		for _, text := range observed.Text {
			size := text.ProjectedEm * (width / observed.Width)
			if math.IsInf(size, 0) || math.IsNaN(size) {
				out.Status, out.Reason = "partial", "display scale exceeds finite numeric range"
				continue
			}
			if size < out.ReferenceEmPX {
				target.BelowReference++
			}
			target.Smallest = append(target.Smallest, DisplayText{ID: text.ID, Text: text.Text, ProjectedEmPX: roundDisplay(size)})
		}
		// Keep a bounded, stable list of the worst lines, not a duplicate of the SVG.
		sort.SliceStable(target.Smallest, func(i, j int) bool { return target.Smallest[i].ProjectedEmPX < target.Smallest[j].ProjectedEmPX })
		if len(target.Smallest) > 8 {
			target.Smallest = target.Smallest[:8]
		}
		out.Targets = append(out.Targets, target)
	}
	return out
}
func roundDisplay(v float64) float64 {
	if math.Abs(v) > math.MaxFloat64/100 {
		return v
	}
	return math.Round(v*100) / 100
}
