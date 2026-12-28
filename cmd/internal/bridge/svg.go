package bridge

import (
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/provider"
	"github.com/NexusFox88/iso-topology/textmetrics"
)

// Restrict generated SVG to passive images. Hosts must also display it as
// an image, never insert it as HTML in the host's origin.
var fragment = regexp.MustCompile(`(?i)url\(\s*['"]?#[A-Za-z0-9_.:-]+['"]?\s*\)`)

func checkSVG(svg string) error {
	// Only skip exact engine-supplied CSS, never a user-supplied font marker.
	for _, font := range textmetrics.FontsInSVG(svg) {
		svg = strings.ReplaceAll(svg, font.CSS(), "")
	}
	d := xml.NewDecoder(strings.NewReader(svg))
	for {
		t, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("Invalid SVG: %w", err)
		}
		switch el := t.(type) {
		case xml.Directive, xml.ProcInst:
			return fmt.Errorf("SVG directives are disabled")
		case xml.StartElement:
			switch strings.ToLower(el.Name.Local) {
			case "script", "foreignobject", "style", "iframe", "object", "embed", "set", "animate", "animatetransform", "animatemotion":
				return fmt.Errorf("Active SVG elements are disabled")
			}
			for _, a := range el.Attr {
				k := strings.ToLower(a.Name.Local)
				v := strings.TrimSpace(a.Value)
				if k == "href" && el.Name.Local == "image" && strings.HasPrefix(v, "data:image/") {
					if err := provider.ValidateEmbedded(v); err != nil {
						return fmt.Errorf("Invalid embedded image: %w", err)
					}
					continue
				}
				if strings.HasPrefix(k, "on") || k == "base" || ((k == "href" || k == "src") && !strings.HasPrefix(v, "#")) {
					return fmt.Errorf("Only local SVG fragments are supported (%s)", k)
				}
				if k == "style" || k == "fill" || k == "stroke" || k == "filter" || k == "mask" || k == "clip-path" || strings.HasPrefix(k, "marker") {
					rest := strings.ToLower(fragment.ReplaceAllString(v, ""))
					if strings.Contains(rest, "url") || strings.ContainsAny(rest, "@\\") || strings.Contains(rest, "/*") {
						return fmt.Errorf("External style references are disabled")
					}
				}
			}
		}
	}
}
