// Package bridge provides the same stateless request boundary to CLI and WASM
// clients. It never opens a project path or persists a resolved view.
package bridge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/engine"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

const (
	MaxSource  = 2 << 20
	MaxRequest = MaxSource*6 + 1024
	MaxNodes   = 40
)

type Request struct {
	Protocol   int         `json:"protocol"`
	Operation  string      `json:"operation"`
	Format     string      `json:"format,omitempty"`
	Source     string      `json:"source,omitempty"`
	Projection string      `json:"projection,omitempty"`
	Edit       *iso.EditOp `json:"edit,omitempty"`
}
type Problem struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
}
type Connection struct {
	Index   int    `json:"index"`
	FromRef string `json:"fromRef"`
	ToRef   string `json:"toRef"`
	From    string `json:"from"`
	To      string `json:"to"`
	Label   string `json:"label,omitempty"`
}
type Response struct {
	Labels       map[string]string `json:"labels,omitempty"`
	Connections  []Connection      `json:"connections,omitempty"`
	Protocol     int               `json:"protocol"`
	Capabilities *Capabilities     `json:"capabilities,omitempty"`
	SVG          string            `json:"svg,omitempty"`
	Source       string            `json:"source,omitempty"`
	State        *iso.LayoutState  `json:"layout_state,omitempty"`
	Model        []iso.PartModel   `json:"model,omitempty"`
	Nodes        []string          `json:"nodes,omitempty"`
	Issues       []iso.Issue       `json:"issues,omitempty"`
	Error        *Problem          `json:"error,omitempty"`
}
type Capabilities struct {
	Operations     []string `json:"operations"`
	Formats        []string `json:"formats"`
	Projections    []string `json:"projections"`
	MaxSourceBytes int      `json:"maxSourceBytes"`
	MaxNodes       int      `json:"maxNodes"`
}

func failure(code, path, message string) Response {
	return Response{Protocol: 1, Error: &Problem{code, path, message}}
}

// Session is owned by one serial worker. Reuse only the exact displayed
// project, including layout and format. A worker's prepared preview is
// never the editing baseline until render confirms the submitted project.
type Session struct {
	source   string
	design   iso.DesignResult
	nodes    []string
	issues   []iso.Issue
	prepared *preview
}

// A local worker may hand a validated scene to the immediately following
// preview. The native bridge remains stateless, including its edit response.
type preview struct {
	source, format string
	design         iso.DesignResult
	nodes          []string
	issues         []iso.Issue
}

func (v *preview) matches(r Request, state *iso.LayoutState) bool {
	return v != nil && r.Operation == "render" && state != nil &&
		r.Source == v.source && r.Format == v.format && reflect.DeepEqual(*state, v.design.State)
}

func Execute(raw []byte) Response { return new(Session).Execute(raw) }

func (session *Session) Execute(raw []byte) Response {
	return session.execute(raw, false)
}

// EditSource is for the worker SDK, which consumes only source and state
// on edit. Avoid serializing an unused SVG across the WASM boundary.
func (session *Session) EditSource(raw []byte) Response {
	return session.execute(raw, true)
}

