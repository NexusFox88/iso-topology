// gen-doc-images renders the maintained documentation gallery from source.
// Run from the repository root. Historical evaluation evidence is immutable.
package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/textmetrics"
)

type ImageOutput struct {
	SVG string   `json:"svg"`
	PNG []string `json:"png"`
}
type Example struct {
	Thumbnail   string       `json:"thumbnail,omitempty"`
	DarkCloud   *ImageOutput `json:"darkCloud,omitempty"`
	Plan        *ImageOutput `json:"plan,omitempty"`
	SavedLayout bool         `json:"savedLayout,omitempty"`
	previous    *iso.LayoutState
	dark, plan  bool
	Design      bool     `json:"design,omitempty"`
	Width       int      `json:"width,omitempty"`
	Purpose     string   `json:"purpose,omitempty"`
	Portable    bool     `json:"portable,omitempty"`
	Source      string   `json:"source"`
	SVG         string   `json:"svg"`
	PNG         []string `json:"png"`
}
type Inventory struct {
	Examples []Example         `json:"examples"`
	Excluded map[string]string `json:"excluded"`
}
type Artifact struct {
	Source     string            `json:"source"`
	SourceSHA  string            `json:"source_sha256"`
	Files      map[string]string `json:"files_sha256"`
	Connectors int               `json:"connectors"`
}

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func read(path string) []byte {
	b, e := os.ReadFile(path)
	if e != nil {
		panic(e)
	}
	return b
}
func write(path string, b []byte) {
	if e := os.MkdirAll(filepath.Dir(path), 0755); e != nil {
		panic(e)
	}
	if e := os.WriteFile(path, b, 0644); e != nil {
		panic(e)
	}
}
func loadInventory() Inventory {
	var i Inventory
	if e := json.Unmarshal(read("tools/gen-doc-images/manifest.json"), &i); e != nil {
		panic(e)
	}
	// The manifest counts authored scenes. Each presentation gets independent
	// raster checks, provenance and a review directory.
	var views []Example
	for _, e := range i.Examples {
		if e.SavedLayout {
			project, err := iso.ParseDesignProject(read(e.Source))
			if err != nil {
				panic(fmt.Errorf("%s: %w", e.Source, err))
			}
			e.Design, e.previous = true, &project.State
		}
		views = append(views, e)
		if plan := e.Plan; plan != nil {
			// Both public views come from one project, including its offline icons.
			v := e
			v.SVG, v.PNG, v.plan = plan.SVG, plan.PNG, true
			v.Thumbnail = ""
			views = append(views, v)
		}
		if dark := e.DarkCloud; dark != nil {
			e.SVG, e.PNG, e.dark = dark.SVG, dark.PNG, true
			e.Thumbnail = ""
			views = append(views, e)
		}
	}
	i.Examples = views
	return i
}
func renderExample(e Example) (string, []iso.ConnectorRoute, error) {
	d, err := e.document()
	if err != nil {
		return "", nil, err
	}
	if d.Scene() == nil {
		return "", nil, fmt.Errorf("no scene")
	}
	svg, routes := iso.RenderWithRouteInfo(d.Scene(), d.Theme, d.Canvas, d.Annotations)
	if e.Design {
		if e.plan {
			d.Canvas.Projection = ""
		}
		result, err := iso.DesignScene(d, e.designOptions())
		if err != nil {
			return "", nil, err
		}
		svg, routes = result.Scene.SVG, result.Scene.Routes
		if e.plan {
			svg = result.Preview("top").SVG
			d.Canvas.Projection = "top"
		}
	}
	if e.Portable {
		svg, err = portableSVG(svg)
		if err != nil {
			return "", nil, err
		}
	}
	if err := auditSVG(svg); err != nil {
		return svg, routes, err
	}
	if d.Canvas != nil && d.Canvas.Projection == "top" {
		// The public iso route collector intentionally does not report plan
		// routes. Inspect the submitted plan strokes for this asset audit.
		return planExampleRoutes(svg, d.Scene().Connectors)
	}
	if len(routes) != len(d.Scene().Connectors) {
		return svg, routes, fmt.Errorf("lost connectors: got %d, want %d", len(routes), len(d.Scene().Connectors))
	}
	for i, r := range routes {
		if d.Scene().Connectors[i].Arrow == "triangle" && (r.Drawing == nil || len(r.Drawing.Arrow) != 3) {
			return svg, routes, fmt.Errorf("connector %d lost its arrow", i)
		}
	}
	return svg, routes, auditRoutes(routes)
}

