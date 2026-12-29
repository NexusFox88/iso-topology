// Package drawreview reads the flat, uncompressed mxGraph subset. Unsupported
// structures must never disappear silently from the reviewed topology.
package drawreview

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

const MaxBytes = 8 << 20

type node struct {
	X, Y, Width, Height  float64
	Parent, Label, Style string
}
type link struct {
	From string `json:"from"`
	To   string `json:"to"`
}
type graph struct {
	nodes map[string]node
	edges map[link][]string
	layer string
}

func attrs(e xml.StartElement) (map[string]string, error) {
	a := map[string]string{}
	for _, v := range e.Attr {
		if _, ok := a[v.Name.Local]; ok || v.Name.Space != "" {
			return nil, fmt.Errorf("duplicate or namespaced attribute")
		}
		a[v.Name.Local] = v.Value
	}
	return a, nil
}

func parse(data []byte) (graph, error) {
	g := graph{nodes: map[string]node{}, edges: map[link][]string{}}
	if len(data) > MaxBytes {
		return g, fmt.Errorf("file exceeds 8 MiB")
	}
	d := xml.NewDecoder(bytes.NewReader(data))
	var stack []string
	var cell, geom map[string]string
	seen := map[string]bool{}
	var root string
	var parents []string
	var layerParent string
	once := map[string]bool{}
	for {
		token, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return g, err
		}
		switch t := token.(type) {
		case xml.CharData:
			if len(bytes.TrimSpace(t)) != 0 {
				return g, fmt.Errorf("compressed or embedded data: save one uncompressed page")
			}
		case xml.Directive:
			return g, fmt.Errorf("XML declarations other than the header are unsupported")
		case xml.StartElement:
			n := t.Name.Local
			if t.Name.Space != "" || len(stack) > 5 {
				return g, fmt.Errorf("unsupported XML structure")
			}
			stack = append(stack, n)
			path := strings.Join(stack, "/")
			a, err := attrs(t)
			if err != nil {
				return g, err
			}
			switch path {
			case "mxfile", "mxfile/diagram", "mxfile/diagram/mxGraphModel", "mxfile/diagram/mxGraphModel/root":
				if once[path] {
					return g, fmt.Errorf("expected a single page and graph")
				}
				once[path] = true
			case "mxfile/diagram/mxGraphModel/root/mxCell":
				id := a["id"]
				if id == "" || seen[id] || len(seen) >= 10000 {
					return g, fmt.Errorf("missing or duplicate cell ID, or over 10000 cells")
				}
				seen[id] = true
				cell = a
				geom = nil
				if a["visible"] == "0" || a["collapsed"] == "1" {
					return g, fmt.Errorf("hidden or collapsed cells unsupported")
				}
			case "mxfile/diagram/mxGraphModel/root/mxCell/mxGeometry":
				if geom != nil || a["as"] != "geometry" {
					return g, fmt.Errorf("invalid geometry")
				}
				geom = a
			default:
				return g, fmt.Errorf("unsupported element %q (groups, waypoints and wrappers are not reviewed)", n)
			}
		case xml.EndElement:
			stack = stack[:len(stack)-1]
			if t.Name.Local != "mxCell" {
				continue
			}
			id, parent := cell["id"], cell["parent"]
			switch {
			case cell["vertex"] == "1" && cell["edge"] == "":
				if geom == nil || geom["relative"] == "1" || strings.Contains(strings.ToLower(cell["style"]), "rotation=") {
					return g, fmt.Errorf("absolute, unrotated node geometry required at %q", id)
				}
				v := node{Parent: parent, Label: cell["value"], Style: cell["style"]}
				for name, dest := range map[string]*float64{"x": &v.X, "y": &v.Y, "width": &v.Width, "height": &v.Height} {
					raw, ok := geom[name]
					if !ok {
						continue
					}
					x, err := strconv.ParseFloat(raw, 64)
					if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
						return g, fmt.Errorf("invalid geometry at %q", id)
					}
					*dest = x
				}
				if v.Width <= 0 || v.Height <= 0 {
					return g, fmt.Errorf("missing or invalid node dimensions at %q", id)
				}
				g.nodes[id] = v
				parents = append(parents, parent)
			case cell["edge"] == "1" && cell["vertex"] == "":
				l := link{cell["source"], cell["target"]}
				g.edges[l] = append(g.edges[l], id)
				parents = append(parents, parent)
			case cell["vertex"] == "" && cell["edge"] == "" && geom == nil && cell["source"] == "" && cell["target"] == "":
				if parent == "" {
					if root != "" {
						return g, fmt.Errorf("multiple roots")
					}
					root = id
				} else {
					if g.layer != "" {
						return g, fmt.Errorf("multiple layers")
					}
					g.layer = id
					layerParent = parent
				}
			default:
				return g, fmt.Errorf("unsupported cell %q", id)
			}
		}
	}
	if root == "" || root != layerParent || g.layer == "" || len(g.nodes) == 0 {
		return g, fmt.Errorf("missing layer or nodes")
	}
	for l := range g.edges {
		if g.nodes[l.From].Parent == "" || g.nodes[l.To].Parent == "" {
			return g, fmt.Errorf("dangling connector %q → %q", l.From, l.To)
		}
	}
	for id, v := range g.nodes {
		if v.Parent != g.layer {
			return g, fmt.Errorf("nested node %q", id)
		}
	}
	for _, p := range parents {
		if p != g.layer {
			return g, fmt.Errorf("unsupported parent %q", p)
		}
	}
	return g, nil
}
