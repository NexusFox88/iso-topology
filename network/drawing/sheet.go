// Package drawing renders physical inventory sheets. Geometry is derived from
// rack units and port order, never from a previous view's screen positions.
package drawing

import (
	"fmt"
	"html"
	"strings"
	"unicode/utf8"

	"github.com/NexusFox88/iso-topology/network"
)

// Options selects one cable to trace. Empty Focus produces a neutral view.
type Options struct {
	Focus  string
	Motion bool
}

type sheet struct {
	strings.Builder
	inv     *network.Inventory
	options Options
	devices map[string]network.Device
	focus   network.Cable
	units   int
}

func (s *sheet) write(format string, args ...any) { fmt.Fprintf(&s.Builder, format, args...) }
func (s *sheet) text(x, y, size int, style, content string) {
	s.write(`<text x="%d" y="%d" font-size="%d" class="%s">%s</text>`, x, y, size, style, html.EscapeString(content))
}
func (s *sheet) rect(x, y, w, h int, fill string) {
	s.write(`<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`, x, y, w, h, fill)
}
func (s *sheet) group(id, label string) {
	s.write(`<g data-id="%s"><title>%s</title>`, html.EscapeString(id), html.EscapeString(label))
}
func (s *sheet) end() { s.WriteString("</g>\n") }

func short(str string, limit int) string {
	if utf8.RuneCountInString(str) <= limit {
		return str
	}
	return string([]rune(str)[:limit-1]) + "…"
}

func (s *sheet) begin(width, height int, title string, dark bool) {
	paper, ink, muted, accent := "#fafaf8", "#172533", "#4a6275", "#af3f0a"
	if dark {
		paper, ink, muted, accent = "#0e1623", "#f1f6fa", "#a5bdd2", "#ffad54"
	}
	s.write(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" role="img"><title>%s</title>
 <style>text{font-family:"Helvetica Neue",Arial,sans-serif;fill:%s} .muted{fill:%s} .accent{fill:%s} .heavy{font-weight:700} .mono{font-family:Menlo,Consolas,monospace} .end{text-anchor:end} .middle{text-anchor:middle} .white{fill:#fff} .face{fill:#142b41}
</style>`, width, height, width, height, html.EscapeString(title), ink, muted, accent)
	if s.options.Motion && dark && s.focus.ID != "" {
		s.WriteString(`<style> @media(prefers-reduced-motion:reduce){.trace{animation:none!important}} @keyframes wire{to{stroke-dashoffset:-60}} .trace{animation:wire 1.8s linear infinite}</style>`)
	}
	s.rect(0, 0, width, height, paper)
	s.text(44, 54, 30, "heavy", title)
	if s.focus.ID != "" {
		s.text(width-44, 52, 20, "end mono accent heavy", short(s.focus.ID, 14)+"   "+short(s.focus.A, 25)+"  —  "+short(s.focus.B, 25))
	} else {
		s.text(width-44, 52, 18, "end mono muted", fmt.Sprintf("%d devices  /  %d cables", len(s.inv.Devices), len(s.inv.Cables)))
	}
}
func (s *sheet) selected(d network.Device) bool {
	return d.ID == network.Owner(s.focus.A) || d.ID == network.Owner(s.focus.B)
}

// SVG produces a standalone plan, elevation or isometric SVG. Open the CSV
// alongside a sheet to read unabridged IDs of unusually long interfaces.
func SVG(inv *network.Inventory, view string, options Options) (string, error) {
	if err := inv.Validate(); err != nil {
		return "", err
	}
	s := &sheet{inv: inv, devices: map[string]network.Device{}, options: options}
	for _, r := range inv.Racks {
		s.units = max(s.units, r.Units)
	}
	for _, d := range inv.Devices {
		s.devices[d.ID] = d
	}
	for _, c := range inv.Cables {
		if c.ID == options.Focus {
			s.focus = c
		}
	}
	if options.Focus != "" && s.focus.ID == "" {
		return "", fmt.Errorf("unknown cable %q", options.Focus)
	}
	switch view {
	case "plan":
		s.plan()
	case "elevation":
		s.elevation()
	case "iso":
		s.iso()
	default:
		return "", fmt.Errorf("view must be plan, elevation or iso")
	}
	s.WriteString("</svg>")
	return s.String(), nil
}
