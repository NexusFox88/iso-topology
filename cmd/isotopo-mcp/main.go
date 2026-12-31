// isotopo-mcp is a local Model Context Protocol (MCP) server for creating,
// editing, validating, and rendering architecture diagrams. Clients connect
// over stdio and discover the available tools through tools/list.
//
// iso_design saves editable projects and renders isometric (2.5D) or top-down
// views. The other tools expose capabilities, validation, evaluation, repair,
// rendering, previews, PNG snapshots, and optional node appearances. Projects
// can also be opened in the local Studio editor with the isotopo CLI.
//
// The implementation is a deliberately minimal, dependency-free
// JSON-RPC 2.0 loop (newline-delimited messages per the MCP stdio
// transport). It handles: initialize, ping, tools/list, tools/call,
// and cancellation for read-only comparisons and motion. Anything fancier (resources, prompts)
// belongs in a future revision.
//
// Setup: https://iso-topology.beauty/agent/MCP.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/cmd/internal/telemetry"
	"github.com/NexusFox88/iso-topology/internal/catalog"
	"github.com/NexusFox88/iso-topology/internal/provider"
)

// GoReleaser sets the same buildVersion as the CLI. Use the module
// revision for go install and mark unversioned source builds explicitly.
var buildVersion = "dev"
var serverVersion = func() string {
	if buildVersion == "dev" {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			return info.Main.Version
		}
	}
	return buildVersion
}()

// ── JSON-RPC plumbing ────────────────────────────────────────────────

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

func main() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 1024*1024), 16*1024*1024) // DSL payloads can be large
	out := json.NewEncoder(os.Stdout)

	// Retain a single ordered worker, but keep reading cancellation messages
	// while the renderer is busy. Bound outstanding copies of project data.
	type job struct {
		req       rpcRequest
		ctx       context.Context
		cancel    context.CancelFunc
		operation string
	}
	jobs := make(chan job, 4)
	var pending sync.Map
	done := make(chan struct{})
	go func() {
		defer close(done)
		for j := range jobs {
			var resp rpcResponse
			resp.JSONRPC = "2.0"
			resp.ID = j.req.ID
			if j.ctx.Err() == nil {
				resp.Result, resp.Error = dispatchContext(j.ctx, &j.req)
			}
			pending.Delete(string(j.req.ID))
			cancelled := j.ctx.Err() != nil
			j.cancel()
			if cancelled {
				continue
			}
			if err := out.Encode(resp); err != nil {
				fmt.Fprintln(os.Stderr, "isotopo-mcp: write:", err)
				os.Exit(1)
			}
			if j.req.Method == "tools/call" && strings.HasPrefix(j.operation, "iso_") {
				result := "ok"
				fields, _ := resp.Result.(map[string]any)
				if resp.Error != nil || fields["isError"] == true {
					result = "error"
				}
				telemetry.Record("mcp", strings.TrimPrefix(j.operation, "iso_"), result, serverVersion)
			}
		}
	}()
	for in.Scan() {
		var req rpcRequest
		if json.Unmarshal(in.Bytes(), &req) != nil {
			continue
		}
		if len(req.ID) == 0 || string(req.ID) == "null" {
			if req.Method == "notifications/cancelled" {
				var msg struct {
					ID json.RawMessage `json:"requestId"`
				}
				if json.Unmarshal(req.Params, &msg) == nil {
					if stop, ok := pending.Load(string(msg.ID)); ok {
						stop.(context.CancelFunc)()
					}
				}
			}
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		var tool struct {
			Name string `json:"name"`
		}
		if req.Method == "tools/call" && json.Unmarshal(req.Params, &tool) == nil && (tool.Name == "iso_views" || tool.Name == "iso_motion" || tool.Name == "iso_review") {
			pending.Store(string(req.ID), cancel)
		}
		jobs <- job{req, ctx, cancel, tool.Name}
	}
	close(jobs)
	<-done
}