func (session *Session) execute(raw []byte, sourceOnly bool) (out Response) {
	prepared := session.prepared
	session.prepared = nil
	defer func() {
		if recover() != nil {
			out = failure("runtimeFailed", "$", "The renderer could not complete this request.")
		}
	}()
	if len(raw) > MaxRequest {
		return failure("limitExceeded", "$", "Request exceeds the bridge limit.")
	}
	var r Request
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&r); err != nil {
		path := "$"
		if name, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
			path = strings.Trim(name, "\"")
		}
		return failure("invalidInput", path, err.Error())
	}
	if d.Decode(new(any)) != io.EOF {
		return failure("invalidInput", "$", "Expected one request.")
	}
	if r.Protocol != 1 {
		return failure("unsupported", "protocol", "Expected bridge protocol 1.")
	}
	switch r.Operation {
	case "capabilities":
		if r.Format != "" || r.Source != "" || r.Edit != nil || r.Projection != "" {
			return failure("invalidInput", "operation", "Capabilities takes no diagram arguments.")
		}
		return Response{Protocol: 1, Capabilities: &Capabilities{[]string{"render", "edit"}, []string{"project", "yaml", "json"}, []string{"iso", "top"}, MaxSource, MaxNodes}}
	case "render", "edit":
	default:
		return failure("unsupported", "operation", "Unknown bridge operation.")
	}
	if r.Projection != "" && r.Projection != "iso" && r.Projection != "top" {
		return failure("invalidInput", "projection", "Use top or iso.")
	}
	if (r.Operation == "edit") != (r.Edit != nil) {
		return failure("invalidInput", "edit", "Only edit requests require an edit operation.")
	}
	if len(r.Source) > MaxSource {
		return failure("limitExceeded", "source", "Source exceeds 2 MiB.")
	}
	var previous *iso.LayoutState
	var project string
	var design iso.DesignResult
	if r.Format == "project" {
		project = r.Source
		if r.Edit == nil && project != "" && session.source == project {
			// Switching projection doesn't change the validated source. Keep
			// the new view's render and SVG checks, and return private slices.
			out = Response{Protocol: 1, Nodes: slices.Clone(session.nodes), Issues: slices.Clone(session.issues)}
			return session.renderProject(r, project, session.design, out)
		}
		p, err := iso.ParseDesignProject([]byte(r.Source))
		if err != nil {
			return failure("invalidInput", "source", err.Error())
		}
		r.Source, r.Format, previous = p.Source, p.Format, &p.State
	}
	if prepared.matches(r, previous) {
		out = Response{Protocol: 1, Nodes: prepared.nodes, Issues: prepared.issues}
		return session.renderProject(r, project, prepared.design, out)
	}
	var doc *iso.Document
	var err error
	// Only a byte-identical project from a successful preview has already
	// passed the parser and node limit. Always check the actual edited source.
	reuse := r.Edit != nil && previous != nil && session.source == project
	if !reuse {
		switch r.Format {
		case "yaml":
			doc, err = iso.ParseYAML([]byte(r.Source))
		case "json":
			doc, err = iso.ParseJSON([]byte(r.Source))
		default:
			return failure("unsupported", "format", "Use YAML, JSON or a YAML/JSON project.")
		}
		if err != nil {
			return failure("invalidInput", "source", err.Error())
		}
		if len(iso.PartIDs(doc)) > MaxNodes {
			return failure("limitExceeded", "source", "Use the native CLI for more than 40 nodes.")
		}
	}
	opts := iso.DesignOptions{Previous: previous}
	out = Response{Protocol: 1}
	knownFields := false
	if r.Edit != nil {
		var edited []byte
		// The original parse is not valid for an edited document.
		doc = nil
		switch {
		case reuse:
			if sourceOnly && r.Format == "yaml" {
				edited, doc = editing.PreviewFieldEdit(r.Source, *r.Edit, session.design, MaxSource)
			}
			if doc != nil {
				knownFields = true
				opts.Previous = &session.design.State
			} else {
				var state iso.LayoutState
				edited, state, err = editing.ApplyDesignEdit(r.Format, []byte(r.Source), *r.Edit, session.design)
				opts.Previous = &state
			}
		case previous != nil:
			edited, design, err = iso.ApplyDesignOpText(r.Format, []byte(r.Source), *r.Edit, opts)
		default:
			edited, err = iso.ApplyOpText(r.Format, []byte(r.Source), *r.Edit)
		}
		if err != nil {
			return failure("invalidInput", "edit", err.Error())
		}
		if len(edited) > MaxSource {
			return failure("limitExceeded", "edit", "The edit exceeds 2 MiB.")
		}
		if doc == nil {
			if r.Format == "yaml" {
				edited = editing.PreservePlainLabel(r.Source, edited, *r.Edit)
				doc, err = iso.ParseYAML(edited)
			} else {
				doc, err = iso.ParseJSON(edited)
			}
		}
		if err != nil {
			return failure("invalidInput", "edit", err.Error())
		}
		if reuse {
			design, err = engine.DesignSceneForEdit(doc, opts, &session.design)
			if err != nil {
				return failure("invalidInput", "edit", err.Error())
			}
		}
		out.Source = string(edited)
		if previous != nil {
			out.State = &design.State
		}
		r.Source = out.Source
	}
	out.Nodes = iso.PartIDs(doc)
	if len(out.Nodes) > MaxNodes {
		return failure("limitExceeded", "edit", "The edit exceeds 40 nodes.")
	}
	out.Issues = iso.Validate(doc)
	if !knownFields {
		out.Issues = append(out.Issues, iso.UnknownKeyIssues([]byte(r.Source))...)
	}
	for _, issue := range out.Issues {
		if issue.Severity == iso.SeverityError {
			return Response{Protocol: 1, Issues: out.Issues, Error: &Problem{"invalidInput", issue.Path, issue.Message}}
		}
	}
	if previous != nil {
		if r.Edit == nil {
			design, err = iso.DesignScene(doc, opts)
			if err != nil {
				return failure("invalidInput", "source", err.Error())
			}
		}
		result := session.renderProject(r, project, design, out)
		if sourceOnly && r.Edit != nil && result.Error == nil {
			// Only an existing, stationary layout with identical routing
			// preferences can be reopened without another design search.
			if reuse && design.Candidate == "stable" && design.Movement == 0 &&
				reflect.DeepEqual(design.State, *previous) && reflect.DeepEqual(*opts.Previous, *previous) {
				session.prepared = &preview{
					source: out.Source, format: r.Format, design: design, nodes: out.Nodes, issues: out.Issues,
				}
				// Do not expose the prepared scene's state maps to the caller.
				out.State = previous
			}
			return Response{Protocol: 1, Source: out.Source, State: out.State}
		}
		return result
	}
	if r.Projection != "" {
		if doc.Canvas == nil {
			doc.Canvas = &iso.Canvas{}
		}
		doc.Canvas.Projection = r.Projection
	}
	return checked(out, doc, iso.RenderSceneWithInteraction(doc))
}