// These gates assess actual submitted paths, not just authored edges or a
// byte baseline. Pixel checks and human inspection complement the body model.
func auditRoutes(routes []iso.ConnectorRoute) error {
	for _, r := range routes {
		d := r.Drawing
		if d == nil || len(d.Points) < 2 {
			return fmt.Errorf("connector %d has no drawable path", r.Index)
		}
		if d.Attachments == nil {
			return fmt.Errorf("connector %d has no endpoint evidence", r.Index)
		}
		for _, a := range []iso.ConnectorEndpointAttachment{d.Attachments.Source, d.Attachments.Target} {
			if a.InstanceID != a.LogicalInstanceID {
				return fmt.Errorf("connector %d substitutes %s for %s", r.Index, a.InstanceID, a.LogicalInstanceID)
			}
		}
		hidden := 0.0
		for _, s := range d.Coverage.Spans {
			if len(s.OpaqueParts) > 0 && s.Segment+1 < len(d.Points) {
				a, b := d.Points[s.Segment], d.Points[s.Segment+1]
				hidden += math.Hypot(b[0]-a[0], b[1]-a[1]) * (s.T1 - s.T0)
			}
		}
		if hidden > 1 {
			return fmt.Errorf("connector %d (%s → %s) has %.1fpx covered by bodies", r.Index, d.SourceRef, d.TargetRef, hidden)
		}
		if len(d.Arrow) > 0 {
			p, q := d.Points[len(d.Points)-1], d.Arrow[0]
			if math.Hypot(p[0]-q[0], p[1]-q[1]) > .05 {
				return fmt.Errorf("connector %d has a detached arrow", r.Index)
			}
		}
	}
	return nil
}

//go:embed noto-sans-sc-600-subset.ttf
var reviewCJK []byte

