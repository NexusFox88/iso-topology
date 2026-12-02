package main

import (
	"strings"
	"testing"
)

const auditedSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="-10 -20 200 100"><rect data-layer="canvas-bg" x="-10" y="-20" width="200" height="100" fill="white" stroke="none"/><g data-layer="canvas-grid" clip-path="url(#ground-clip)"><defs><clipPath id="ground-clip"><rect x="-10" y="-20" width="200" height="100"/></clipPath></defs><path d="M -10,0 L 190,100" stroke="gray"/></g></svg>`

func TestSVGAuditRejectsViewerDependentFailures(t *testing.T) {
	if err := auditSVG(auditedSVG); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"missing clip":         strings.Replace(auditedSVG, `url(#ground-clip)`, `url(#missing)`, 1),
		"duplicate definition": strings.Replace(auditedSVG, `</defs>`, `<clipPath id="ground-clip"/></defs>`, 1),
		"ground cropped":       strings.Replace(auditedSVG, `width="200"`, `width="190"`, 1),
		"grid cropped":         strings.Replace(auditedSVG, `id="ground-clip"><rect x="-10"`, `id="ground-clip"><rect x="0"`, 1),
		"opaque tile ground":   strings.Replace(auditedSVG, `fill="white"`, `fill="url(#ground-clip)"`, 1),
		"inherited border":     strings.Replace(auditedSVG, `stroke="none"`, `stroke="black"`, 1),
		"nonfinite viewBox":    strings.Replace(auditedSVG, `200 100`, `NaN 100`, 1),
		"broken XML":           strings.Replace(auditedSVG, `</g>`, `</path>`, 1),
	}
	for name, svg := range cases {
		t.Run(name, func(t *testing.T) {
			if auditSVG(svg) == nil {
				t.Fatal("accepted broken SVG")
			}
		})
	}
}