func dispatch(req *rpcRequest) (any, *rpcError) { return dispatchContext(context.Background(), req) }
func dispatchContext(ctx context.Context, req *rpcRequest) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		if p.ProtocolVersion == "" {
			p.ProtocolVersion = "2024-11-05"
		}
		return map[string]any{
			"protocolVersion": p.ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"instructions":    initializationInstructions(),
			"serverInfo": map[string]any{
				"name":    "isotopo",
				"version": serverVersion,
			},
		}, nil

	case "ping":
		return map[string]any{}, nil

	case "tools/list":
		return map[string]any{"tools": toolList()}, nil

	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, &rpcError{Code: -32602, Message: "bad tools/call params: " + err.Error()}
		}
		text, isErr := callToolContext(ctx, p.Name, p.Arguments)
		result := map[string]any{
			"content": []map[string]any{{"type": "text", "text": text}},
			"isError": isErr,
		}
		if (p.Name == "iso_views" || p.Name == "iso_network" || p.Name == "iso_review" || p.Name == "iso_motion") && !isErr {
			result["structuredContent"] = json.RawMessage(text)
		}
		return result, nil

	case "notifications/initialized", "notifications/cancelled":
		return nil, nil

	default:
		return nil, &rpcError{Code: -32601, Message: "method not found: " + req.Method}
	}
}

// ── Tools ────────────────────────────────────────────────────────────

func toolList() []map[string]any {
	dslProps := map[string]any{
		"dsl": map[string]any{
			"type":        "string",
			"description": "The diagram source text (YAML composite, d2 graph, or JSON).",
		},
		"format": map[string]any{
			"type":        "string",
			"enum":        []string{"yaml", "d2", "json"},
			"description": "Source dialect. Default yaml.",
		},
	}
	renderProps := map[string]any{
		"dsl":    dslProps["dsl"],
		"format": dslProps["format"],
		"output_dir": map[string]any{
			"type":        "string",
			"description": "Directory to write topology.svg / topology.html / nodes/* into. Defaults to a fresh temp directory.",
		},
	}
	previewProps := map[string]any{
		"dsl":    dslProps["dsl"],
		"format": dslProps["format"],
		"selectors": map[string]any{
			"type":        "array",
			"items":       map[string]any{"type": "string"},
			"description": "What to crop: node/group ids, or 'edge:N' for the Nth connector. e.g. [\"core\", \"edge:3\"].",
		},
		"projection": map[string]any{
			"type":        "string",
			"enum":        []string{"", "top"},
			"description": "Set to 'top' for the flat plan view of the selection. Default is isometric.",
		},
		"output_dir": map[string]any{
			"type":        "string",
			"description": "Optional directory to also write preview.svg into.",
		},
	}
	return []map[string]any{
		appearanceTool(),
		designTool(dslProps),
		reviewTool(),
		networkTool(),
		viewsTool(),
		motionTool(),
		{
			"name":        "iso_capabilities",
			"description": "Discover the DSL before authoring. Start with section=quickstart for a complete valid YAML example and a bounded validate/render workflow. section=full (the default) returns the large inventory of shapes, style keys and icons; request it only when you need more vocabulary.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
				"template": map[string]any{"type": "string", "description": "With section=templates, omit to list or pass a listed name to get editable YAML."},
				"official": map[string]any{"type": "boolean", "description": "For services, only return verified installed vendor artwork. Use section=official for supported ZIPs and installation status. Do not substitute generic icons if the user requested official ones."},
				"query":    map[string]any{"type": "string", "description": "For icons, themes or shapes pass comma-separated names. For section=services, match a service, abbreviation or alias. Use returned cloud:// references in icon fields."},
				"provider": map[string]any{"type": "string"}, "category": map[string]any{"type": "string"}, "offset": map[string]any{"type": "integer", "minimum": 0}, "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 100},
				"section": map[string]any{"type": "string", "enum": []string{"quickstart", "full", "services", "official", "templates", "motion", "icons", "themes", "shapes"}, "description": "Use motion for animation effects, constraints and an editable example. Use quickstart for first use; omitted or full preserves the complete inventory."},
			}},
		},
		{
			"name":        "iso_validate",
			"description": "Validate iso-topology DSL without rendering. Returns JSONPath-located issues with 'did you mean' fix suggestions: unknown shapes, dangling place/connector references, place cycles, post-solve overlaps (warnings). Empty issues = clean.",
			"inputSchema": map[string]any{
				"type":       "object",
				"required":   []string{"dsl"},
				"properties": dslProps,
			},
		},
		{
			"name":        "iso_evaluate",
			"description": "Score the layout quality of iso-topology DSL without producing final art. Returns a JSON scorecard — edge crossings, node overlaps, edge-through-node tunnelling, bends, and an overall readability score — from three views: 'readability' (the iso objective the engine optimizes), 'iso' (the engine's real routes), and 'plan' (the flat preview router). Use it to self-correct layout (aim for 0 crossings / 0 tunnels) before rendering.",
			"inputSchema": map[string]any{
				"type":       "object",
				"required":   []string{"dsl"},
				"properties": dslProps,
			},
		},
		{
			"name":        "iso_render",
			"description": "Render iso-topology DSL to a 2.5D isometric SVG scene. Validates first (refuses on errors), then writes topology.svg, topology.html (SVG beside editable source), and per-element nodes/<id>.svg fragments. Returns the output paths.",
			"inputSchema": map[string]any{
				"type":       "object",
				"required":   []string{"dsl"},
				"properties": renderProps,
			},
		},
		{
			"name":        "iso_repair",
			"description": "Repair supported defects in YAML and return the revised dsl, fixes, and changed flag. D2 and JSON source repair are not supported. With compose=true, also try bounded alignment adjustments. Some defects and explicit routes remain unchanged; inspect the result and continue with the returned dsl.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"dsl"},
				"properties": map[string]any{
					"dsl":    map[string]any{"type": "string", "description": "The YAML diagram source to repair."},
					"format": map[string]any{"type": "string", "enum": []string{"yaml"}, "default": "yaml", "description": "Source repair supports YAML only."},
					"compose": map[string]any{
						"type":        "boolean",
						"description": "Also run the composition pass (alignment snapping). Default false.",
					},
				},
			},
		},
		{
			"name":        "iso_snapshot",
			"description": "Render the DSL and rasterize it to a FAITHFUL deterministic PNG (viewport == viewBox, no trim) for visual self-review — generate, then LOOK at the image before delivering. Uses resvg, ImageMagick, or headless Chrome/Chromium, whichever is installed. Returns the png path.",
			"inputSchema": map[string]any{
				"type":       "object",
				"required":   []string{"dsl"},
				"properties": renderProps,
			},
		},
		{
			"name":        "iso_preview",
			"description": "Crop and return the SVG for ONE node, group, or connector of a scene, so an agent can inspect a single element up close instead of the whole diagram. Pass selectors like [\"core\"] or [\"edge:3\"]; set projection 'top' for the flat plan view. Returns the cropped SVG markup.",
			"inputSchema": map[string]any{
				"type":       "object",
				"required":   []string{"dsl", "selectors"},
				"properties": previewProps,
			},
		},
	}
}

