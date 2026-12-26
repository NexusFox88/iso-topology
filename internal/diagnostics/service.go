package diagnostics

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
	"github.com/NexusFox88/iso-topology/internal/typography"
)

// ServiceDefects compares the delivered SVG to the requested service identities.
// This is a structural inspection, not pixel visibility certification.
func ServiceDefects(doc *model.Document, svg string) []ReportDefect {
	if doc == nil || doc.Canvas == nil || doc.Canvas.IconMode == "" || doc.Scene() == nil || doc.Scene().Shape != "composite" {
		return nil
	}
	projection := "iso"
	if doc.Canvas.Projection == "top" {
		projection = "top"
	}
	var defects []ReportDefect
	warn := func(kind, location, msg string) {
		defects = append(defects, ReportDefect{Kind: "service-" + kind, Location: location, Severity: "warning", Message: projection + " view: " + msg})
	}
	type edge struct{ from, to, dash, path, arrow string }
	images := map[string]string{}
	edges := map[int]edge{}
	dec := xml.NewDecoder(strings.NewReader(svgdoc.CompactFontData(svg)))
	type frame struct {
		owner           string
		matrix          [4]float64
		unknown, hidden bool
	}
	stack := []frame{{matrix: [4]float64{1, 0, 0, 1}}}
	projectionErrors := map[string]bool{}
	wantFace := projection == "iso" && doc.Canvas.IconMode == "face"
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			warn("unresolved", "canvas", "cannot inspect SVG: "+err.Error())
			return defects
		}
		switch t := tok.(type) {
		case xml.StartElement:
			f := stack[len(stack)-1]
			var e edge
			var href, key string
			var w, h float64
			for _, a := range t.Attr {
				switch a.Name.Local {
				case "data-part-id":
					f.owner = a.Value
				case "transform":
					m, ok := svgdoc.ApplyLinearTransform(f.matrix, a.Value)
					f.matrix = m
					f.unknown = f.unknown || !ok
				case "display", "opacity", "visibility":
					if a.Value == "none" || a.Value == "0" || a.Value == "hidden" {
						f.hidden = true
					}
				case "href":
					href = a.Value
				case "width":
					w, _ = strconv.ParseFloat(a.Value, 64)
				case "height":
					h, _ = strconv.ParseFloat(a.Value, 64)
				case "data-connector":
					key = a.Value
				case "data-from":
					e.from = a.Value
				case "data-to":
					e.to = a.Value
				case "d":
					e.path = a.Value
				case "stroke-dasharray":
					e.dash = a.Value
				case "marker-end":
					e.arrow = a.Value
				}
			}
			stack = append(stack, f)
			if t.Name.Local == "image" && w > 0 && h > 0 && !f.hidden {
				images[f.owner] = href
				if f.unknown || !matchesServicePlane(f.matrix, wantFace) {
					projectionErrors[f.owner] = true
				}
			}
			if key != "" && t.Name.Local == "path" {
				if i, err := strconv.Atoi(key); err == nil {
					edges[i] = e
				}
			}
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		}
	}
	scene.WalkPartTree(doc.Scene().Parts, func(p *model.CompositePart) {
		if p.Icon == "" || len(p.Parts) > 0 || p.Appearance != nil {
			return
		}
		actual := images[p.ID]
		switch {
		case actual == "":
			warn("icon-missing", p.ID, "no visible-size image attached to this service; check the footprint and icon reference")
		case actual != style.ResolveIcon(p.Icon):
			warn("icon-identity", p.ID, "rendered image differs from the requested service asset")
		case projectionErrors[p.ID]:
			warn("icon-projection", p.ID, "icon axes differ from the requested view. Check the icon mode and parent transform.")
		case !strings.HasPrefix(actual, "data:image/"):
			warn("icon-unresolved", p.ID, "image requires an external resource; embed it for offline use")
		}
	})
	for i, c := range doc.Scene().Connectors {
		if c == nil {
			continue
		}
		e := edges[i]
		loc := fmt.Sprintf("connector[%d]", i)
		if e.path == "" || scene.StackBase(e.from) != model.EdgeEndpointBase(c.From) || scene.StackBase(e.to) != model.EdgeEndpointBase(c.To) {
			warn("connection", loc, "missing connector or incorrect endpoint IDs")
			continue
		}
		if projection == "top" && (c.Arrow == "triangle") != (e.arrow != "") {
			warn("arrow", loc, "arrow differs from authored direction")
		}
		if c.Stroke != nil {
			dash, ok := style.ConnectorDash(c.Stroke.Dash)
			if !ok || (dash == "") != (e.dash == "") || projection == "top" && dash != e.dash {
				warn("dash", loc, "line pattern differs from the authored stroke")
			}
		}
	}
	return defects
}

