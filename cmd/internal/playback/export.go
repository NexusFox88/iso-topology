// Package playback coordinates one project and a separate motion score.
// All callers supply bytes. The CLI owns file access and publication.
package playback

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"strconv"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/engine"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/motion"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

type Options struct {
	Scene      string `json:"scene,omitempty"`
	Projection string `json:"projection,omitempty"`
	Frames     []int  `json:"frames,omitempty"`
	Version    string `json:"-"`
}
type Report struct {
	Baseline string            `json:"baseline_sha256,omitempty"`
	Video    *Video            `json:"video,omitempty"`
	Version  string            `json:"isotopo"`
	Input    string            `json:"project_sha256"`
	Score    string            `json:"motion_sha256,omitempty"`
	Timeline motion.Timeline   `json:"timeline"`
	Files    map[string]string `json:"files,omitempty"`
}

type Output struct {
	revisionFocus map[int]string
	scenes        []motion.Scene
	labels        partNames
	Report        Report
	Drawing       render.MotionDrawing
	Files         map[string][]byte
}

type partNames map[string]string

func (labels partNames) name(ref string) string {
	id := model.ConnectorTarget(ref)
	if label := labels[id]; label != "" {
		return label
	}
	return id
}

func (labels partNames) route(e motion.Event) string {
	if e.From != "" {
		return labels.name(e.From) + " → " + labels.name(e.To)
	}
	return labels.name(e.Node)
}

// One narration cue can describe several simultaneous edges. Preserve it
// for playback but identify the individual controls by their real endpoints.
func (labels partNames) labelSegments(events []motion.Event) {
	type key struct {
		start   int
		caption string
	}
	count := map[key]int{}
	for _, e := range events {
		count[key{e.Start, e.Caption}]++
	}
	for i, e := range events {
		if count[key{e.Start, e.Caption}] < 2 {
			continue
		}
		events[i].Segment = labels.route(e)
	}
}

func Hash(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }
func Prepare(ctx context.Context, project, score []byte, opts Options) (*Output, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s, err := motion.Parse(score)
	if err != nil {
		return nil, err
	}
	c, err := s.Select(opts.Scene)
	if err != nil {
		return nil, err
	}
	projection := opts.Projection
	if projection == "" {
		projection = c.Projection
	}
	if projection == "" {
		projection = "iso"
	}
	if projection != "iso" && projection != "top" {
		return nil, fmt.Errorf("choose iso or top")
	}
	p, err := iso.ParseDesignProject(project)
	if err != nil {
		return nil, err
	}
	portable, err := editing.PortableServiceSource(p.Format, []byte(p.Source))
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(portable, []byte(p.Source)) {
		return nil, fmt.Errorf("embed cloud icons in the project before offline playback")
	}
	doc, err := iso.LoadInput(ctx, p.Format, portable, iso.LayoutDagre)
	if err != nil {
		return nil, err
	}
	if len(doc.Nodes) != 1 || doc.Scene() == nil || doc.Scene().Shape != "composite" {
		return nil, fmt.Errorf("expected one composite scene")
	}
	design, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &p.State})
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	view := editing.DesignViewDocument(design, projection)
	var svg string
	var submitted render.SceneResult
	if projection == "top" {
		svg = render.ReviewPlan(view)
	} else {
		scene, _ := engine.PreviewDesignWithReport(design, "iso")
		if len(scene.Errors) > 0 {
			return nil, fmt.Errorf("render: %s", scene.Errors[0].Message)
		}
		submitted = scene
		svg = scene.SVG
	}
	if svg == "" {
		return nil, fmt.Errorf("empty projection")
	}
	drawing, err := render.InspectMotion(svg, view.Scene().Connectors)
	if err != nil {
		return nil, err
	}
	drawing.BindArrows(submitted)
	timeline, err := motion.Compile(c, projection, drawing.Nodes, drawing.Routes)
	if err != nil {
		return nil, err
	}
	labels := partNames{}
	scene.WalkParts(view, func(p *model.CompositePart) {
		labels[p.ID] = strings.Join(strings.Fields(p.Label), " ")
	})
	labels.labelSegments(timeline.Events)
	if err := drawing.BindSpace(ctx, view, timeline, len(s.Scenes)); err != nil {
		return nil, err
	}
	// A valid schedule also needs a paintable face and wire for each cue.
	// Check before handing a proposed edit to any client.
	if _, err = drawing.Frame(timeline, 0); err != nil {
		return nil, err
	}
	out := &Output{scenes: s.Scenes, labels: labels, Report: Report{Version: opts.Version, Input: Hash(project), Score: Hash(score), Timeline: timeline}, Drawing: drawing, Files: map[string][]byte{
		"project.isotopo.json": project, "story.motion.yaml": score, "diagram.svg": []byte(svg),
	}}
	return out, nil
}

//go:embed player.html
var playerTemplate string
var player = template.Must(template.New("player").Parse(playerTemplate))

func (o *Output) Export(ctx context.Context, frames []int) error {
	t := o.Report.Timeline
	if len(frames) > 32 {
		return fmt.Errorf("request at most 32 stills")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	dynamic, err := o.Drawing.Frame(t, -1)
	if err != nil {
		return err
	}
	o.Files["diagram.motion.svg"] = []byte(dynamic)
	var buf bytes.Buffer
	list, err := o.playlist(ctx, dynamic)
	if err != nil {
		return err
	}
	if err := player.Execute(&buf, list); err != nil {
		return err
	}
	o.Files["player.html"] = buf.Bytes()
	var steps strings.Builder
	fmt.Fprintf(&steps, "%s\n%s\n\n", t.Title, t.Summary)
	for _, e := range t.Events {
		caption := e.Caption
		if e.Segment != "" {
			caption = e.Segment
		}
		fmt.Fprintf(&steps, "%s ms · %s · %s\n", strconv.Itoa(e.Start), e.Track, caption)
	}
	o.Files["steps.txt"] = []byte(steps.String())
	for _, at := range frames {
		if err := ctx.Err(); err != nil {
			return err
		}
		svg, err := o.Drawing.Frame(t, at)
		if err != nil {
			return err
		}
		o.Files[fmt.Sprintf("frame-%06d.svg", at)] = []byte(svg)
	}
	return o.Seal()
}
func (o *Output) Seal() error {
	o.Report.Files = map[string]string{}
	for name, data := range o.Files {
		if name != "manifest.json" {
			o.Report.Files[name] = Hash(data)
		}
	}
	raw, err := json.MarshalIndent(o.Report, "", "  ")
	if err == nil {
		o.Files["manifest.json"] = append(raw, '\n')
	}
	return err
}
