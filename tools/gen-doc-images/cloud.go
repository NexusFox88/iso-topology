package main

import (
	"context"
	"path/filepath"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
)

const cloudPaper = "#101B24"

// Load each view independently. A presentation palette must never enter the
// downloadable project or affect the other projection's layout.
func (e Example) document() (*iso.Document, error) {
	format, data := strings.TrimPrefix(filepath.Ext(e.Source), "."), read(e.Source)
	// The embedded source in the portable Studio project is
	// the single input for the gallery image, including offline icon assets.
	if strings.HasSuffix(e.Source, ".isotopo.json") {
		project, err := iso.ParseDesignProject(data)
		if err != nil {
			return nil, err
		}
		format, data = project.Format, []byte(project.Source)
	}
	d, err := iso.LoadInput(context.Background(), format, data, iso.LayoutDagre)
	if err != nil || (!e.dark && !e.plan) || d.Scene() == nil {
		return d, err
	}
	if d.Canvas == nil {
		d.Canvas = &iso.Canvas{}
	}
	if e.plan {
		d.Canvas.Projection = "top"
		return d, nil
	}
	d.Canvas.Background = cloudPaper
	for i := range d.Canvas.Scopes {
		d.Canvas.Scopes[i].Color = "#53DBBF"
	}
	for _, edge := range d.Scene().Connectors {
		if edge.Stroke == nil {
			continue
		}
		switch edge.Stroke.Color {
		case "#7D528C":
			edge.Stroke.Color = "#D9A1FF"
		case "#0068B8":
			edge.Stroke.Color = "#65C4FF"
		default:
			edge.Stroke.Color = "#BCCEDC"
		}
	}
	darkCloudParts(d.Scene().Parts)
	return d, nil
}

func darkCloudParts(parts []*iso.CompositePart) {
	for _, p := range parts {
		darkCloudParts(p.Parts)
		s := p.Style
		if s == nil || s.Palette == nil {
			continue
		}
		face := s.Palette
		// Keep pale service tiles behind the original glyphs. Only the surrounding
		// platforms, edge ink and label substrates change with the page theme.
		warm := face.Left == "#FFD899" || face.Left == "#FFC88E"
		if p.Shape == "boundary" {
			face.Top, face.Left, face.Right = "#142A3A", "#0C2332", "#1B3649"
		} else if p.Shape == "group" {
			face.Top, face.Left, face.Right = "#193852", "#102C44", "#214866"
			if warm {
				face.Top, face.Left, face.Right = "#422E21", "#32251E", "#644025"
			}
			if s.Stroke != nil {
				s.Stroke.Color = "#5187AD"
				if warm {
					s.Stroke.Color = "#D68E47"
				}
			}
		}
		if s.Text != nil {
			s.Text.Color = "#F2F7FC"
			if s.Text.BoxBg != "" {
				s.Text.BoxBg = cloudPaper
			}
		}
	}
}