// ServiceDisplayDefect uses the requested delivery size, not the SVG's natural size.
func ServiceDisplayDefect(d *DisplayReport, projection string) []ReportDefect {
	if d == nil || len(d.Targets) == 0 {
		return nil
	}
	t := d.Targets[len(d.Targets)-1]
	if t.BelowReference == 0 {
		return nil
	}
	if projection == "" {
		projection = "iso"
	}
	location := "canvas"
	if len(t.Smallest) > 0 && t.Smallest[0].ID != "" {
		location = t.Smallest[0].ID
	}
	return []ReportDefect{{Kind: "service-readability", Severity: "warning", Location: location, Message: fmt.Sprintf("%s view at %.0fpx: %d of %d text runs below %.0fpx (minimum %.2fpx). Open the reading views or export at %.0fpx.", projection, t.Width, t.BelowReference, d.MeasuredText, d.ReferenceEmPX, t.MinimumEmPX, d.RecommendedWidth)}}
}

func scopeIssues(scopes []model.Scope, parts map[string]struct{}) []model.Issue {
	var out []model.Issue
	ids := map[string]bool{}
	for i, s := range scopes {
		fail := func(msg string) {
			out = append(out, model.Issue{Severity: model.SeverityError, Path: fmt.Sprintf("canvas.scopes[%d]", i), Message: msg})
		}
		if _, exists := parts[s.ID]; exists || ids[s.ID] || s.ID == "" || strings.TrimSpace(s.Label) == "" || len(s.Members) == 0 {
			fail("provide a unique scope ID, a label and at least one service")
		}
		ids[s.ID] = true
		if s.Color != "" && !s.ValidColor() {
			fail("expected a #RRGGBB color")
		}
		seen := map[string]bool{}
		for _, id := range s.Members {
			if _, ok := parts[id]; !ok || seen[id] || id == s.ID {
				fail(fmt.Sprintf("invalid or repeated member %q", id))
			}
			seen[id] = true
		}
	}
	return out
}

// Compare both axes, allowing the outer viewport to apply a uniform scale.
// A mirrored or independently compressed image fails even if its owner is correct.
func matchesServicePlane(m [4]float64, face bool) bool {
	scale := math.Hypot(m[0], m[1])
	if scale <= 0 || math.IsInf(scale, 0) || math.IsNaN(scale) {
		return false
	}
	want := [4]float64{1, 0, 0, 1}
	if face {
		want = [4]float64{math.Sqrt(3) / 2, .5, -math.Sqrt(3) / 2, .5}
	}
	for i, v := range m {
		if math.IsNaN(v) || math.Abs(v/scale-want[i]) > 0.0001 {
			return false
		}
	}
	return true
}

// ServiceCaptionDefects measures the empty gap between the displayed label
// and its owner's projected envelope, independent of label length and zoom.
// Two em allow the normal placement gap and an adjacent connector lane.
func ServiceCaptionDefects(labels []typography.ScreenLabel, owners []geometry.ScreenRect) []ReportDefect {
	var defects []ReportDefect
	for _, label := range labels {
		if label.PartIndex < 0 || label.PartIndex >= len(owners) {
			continue
		}
		owner, box := owners[label.PartIndex], label.Bounds
		dx := max(0, box.X-owner.X1, owner.X0-box.X-box.Width)
		dy := max(0, box.Y-owner.Y1, owner.Y0-box.Y-box.Height)
		if gap := math.Hypot(dx, dy); gap > max(24, 2*label.FontSize) {
			defects = append(defects, ReportDefect{Kind: "service-label-distance", Severity: "warning", Location: label.PartID, Message: fmt.Sprintf("iso view: label is %.1f SVG units from its service. Leave space around the node or move the adjacent route.", gap)})
		}
	}
	return defects
}