func callTool(name string, args json.RawMessage) (text string, isError bool) {
	return callToolContext(context.Background(), name, args)
}
func callToolContext(ctx context.Context, name string, args json.RawMessage) (text string, isError bool) {
	switch name {
	case "iso_node_appearance":
		return callAppearance(args)
	case "iso_motion":
		return callMotion(ctx, args)
	case "iso_views":
		return callViews(ctx, args)
	case "iso_network":
		return callNetwork(args)
	case "iso_review":
		return callReview(ctx, args)
	case "iso_design":
		return callDesign(args)
	case "iso_capabilities":
		var a struct {
			Section  string `json:"section"`
			Query    string `json:"query"`
			Template string `json:"template"`
		}
		if len(args) > 0 {
			if err := json.Unmarshal(args, &a); err != nil {
				return "capabilities: " + err.Error(), true
			}
		}
		if a.Query != "" && (a.Section == "" || a.Section == "full" || a.Section == "quickstart") {
			return "capabilities: query requires section icons, themes or shapes", true
		}
		if a.Section == "icons" || a.Section == "themes" || a.Section == "shapes" {
			data, err := catalog.Lookup(a.Section, a.Query)
			if err != nil {
				return err.Error(), true
			}
			return data, false
		}
		if a.Section == "motion" {
			return motionCapabilities(), false
		}
		if a.Section == "templates" {
			if a.Template == "" {
				data, _ := json.Marshal(provider.Templates())
				return string(data), false
			}
			src, err := provider.Template(a.Template)
			if err != nil {
				return err.Error(), true
			}
			return src, false
		}
		if a.Section == "official" {
			data, _ := json.Marshal(provider.OfficialReleases())
			return string(data), false
		}
		if a.Section == "services" {
			var q provider.Query
			if err := json.Unmarshal(args, &q); err != nil {
				return err.Error(), true
			}
			matches, err := provider.Search(q, false)
			if err != nil {
				return err.Error(), true
			}
			b, err := json.Marshal(matches)
			if err != nil {
				return err.Error(), true
			}
			return string(b), false
		}
		if a.Section == "quickstart" {
			return quickstartCapabilities(), false
		}
		if a.Section != "" && a.Section != "full" {
			return "capabilities: section must be quickstart, full, services, official, templates or motion", true
		}
		enc, err := json.MarshalIndent(isotopo.CapabilityReport(), "", "  ")
		if err != nil {
			return "capabilities: " + err.Error(), true
		}
		return string(enc), false

	case "iso_validate":
		doc, a, errText := loadFromArgs(args)
		if errText != "" {
			return errText, true
		}
		issues := isotopo.Validate(doc)
		if a != nil && a.Format != "d2" {
			issues = append(issues, isotopo.UnknownKeyIssues([]byte(a.DSL))...)
		}
		enc, _ := json.MarshalIndent(map[string]any{"issues": issues}, "", "  ")
		return string(enc), hasErrorIssue(issues)

	case "iso_evaluate":
		doc, _, errText := loadFromArgs(args)
		if errText != "" {
			return errText, true
		}
		scene := doc.Scene()
		if scene == nil {
			return "document has no scene to evaluate", true
		}
		_, planReport := isotopo.RenderPlanAnnotated(scene, doc.Theme, doc.Canvas)
		isoReport := isotopo.EvaluateIso(scene, doc.Theme, doc.Canvas)
		readability := isotopo.Readability(doc)
		enc, _ := json.MarshalIndent(map[string]any{
			"readability": readability,
			"plan":        planReport,
			"iso":         isoReport,
			"composition": isotopo.EvaluateComposition(doc),
		}, "", "  ")
		return string(enc), false

	case "iso_repair":
		var a struct {
			DSL     string `json:"dsl"`
			Format  string `json:"format"`
			Compose bool   `json:"compose"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return "bad arguments: " + err.Error(), true
		}
		lang := a.Format
		if lang == "" {
			lang = "yaml"
		}
		out, fixes, err := isotopo.RepairSourceWithOptions(lang, []byte(a.DSL), isotopo.RepairOptions{Compose: a.Compose})
		if err != nil {
			return "repair: " + err.Error(), true
		}
		enc, _ := json.MarshalIndent(map[string]any{
			"fixes":   fixes,
			"changed": len(fixes) > 0,
			"dsl":     string(out),
		}, "", "  ")
		return string(enc), false

	case "iso_snapshot":
		doc, parsedArgs, errText := loadFromArgs(args)
		if errText != "" {
			return errText, true
		}
		outDir := parsedArgs.OutputDir
		if outDir == "" {
			d, err := os.MkdirTemp("", "isotopo-mcp-*")
			if err != nil {
				return "snapshot: " + err.Error(), true
			}
			outDir = d
		}
		paths, err := renderAll(doc, parsedArgs, outDir)
		if err != nil {
			return "snapshot: " + err.Error(), true
		}
		svg := ""
		for _, p := range paths {
			if strings.HasSuffix(p, "topology.svg") {
				svg = p
			}
		}
		if svg == "" {
			return "snapshot: render produced no topology.svg", true
		}
		png := strings.TrimSuffix(svg, ".svg") + ".png"
		if err := isotopo.Rasterize(svg, png); err != nil {
			return "snapshot: " + err.Error(), true
		}
		enc, _ := json.MarshalIndent(map[string]any{"png": png, "svg": svg}, "", "  ")
		return string(enc), false

	case "iso_preview":
		doc, parsed, errText := loadFromArgs(args)
		if errText != "" {
			return errText, true
		}
		if len(parsed.Selectors) == 0 {
			return "argument 'selectors' is required (e.g. [\"core\", \"edge:3\"])", true
		}
		if parsed.Projection != "" {
			if doc.Canvas == nil {
				doc.Canvas = &isotopo.Canvas{}
			}
			doc.Canvas.Projection = parsed.Projection
		}
		svg, err := isotopo.RenderSubgraph(doc, parsed.Selectors)
		if err != nil {
			return "preview: " + err.Error(), true
		}
		if parsed.OutputDir != "" {
			if err := os.MkdirAll(parsed.OutputDir, 0o755); err != nil {
				return "mkdir: " + err.Error(), true
			}
			if err := os.WriteFile(filepath.Join(parsed.OutputDir, "preview.svg"), []byte(svg), 0o644); err != nil {
				return "write: " + err.Error(), true
			}
		}
		return svg, false

	case "iso_render":
		doc, parsed, errText := loadFromArgs(args)
		if errText != "" {
			return errText, true
		}
		if issues := isotopo.Validate(doc); hasErrorIssue(issues) {
			enc, _ := json.MarshalIndent(map[string]any{
				"error":  "document has validation errors; fix them and retry",
				"issues": issues,
			}, "", "  ")
			return string(enc), true
		}
		outDir := parsed.OutputDir
		if outDir == "" {
			d, err := os.MkdirTemp("", "isotopo-")
			if err != nil {
				return "mkdtemp: " + err.Error(), true
			}
			outDir = d
		}
		paths, err := renderAll(doc, parsed, outDir)
		if err != nil {
			return "render: " + err.Error(), true
		}
		enc, _ := json.MarshalIndent(map[string]any{
			"output_dir": outDir,
			"files":      paths,
		}, "", "  ")
		return string(enc), false

	default:
		return "unknown tool: " + name, true
	}
}

// ── Document loading / rendering (mirrors the CLI pipeline) ─────────

type toolArgs struct {
	DSL        string   `json:"dsl"`
	Format     string   `json:"format"`
	OutputDir  string   `json:"output_dir"`
	Selectors  []string `json:"selectors"`
	Projection string   `json:"projection"`
}

func loadFromArgs(raw json.RawMessage) (*isotopo.Document, *toolArgs, string) {
	var a toolArgs
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, nil, "bad arguments: " + err.Error()
	}
	if strings.TrimSpace(a.DSL) == "" {
		return nil, nil, "argument 'dsl' is required"
	}
	if a.Format == "" {
		a.Format = "yaml"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	doc, err := isotopo.LoadInput(ctx, a.Format, []byte(a.DSL), isotopo.LayoutDagre)
	if err != nil {
		return nil, nil, "load: " + err.Error()
	}
	return doc, &a, ""
}

// renderAll mirrors `isotopo render`: topology.svg + topology.html +
// source copy + per-element nodes/<id>.{svg,yaml,html}.
func renderAll(doc *isotopo.Document, a *toolArgs, outDir string) ([]string, error) {
	result := isotopo.RenderScene(doc)
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("render failed: %s", result.Errors[0].Message)
	}
	nodesDir := filepath.Join(outDir, "nodes")
	if err := os.MkdirAll(nodesDir, 0o755); err != nil {
		return nil, err
	}
	var paths []string
	write := func(rel string, data []byte) error {
		p := filepath.Join(outDir, rel)
		if err := os.WriteFile(p, data, 0o644); err != nil {
			return err
		}
		paths = append(paths, p)
		return nil
	}

	svg := result.SVG
	if err := write("topology.svg", []byte(svg)); err != nil {
		return nil, err
	}
	srcName := "topology." + a.Format
	if err := write(srcName, []byte(a.DSL)); err != nil {
		return nil, err
	}
	if err := write("topology.html", []byte(isotopo.TopologyHTML(svg, a.DSL, a.Format, srcName))); err != nil {
		return nil, err
	}

	parts := isotopo.RenderParts(doc)
	frags := isotopo.PartFragments(doc)
	for _, id := range isotopo.PartIDs(doc) {
		if s := parts[id]; s != "" {
			if err := write(filepath.Join("nodes", id+".svg"), []byte(s)); err != nil {
				return nil, err
			}
		}
		if f := frags[id]; f != nil {
			if y, err := isotopo.MarshalFragmentYAML(f); err == nil {
				if err := write(filepath.Join("nodes", id+".yaml"), y); err != nil {
					return nil, err
				}
			}
		}
	}
	return paths, nil
}

func hasErrorIssue(issues []isotopo.Issue) bool {
	for _, i := range issues {
		if i.Severity == isotopo.SeverityError {
			return true
		}
	}
	return false
}