func fontArgs(dir string) []string {
	args := []string{"--skip-system-fonts", "--font-family", "Source Sans Pro", "--sans-serif-family", "Source Sans Pro", "--monospace-family", "Source Sans Pro"}
	for _, weight := range []string{"400", "600", "700"} {
		path := filepath.Join(dir, "font-"+weight+".ttf")
		write(path, textmetrics.ResolveBuiltin("Source Sans Pro", weight).Bytes())
		args = append(args, "--use-font-file", path)
	}
	// Reviews run with system fonts disabled. Include the Noto Sans SC 600
	// subset for the Chinese examples (see LICENSES/NotoSansSC-OFL.txt).
	fallback := filepath.Join(dir, "noto-sans-sc.ttf")
	write(fallback, reviewCJK)
	return append(args, "--use-font-file", fallback)
}
func raster(svg, path string, width int, args []string) error {
	cmd := exec.Command("resvg", append(append([]string{}, args...), "--width", fmt.Sprint(width), "-", path)...)
	cmd.Stdin = strings.NewReader(svg)
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("resvg: %w: %s", err, b)
	}
	return nil
}
func main() {
	onlyHandoffs := flag.Bool("handoffs", false, "only rebuild downloadable handoff previews")
	check := flag.Bool("check", false, "verify sources, SVGs, PNG hashes and connector quality without writing")
	review := flag.String("review", "", "write 320px/576px/1600px review images and pixel audit to this directory")
	flag.Parse()
	inv := loadInventory()
	if err := auditInventory(inv); err != nil {
		panic(err)
	}
	tmp, err := os.MkdirTemp("", "isotopo-doc-images-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)
	var args []string
	if !*check || *review != "" {
		version, err := exec.Command("resvg", "--version").Output()
		if err != nil || strings.TrimSpace(string(version)) != "0.47.0" {
			panic("documentation raster checks require resvg 0.47.0")
		}
		args = fontArgs(tmp)
	}
	if err := handoffImages(*check, tmp, *review, args); err != nil {
		panic(err)
	}
	if *onlyHandoffs {
		return
	}
	artifacts := []Artifact{}
	for _, e := range inv.Examples {
		svg, routes, err := renderExample(e)
		if err != nil {
			panic(fmt.Errorf("%s: %w", e.Source, err))
		}
		a := Artifact{e.Source, digest(read(e.Source)), map[string]string{}, len(routes)}
		if *check {
			if !bytes.Equal(read(e.SVG), []byte(svg)) {
				panic("stale SVG: " + e.SVG)
			}
		} else {
			write(e.SVG, []byte(svg))
		}
		a.Files[e.SVG] = digest([]byte(svg))
		if !*check && len(e.PNG) > 0 {
			p := filepath.Join(tmp, "export.png")
			if err := raster(svg, p, 1600, args); err != nil {
				panic(err)
			}
			b := read(p)
			for _, p := range e.PNG {
				write(p, b)
			}
		}
		for _, p := range e.PNG {
			a.Files[p] = digest(read(p))
		}
		if e.Thumbnail != "" {
			if !*check {
				if err := raster(svg, e.Thumbnail, 320, args); err != nil {
					panic(err)
				}
			}
			a.Files[e.Thumbnail] = digest(read(e.Thumbnail))
		}
		if *review != "" {
			if err := reviewExample(e, svg, routes, *review, args); err != nil {
				panic(err)
			}
			if !e.plan {
				if err := reviewPlanExample(e, *review, args); err != nil {
					panic(err)
				}
			}
		}
		artifacts = append(artifacts, a)
		fmt.Printf("ok: %s (%d connectors)\n", e.Source, len(routes))
	}
	b, _ := json.MarshalIndent(artifacts, "", "  ")
	b = append(b, '\n')
	const report = "docs/assets/diagrams.json"
	if *check {
		if !bytes.Equal(read(report), b) {
			panic("stale diagram provenance: regenerate with go run ./tools/gen-doc-images")
		}
	} else {
		write(report, b)
	}
}

// Every maintained sample is also reviewed in the projection users can select
// in Studio/playground, even when its published illustration is isometric.
// Keep these captures separate from authored assets and historical evidence.
func reviewPlanExample(e Example, dir string, args []string) error {
	d, err := e.document()
	if err != nil {
		return err
	}
	if d.Canvas == nil {
		d.Canvas = &iso.Canvas{}
	}
	d.Canvas.Projection = "top"
	scene, report := iso.RenderSceneWithReport(d)
	if e.Design {
		d.Canvas.Projection = ""
		result, err := iso.DesignScene(d, e.designOptions())
		if err != nil {
			return err
		}
		scene = result.Preview("top")
		report = result.Report
	}
	folder := filepath.Join(reviewFolder(e, dir), "top")
	write(filepath.Join(folder, "topology.svg"), []byte(scene.SVG))
	for _, width := range []int{320, 576, 1600} {
		if err := raster(scene.SVG, filepath.Join(folder, fmt.Sprintf("%d.png", width)), width, args); err != nil {
			return err
		}
	}
	b, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	write(filepath.Join(folder, "report.json"), append(b, '\n'))
	return nil
}

func (e Example) designOptions() iso.DesignOptions {
	if e.previous != nil {
		return iso.DesignOptions{Previous: e.previous}
	}
	width := e.Width
	if width == 0 {
		width = 960
	}
	return iso.DesignOptions{Width: float64(width), Purpose: e.Purpose}
}
