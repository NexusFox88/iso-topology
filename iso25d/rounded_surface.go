package iso25d

import (
	"fmt"
	"strings"
)

// Keep material edge layers identical across the rounded top and split walls.
// These decorate the face; they do not replace its physical silhouette.
func writeRoundedSurfaceStrokes(sb *strings.Builder, name, path string, surface *FaceSurface) {
	if surface == nil {
		return
	}
	for i, l := range surface.Strokes {
		if l.Width <= 0 || l.Color == "" {
			continue
		}
		extra := ""
		if l.Dash != "" {
			extra += fmt.Sprintf(` stroke-dasharray="%s"`, escapeAttr(l.Dash))
		}
		if l.Opacity > 0 && l.Opacity < 1 {
			extra += fmt.Sprintf(` stroke-opacity="%.3f"`, l.Opacity)
		}
		fmt.Fprintf(sb, `<path data-face="%s-stroke%d" d="%s" fill="none" stroke="%s" stroke-width="%.2f" stroke-linejoin="round"%s/>`,
			name, i, path, escapeAttr(l.Color), l.Width, extra)
	}
}
