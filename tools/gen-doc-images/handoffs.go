package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
)

// The specialized views are rebuilt from source by tools/check_handoffs.py.
// Read the exact SVG that ships in each ZIP, including its highlighted cable.
func handoffImages(check bool, tmp, review string, args []string) error {
	const root = "docs/assets/handoffs/"
	var records []Artifact
	for _, view := range []struct{ archive, member, image string }{
		{"rack-briefing", "current-iso.svg", "rack"},
		{"rack-briefing", "proposed-plan.svg", "jacks"},
		{"rack-briefing", "proposed-elevation.svg", "elevation"},
		{"payment-views", "view-briefing.svg", "payment"},
		{"cache-change", "proposed.svg", "cache"},
	} {
		path := root + view.archive + ".zip"
		z, err := zip.OpenReader(path)
		if err != nil {
			return err
		}
		defer z.Close()
		f, err := z.Open(view.member)
		if err != nil {
			return err
		}
		svg, err := io.ReadAll(io.LimitReader(f, 8<<20))
		f.Close()
		if err != nil {
			return err
		}
		name := root + view.image + ".png"
		if !check {
			p := filepath.Join(tmp, view.image+".png")
			if err := raster(string(svg), p, 1600, args); err != nil {
				return err
			}
			write(name, read(p))
		}
		if review != "" {
			for _, width := range []int{320, 576, 1600} {
				p := filepath.Join(tmp, view.image+".png")
				if err := raster(string(svg), p, width, args); err != nil {
					return err
				}
				write(filepath.Join(review, "handoffs", fmt.Sprintf("%s-%d.png", view.image, width)), read(p))
			}
		}
		records = append(records, Artifact{Source: path + "#" + view.member, SourceSHA: digest(svg), Files: map[string]string{name: digest(read(name))}})
	}
	data, _ := json.MarshalIndent(records, "", "  ")
	data = append(data, '\n')
	const manifest = root + "images.json"
	if !check {
		write(manifest, data)
	} else if !bytes.Equal(data, read(manifest)) {
		return fmt.Errorf("stale handoff images: run go run ./tools/gen-doc-images -handoffs")
	}
	return nil
}
