package diagnostics

import (
	"fmt"
	"math"
	"strings"
)

// These are design observations, not automatic permission to rewrite source.
// Keep thresholds and language separate from structural collision failures.
func ContentCompositionDefects(observations []ContentFitObservation) []ReportDefect {
	var out []ReportDefect
	for _, o := range observations {
		c := o.Composition
		if c == nil {
			continue
		}
		emit := func(kind, message string) {
			out = append(out, ReportDefect{Kind: kind, Severity: "warning", Location: o.Path, Message: message})
		}
		if c.WordBreaks > 0 {
			emit("content-word-break", fmt.Sprintf("title on %q splits %d short words across lines; a wider node may help if routing and explicit constraints allow it", o.PartID, c.WordBreaks))
		}
		if c.MissingLines > 0 {
			emit("content-missing", fmt.Sprintf("structured content on %q has fewer rendered text lines than authored lines; inspect unsupported shape content or clipping before delivery", o.PartID))
		}
		if c.AuthoredLines > 0 && c.ExtraLines >= 3 && c.RenderedLines >= 2*c.AuthoredLines {
			emit("content-fragmentation", fmt.Sprintf("structured content on %q wraps %d authored lines into %d rendered lines; use a wider information panel or a larger display, preserving every row", o.PartID, c.AuthoredLines, c.RenderedLines))
		}
		if c.BodyAspect > 1.4 {
			emit("content-tower", fmt.Sprintf("structured body on %q is %.2f times as tall as its reading face is wide; inspect panel layout before increasing height", o.PartID, c.BodyAspect))
		}
	}
	// Compare only sibling information nodes with similar payload counts. This
	// is a located preference: authored emphasis may be deliberate.
	for i, a := range observations {
		ac := a.Composition
		if ac == nil || ac.Layout == "label" || ac.ProjectedArea <= 0 || ac.AuthoredLines == 0 {
			continue
		}
		parent := func(path string) string {
			j := strings.LastIndex(path, ".parts[")
			if j < 0 {
				return path
			}
			return path[:j]
		}
		for _, b := range observations[i+1:] {
			bc := b.Composition
			if bc == nil || bc.Layout == "label" || bc.ProjectedArea <= 0 || bc.Shape != ac.Shape || parent(a.Path) != parent(b.Path) || math.Abs(float64(ac.AuthoredLines-bc.AuthoredLines)) > 1 {
				continue
			}
			ratio := math.Max(ac.ProjectedArea/bc.ProjectedArea, bc.ProjectedArea/ac.ProjectedArea)
			if ratio > 4 {
				out = append(out, ReportDefect{Kind: "content-weight", Severity: "warning", Location: a.Path, Message: fmt.Sprintf("Sibling information nodes %q and %q have similar line counts but estimated projected areas differ by %.1fx; check whether this emphasis is intentional", a.PartID, b.PartID, ratio)})
			}
		}
	}
	return out
}
