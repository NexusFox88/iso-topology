package main

import (
	"encoding/xml"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type svgElement struct {
	XMLName  xml.Name
	Attrs    []xml.Attr   `xml:",any,attr"`
	Children []svgElement `xml:",any"`
}

func (e *svgElement) attr(name string) string {
	for _, a := range e.Attrs {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

var localPaintRef = regexp.MustCompile(`url\(#([^\s)]+)\)`)

// Audit the serialized document, independently of renderer route metadata.
// Broken paint-server/clip references can disappear differently across SVG
// implementations, so byte provenance alone is not sufficient acceptance.
func auditSVG(svg string) error {
	var root svgElement
	if err := xml.Unmarshal([]byte(svg), &root); err != nil {
		return fmt.Errorf("invalid SVG: %w", err)
	}
	if root.XMLName.Local != "svg" {
		return fmt.Errorf("missing SVG root")
	}
	var bounds [4]float64
	if n, err := fmt.Sscan(root.attr("viewBox"), &bounds[0], &bounds[1], &bounds[2], &bounds[3]); err != nil || n != 4 {
		return fmt.Errorf("invalid SVG viewBox")
	}
	for _, v := range bounds {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("nonfinite SVG viewBox")
		}
	}
	if bounds[2] <= 0 || bounds[3] <= 0 {
		return fmt.Errorf("empty SVG viewBox")
	}
	ids := map[string]*svgElement{}
	var refs []string
	var backgrounds, grids []*svgElement
	var walk func(*svgElement) error
	walk = func(e *svgElement) error {
		if id := e.attr("id"); id != "" {
			if ids[id] != nil {
				return fmt.Errorf("duplicate SVG id %q", id)
			}
			ids[id] = e
		}
		for _, a := range e.Attrs {
			for _, m := range localPaintRef.FindAllStringSubmatch(a.Value, -1) {
				refs = append(refs, m[1])
			}
			if a.Name.Local == "href" && strings.HasPrefix(a.Value, "#") {
				refs = append(refs, strings.TrimPrefix(a.Value, "#"))
			}
		}
		switch e.attr("data-layer") {
		case "canvas-bg":
			backgrounds = append(backgrounds, e)
		case "canvas-grid":
			grids = append(grids, e)
		}
		for i := range e.Children {
			if err := walk(&e.Children[i]); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(&root); err != nil {
		return err
	}
	for _, ref := range refs {
		if ids[ref] == nil {
			return fmt.Errorf("unresolved SVG reference %q", ref)
		}
	}
	if len(backgrounds) > 1 || len(grids) > 1 {
		return fmt.Errorf("duplicate canvas background layers")
	}
	checkBounds := func(e *svgElement) error {
		for i, key := range []string{"x", "y", "width", "height"} {
			v, err := strconv.ParseFloat(e.attr(key), 64)
			if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v-bounds[i]) > .011 {
				return fmt.Errorf("canvas %s does not cover final viewBox", key)
			}
		}
		return nil
	}
	for _, bg := range backgrounds {
		if err := checkBounds(bg); err != nil {
			return err
		}
		if strings.HasPrefix(bg.attr("fill"), "url(") {
			return fmt.Errorf("canvas ground must not repeat opaque tiles")
		}
		if bg.attr("stroke") != "none" {
			return fmt.Errorf("canvas background inherits stroke")
		}
	}
	for _, grid := range grids {
		ref := localPaintRef.FindStringSubmatch(grid.attr("clip-path"))
		if len(ref) != 2 {
			return fmt.Errorf("canvas grid has no viewport clip")
		}
		clip := ids[ref[1]]
		if clip == nil || clip.XMLName.Local != "clipPath" || len(clip.Children) != 1 || clip.Children[0].XMLName.Local != "rect" {
			return fmt.Errorf("invalid canvas grid clip")
		}
		if err := checkBounds(&clip.Children[0]); err != nil {
			return err
		}
	}
	return nil
}