func (session *Session) renderProject(r Request, project string, design iso.DesignResult, out Response) Response {
	doc := editing.DesignViewDocument(design, "")
	scene := design.Scene
	if r.Projection != "" && doc.Canvas.Projection != r.Projection && !(doc.Canvas.Projection == "" && r.Projection == "iso") {
		doc = editing.DesignViewDocument(design, r.Projection)
		scene = iso.RenderSceneWithInteraction(doc)
	}
	out = checked(out, doc, scene)
	if out.Error == nil && r.Edit == nil && session.source != project {
		session.source, session.design = project, design
		session.nodes, session.issues = slices.Clone(out.Nodes), slices.Clone(out.Issues)
	}
	return out
}

func checked(out Response, doc *iso.Document, scene iso.SceneResult) Response {
	if len(scene.Errors) > 0 {
		return failure("invalidInput", scene.Errors[0].Path, scene.Errors[0].Message)
	}
	if strings.TrimSpace(scene.SVG) == "" {
		return failure("invalidInput", "source", "No drawable nodes.")
	}
	if err := checkSVG(scene.SVG); err != nil {
		return failure("assetDenied", "source", err.Error())
	}
	out.SVG = scene.SVG
	out.Model = scene.Model
	out.describe(doc)
	return out
}

// Serve reads one bounded request to EOF and writes one JSON response.
func Serve(input io.Reader, output io.Writer) error {
	raw, err := io.ReadAll(io.LimitReader(input, MaxRequest+1))
	if err != nil {
		return err
	}
	result := Execute(raw)
	if err := json.NewEncoder(output).Encode(result); err != nil {
		return err
	}
	if result.Error != nil {
		return fmt.Errorf("%s at %s", result.Error.Code, result.Error.Path)
	}
	return nil
}

// Use the same ID and endpoint rules as the renderer, including quoted IDs.
func (out *Response) describe(doc *iso.Document) {
	out.Labels = make(map[string]string)
	for _, node := range out.Model {
		if p := scene.FindPart(doc, node.ID); p != nil && p.Label != "" {
			out.Labels[node.ID] = p.Label
		}
	}
	if root := doc.Scene(); root != nil {
		for i, c := range root.Connectors {
			if c != nil {
				out.Connections = append(out.Connections, Connection{Index: i, FromRef: c.From, ToRef: c.To, From: model.EdgeEndpointBase(c.From), To: model.EdgeEndpointBase(c.To), Label: c.Label})
			}
		}
	}
}
