package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/cmd/internal/delivery"
	"github.com/NexusFox88/iso-topology/cmd/internal/telemetry"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/engine"
	"github.com/NexusFox88/iso-topology/internal/provider"
	"github.com/NexusFox88/iso-topology/meshasset"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

func studioFileTag(data []byte) string {
	return fmt.Sprintf(`"%x"`, sha256.Sum256(data))
}

// serveFile starts a local preview server for one input file: GET /
// renders the CURRENT file content into the interactive topology.html,
// and POST /api/render renders whatever source the page's editor holds
// without writing it. Studio autosave and Save now use POST /api/save.
func studioHandler(in string) (http.Handler, error) {
	if _, err := os.Stat(in); err != nil {
		return nil, err
	}
	if networkFile(in) {
		return networkStudio(in)
	}
	sourceLang, _ := classifyInput(in)
	absIn, err := filepath.Abs(in)
	if err != nil {
		absIn = in
	}

	projectMode := isStudioProject(in)
	if projectMode {
		encoded, e := os.ReadFile(in)
		if e != nil {
			return nil, e
		}
		p, e := isotopo.ParseDesignProject(encoded)
		if e != nil {
			return nil, e
		}
		sourceLang = p.Format
	}

	type renderResult struct {
		svg          string
		model        []isotopo.PartModel
		routes       []isotopo.ConnectorRoute
		screenLabels []isotopo.ScreenLabel
		planLabels   []isotopo.PlanLabel
		issues       []isotopo.Issue
		state        *isotopo.LayoutState
		report       *isotopo.RenderReport
	}
	var fieldSnapshot studioFieldSnapshot
	fromDesign := func(design isotopo.DesignResult, projection string) renderResult {
		scene, report := engine.PreviewDesignWithReport(design, projection)
		return renderResult{svg: scene.SVG, model: scene.Model, routes: scene.Routes, screenLabels: scene.ScreenLabels, planLabels: scene.PlanLabels, issues: design.Issues, state: &design.State, report: &report}
	}
	render := func(ctx context.Context, lang string, data []byte, projection string, options *isotopo.DesignOptions) (renderResult, error) {
		doc, err := loadDocument(lang, data)
		if err != nil {
			return renderResult{issues: []isotopo.Issue{{Severity: isotopo.SeverityError, Path: "$", Message: err.Error()}}}, nil
		}
		if options != nil {
			design, e := engine.DesignSceneContext(ctx, doc, editing.NewProjectOptions(doc, *options), nil)
			if e != nil {
				return renderResult{issues: []isotopo.Issue{{Severity: isotopo.SeverityError, Path: "$", Message: e.Error()}}}, nil
			}
			fieldSnapshot.remember(lang, data, design)
			result := fromDesign(design, projection)
			if lang != "d2" {
				result.issues = append(result.issues, isotopo.UnknownKeyIssues(data)...)
			}
			return result, nil
		}
		// Studio view switch: an iso/top override for THIS render only, never
		// written back to the document the editor holds (a pure preview).
		if projection != "" {
			if doc.Canvas == nil {
				doc.Canvas = &isotopo.Canvas{}
			}
			doc.Canvas.Projection = projection
		}
		issues := isotopo.Validate(doc)
		if lang != "d2" {
			issues = append(issues, isotopo.UnknownKeyIssues(data)...)
		}
		for _, i := range issues {
			if i.Severity == isotopo.SeverityError {
				return renderResult{issues: issues}, nil
			}
		}
		if flagProjection != "" {
			if doc.Canvas == nil {
				doc.Canvas = &isotopo.Canvas{}
			}
			doc.Canvas.Projection = flagProjection
		}
		// Studio needs an invertible camera even before the first drop.
		// Keep this placeholder out of library and CLI exports.
		if n := doc.Scene(); lang == "yaml" && len(doc.Nodes) == 1 && n != nil && n.Shape == "composite" && len(n.Parts) == 0 && len(n.Connectors) == 0 && doc.Canvas != nil && doc.Canvas.IconMode != "" {
			view := "iso"
			if doc.Canvas.Projection == "top" {
				view = "top"
			}
			return renderResult{svg: `<svg xmlns="http://www.w3.org/2000/svg" width="960" height="640" viewBox="0 0 960 640" data-empty-scene="1" data-scene-tx="480" data-scene-ty="320" data-projection="` + view + `"></svg>`, issues: issues}, nil
		}
		scene := isotopo.RenderSceneWithInteraction(doc)
		if len(scene.Errors) > 0 {
			return renderResult{issues: append(issues, scene.Errors...)}, fmt.Errorf("node appearance render failed: %s", scene.Errors[0].Message)
		}
		svg := scene.SVG
		if svg == "" {
			issues = append(issues, isotopo.Issue{
				Severity: isotopo.SeverityError, Path: "$",
				Message: "document renders no scene — it has no nodes (or the scene resolves empty)",
			})
			return renderResult{issues: issues}, nil
		}
		// Geometry and selection belong to the same submitted scene. Plan
		// previews reuse the layout and content already certified for the SVG.
		return renderResult{svg: svg, model: scene.Model, routes: scene.Routes, screenLabels: scene.ScreenLabels, planLabels: scene.PlanLabels, issues: issues}, nil
	}

	apply := func(lang string, body []byte, op isotopo.EditOp, r *http.Request) ([]byte, renderResult, error) {
		if options := studioDesignOptions(r); options != nil {
			var out []byte
			var design isotopo.DesignResult
			var e error
			if before, matched := fieldSnapshot.design(lang, body, *options); matched {
				out, design, e = engine.ApplyDesignOpFromResult(lang, body, op, *options, before)
			} else {
				out, design, e = isotopo.ApplyDesignOpText(lang, body, op, *options)
			}
			if e != nil {
				return body, renderResult{}, e
			}
			fieldSnapshot.remember(lang, out, design)
			return out, fromDesign(design, r.URL.Query().Get("projection")), nil
		}
		out, e := isotopo.ApplyOpText(lang, body, op)
		if e != nil {
			return body, renderResult{}, e
		}
		res, e := render(r.Context(), lang, out, r.URL.Query().Get("projection"), nil)
		return out, res, e
	}
	mux := http.NewServeMux()
	mux.Handle("POST /api/privacy", studioPrivacy())
	traceModules(mux)
	var saves sync.Mutex
	if projectMode {
		mux.Handle("POST /api/requirements", http.NewCrossOriginProtection().Handler(studioRequirements(absIn, sourceLang)))
		mux.Handle("POST /api/project-delivery", http.NewCrossOriginProtection().Handler(studioDelivery(absIn, &saves)))
		mux.Handle("POST /api/project-copy", http.NewCrossOriginProtection().Handler(studioCopy(absIn)))
		mux.Handle("POST /api/motion", http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			studioMotion(w, r, absIn)
		})))
		mux.Handle("POST /api/bundle", http.NewCrossOriginProtection().Handler(http.HandlerFunc(studioBundle)))
		mux.Handle("POST /api/review", http.NewCrossOriginProtection().Handler(http.HandlerFunc(studioReview)))
	}
	mux.Handle("POST /api/service-pack", http.NewCrossOriginProtection().Handler(http.HandlerFunc(studioPack)))
	mux.HandleFunc("POST /api/component", studioComponent)
	mux.HandleFunc("GET /api/cloud-templates", studioTemplates)
	mux.HandleFunc("POST /api/cloud-templates", studioInsertTemplate)
	mux.HandleFunc("POST /api/service-audit", func(w http.ResponseWriter, r *http.Request) {
		body, err := readStudioBody(w, r)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		report, err := editing.AuditServices(body)
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(report)
	})
	mux.HandleFunc("GET /api/services", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		offset, _ := strconv.Atoi(q.Get("offset"))
		result, err := provider.Search(provider.Query{Official: q.Get("official") == "1", Provider: q.Get("provider"), Query: q.Get("q"), Category: q.Get("category"), Offset: offset, Limit: 12}, true)
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
	mux.HandleFunc("GET /api/appearances", studioAppearanceCatalog)
	mux.HandleFunc("POST /api/appearance", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Source     string               `json:"source"`
			Appearance appearanceChange     `json:"appearance"`
			Previous   *isotopo.LayoutState `json:"previous"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, studioSourceLimit))
		if e := decoder.Decode(&request); e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		var trailing any
		if e := decoder.Decode(&trailing); e != io.EOF {
			http.Error(w, "expected one appearance request", 400)
			return
		}
		if projectMode && request.Previous == nil {
			http.Error(w, "project request requires layout state", 400)
			return
		}
		if request.Previous != nil {
			r = r.WithContext(context.WithValue(r.Context(), studioDesignKey{}, &isotopo.DesignOptions{Previous: request.Previous}))
		}
		op, e := request.Appearance.operation()
		if e != nil {
			http.Error(w, e.Error(), 422)
			return
		}
		body := []byte(request.Source)
		if len(request.Appearance.Fields) > 0 {
			body, e = isotopo.ApplyOpText(sourceLang, body, isotopo.EditOp{Kind: "set-field", Target: "node", ID: op.ID, Fields: request.Appearance.Fields})
			if e != nil {
				http.Error(w, e.Error(), 422)
				return
			}
			if renamed := request.Appearance.Fields["id"]; renamed != "" {
				op.ID = renamed
			}
		}
		out, res, e := apply(sourceLang, body, op, r)
		if e != nil {
			http.Error(w, e.Error(), 422)
			return
		}
		if res.svg == "" {
			http.Error(w, "node appearance could not be rendered", 422)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"yaml": string(out), "svg": res.svg, "issues": res.issues, "model": res.model, "routes": res.routes, "screenLabels": res.screenLabels, "planLabels": res.planLabels, "layout_state": res.state, "report": res.report})
	})
	mux.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	// GET /api/source — the CURRENT on-disk content of the edited file. Studio
	// polls this so the UI stays bound to the live file: external edits (another
	// editor, or this same file rewritten) are pulled back into the canvas.
	mux.HandleFunc("GET /api/source", func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile(in)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("ETag", studioFileTag(data))
		w.Write(data)
	})
	mux.HandleFunc("POST /api/render", func(w http.ResponseWriter, r *http.Request) {
		body, err := readStudioBody(w, r)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		lang := r.URL.Query().Get("format")
		if lang == "" {
			lang = sourceLang
		}
		res, err := render(r.Context(), lang, body, r.URL.Query().Get("projection"), studioDesignOptions(r))
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"svg": res.svg, "issues": res.issues, "model": res.model, "routes": res.routes, "screenLabels": res.screenLabels, "planLabels": res.planLabels, "layout_state": res.state, "report": res.report})
	})
	// POST /api/save — the ONE write-back path. Studio edits live in the
	// browser; autosave and the explicit "Save now" action persist the
	// editor's current content to the original source file on disk. Guarded so
	// a blank or unparseable document can never clobber the file (warnings are
	// fine — only a hard load error blocks the write).
	// Serialize saves from tabs sharing this server. Requests from older clients
	// without an If-Match header retain the original unconditional save contract.
	persist := func(w http.ResponseWriter, r *http.Request, data []byte, project bool) bool {
		saves.Lock()
		defer saves.Unlock()
		if expected := r.Header.Get("If-Match"); expected != "" {
			current, err := os.ReadFile(absIn)
			if err != nil || studioFileTag(current) != expected {
				http.Error(w, "File changed outside Studio. Download your draft before reloading.", http.StatusPreconditionFailed)
				return false
			}
		}
		if project {
			current, e := os.ReadFile(absIn)
			if e != nil {
				http.Error(w, e.Error(), 422)
				return false
			}
			contract, e := delivery.ProjectContract(current)
			if e == nil {
				data, e = delivery.WithContract(data, contract)
			}
			if e != nil {
				http.Error(w, e.Error(), 422)
				return false
			}
			if err := atomicStudioWrite(absIn, data); err != nil {
				http.Error(w, "not saved — "+err.Error(), 422)
				return false
			}
		} else if err := os.WriteFile(absIn, data, 0o644); err != nil {
			http.Error(w, err.Error(), 500)
			return false
		}
		w.Header().Set("ETag", studioFileTag(data))
		if browserBlock(r) == "" {
			telemetry.Record("studio", "save", "ok", versionString())
		}
		return true
	}
	mux.HandleFunc("POST /api/save", func(w http.ResponseWriter, r *http.Request) {
		body, err := readStudioBody(w, r)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if strings.TrimSpace(string(body)) == "" {
			http.Error(w, "refusing to overwrite the file with empty content", 422)
			return
		}
		lang := r.URL.Query().Get("format")
		if lang == "" {
			lang = sourceLang
		}
		if _, err := loadDocument(lang, body); err != nil {
			http.Error(w, "not saved — document does not parse: "+err.Error(), 422)
			return
		}
		if options := studioDesignOptions(r); options != nil {
			var state isotopo.LayoutState
			var e error
			if accepted, matched := fieldSnapshot.design(lang, body, *options); matched {
				state = accepted.State
			} else {
				state, e = designStudioState(lang, body, *options)
			}
			var encoded []byte
			if e == nil {
				encoded, e = encodeStudioProject(lang, body, state)
			}
			if e != nil {
				http.Error(w, "not saved — "+e.Error(), 422)
				return
			}
			if !persist(w, r, encoded, true) {
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{"ok": true, "path": absIn, "layout_state": state})
			return
		}
		if !persist(w, r, body, false) {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "path": absIn, "bytes": len(body)})
	})
	// v4.4 — drag-to-edit: the editor copy + a move op come in, the
	// server text-edits the YAML (preserving comments/formatting), then
	// renders. kind=node writes an absolute offset on the part; kind=edge
	// writes a bend delta on the ci-th connector. Returns {yaml, svg,
	// issues} so Studio updates editor AND canvas in one round-trip.
	mux.HandleFunc("POST /api/move", func(w http.ResponseWriter, r *http.Request) {
		body, err := readStudioBody(w, r)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		q := r.URL.Query()
		atof := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
		lang := q.Get("format")
		if lang == "" {
			lang = sourceLang
		}
		ci, _ := strconv.Atoi(q.Get("ci"))
		// dwx, dwy are a WORLD-space drag DELTA; ApplyOpText resolves the
		// target's current position and adds the delta. snap>0 rounds to grid.
		op := isotopo.EditOp{
			Kind: "move", Target: q.Get("kind"), ID: q.Get("id"), CI: ci,
			DWX: atof(q.Get("dwx")), DWY: atof(q.Get("dwy")), Snap: atof(q.Get("snap")),
		}
		if q.Get("segment") != "" {
			segment, err := strconv.Atoi(q.Get("segment"))
			if err != nil {
				http.Error(w, "invalid segment", 400)
				return
			}
			if q.Get("kind") != "edge" || q.Get("ids") != "" || q.Get("wp") != "" {
				http.Error(w, "segment editing requires one edge and no legacy waypoint override", 400)
				return
			}
			if _, err := strconv.Atoi(q.Get("ci")); err != nil {
				http.Error(w, "invalid connector index", 400)
				return
			}
			for _, key := range []string{"dwx", "dwy"} {
				if _, err := strconv.ParseFloat(q.Get(key), 64); err != nil {
					http.Error(w, "invalid segment delta", 400)
					return
				}
			}
			op.Kind, op.Segment = "move-segment", segment
			op.Fields = map[string]string{"projection": q.Get("projection")}
		}
		// v5 — Studio group move: ids=<JSON string array> applies the same
		// delta to every listed node atomically (all-or-nothing, one text
		// surgery, one round-trip). Absent → the single-id path is untouched.
		if idsQ := q.Get("ids"); idsQ != "" {
			var ids []string
			if err := json.Unmarshal([]byte(idsQ), &ids); err != nil {
				http.Error(w, "bad ids: "+err.Error(), 400)
				return
			}
			op.Kind, op.Target, op.ID, op.IDs = "move-multi", "node", "", ids
		}
		// v4.6 — Studio posts an explicit interior waypoint list (drawio-style
		// per-segment edit) as wp; absent → ApplyOpText falls back to a bend.
		if wp := q.Get("wp"); wp != "" {
			if err := json.Unmarshal([]byte(wp), &op.Waypoints); err != nil {
				http.Error(w, "bad wp: "+err.Error(), 400)
				return
			}
		}
		out, res, oerr := apply(lang, body, op, r)
		if oerr != nil {
			http.Error(w, oerr.Error(), 422)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"yaml": string(out), "svg": res.svg, "issues": res.issues, "model": res.model, "routes": res.routes, "screenLabels": res.screenLabels, "planLabels": res.planLabels, "layout_state": res.state, "report": res.report})
	})
	// v4.7 — detail editor. /api/fields returns the scalar fields actually
	// present in a node/edge's YAML, each with a semantic label, for the
	// right-click "edit details" modal. /api/edit writes the user's changes
	// back (comment-preserving) and re-renders.
	mux.HandleFunc("POST /api/fields", func(w http.ResponseWriter, r *http.Request) {
		body, err := readStudioBody(w, r)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		q := r.URL.Query()
		ci, _ := strconv.Atoi(q.Get("ci"))
		if sourceLang == "d2" && q.Get("kind") == "node" {
			studioD2AppearanceFields(w, body, q.Get("id"))
			return
		}
		if q.Get("kind") == "scopes" {
			doc, e := loadDocument(sourceLang, body)
			if e != nil {
				http.Error(w, e.Error(), 422)
				return
			}
			var scopes []isotopo.Scope
			if doc.Canvas != nil {
				scopes = doc.Canvas.Scopes
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{"scopes": scopes})
			return
		}
		var fields []isotopo.Field
		var ferr error
		if options := studioDesignOptions(r); options != nil {
			var hit bool
			fields, ferr, hit = fieldSnapshot.fields(sourceLang, body, *options, q.Get("kind"), q.Get("id"), ci)
			if !hit {
				doc, e := loadDocument(sourceLang, body)
				if e != nil {
					ferr = e
				} else {
					design, e := isotopo.DesignScene(doc, editing.NewProjectOptions(doc, *options))
					if e != nil {
						ferr = e
					} else {
						fields, ferr = design.Fields(sourceLang, body, q.Get("kind"), q.Get("id"), ci)
						fieldSnapshot.remember(sourceLang, body, design)
					}
				}
			}
		} else {
			fields, ferr = isotopo.Fields(sourceLang, body, q.Get("kind"), q.Get("id"), ci)
		}
		if ferr != nil {
			http.Error(w, ferr.Error(), 422)
			return
		}
		fields = isotopo.LocalizeFields(fields, q.Get("uilang"))
		w.Header().Set("Content-Type", "application/json")
		var appearance any
		if q.Get("kind") == "node" {
			if doc, e := loadDocument(sourceLang, body); e == nil {
				var assetID string
				var assembly *meshasset.Assembly
				var walk func([]*isotopo.CompositePart)
				walk = func(parts []*isotopo.CompositePart) {
					for _, p := range parts {
						if p == nil {
							continue
						}
						if p.ID == q.Get("id") && p.Appearance != nil {
							assetID = p.Appearance.Asset
							assembly = p.Appearance.Assembly
						}
						walk(p.Parts)
					}
				}
				for id, n := range doc.Nodes {
					if n == nil {
						continue
					}
					if id == q.Get("id") && n.Appearance != nil {
						assetID = n.Appearance.Asset
						assembly = n.Appearance.Assembly
					}
					walk(n.Parts)
				}
				if a, ok := doc.Assets[assetID]; ok {
					appearance = studioAppearanceSummary(a)
				}
				if assembly != nil {
					appearance = map[string]any{"kind": "assembly", "name": "Parametric assembly", "assembly": assembly}
				}
			}
		}
		json.NewEncoder(w).Encode(map[string]any{"fields": fields, "appearance": appearance})
	})
	mux.HandleFunc("POST /api/edit", func(w http.ResponseWriter, r *http.Request) {
		body, err := readStudioBody(w, r)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		q := r.URL.Query()
		var changes map[string]string
		if err := json.Unmarshal([]byte(q.Get("f")), &changes); err != nil {
			http.Error(w, "bad f: "+err.Error(), 400)
			return
		}
		lang := q.Get("format")
		if lang == "" {
			lang = sourceLang
		}
		ci, _ := strconv.Atoi(q.Get("ci"))
		// The synthetic "@iconColor" field is handled inside ApplyOp's set-field
		// path now (translated to an icon-ref suffix), so the handler just passes
		// the changes through — UI and headless/WASM callers share one path.
		op := isotopo.EditOp{Kind: "set-field", Target: q.Get("kind"), ID: q.Get("id"), CI: ci, Fields: changes}
		outB, res, oerr := apply(lang, body, op, r)
		if oerr != nil {
			http.Error(w, oerr.Error(), 422)
			return
		}
		out := string(outB)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"yaml": out, "svg": res.svg, "issues": res.issues, "model": res.model, "routes": res.routes, "screenLabels": res.screenLabels, "planLabels": res.planLabels, "layout_state": res.state, "report": res.report})
	})
	// v4.8 — structural ops: delete a node (+its connectors) or edge, or
	// duplicate a node. Comment-preserving text surgery on the posted source.
	mux.HandleFunc("POST /api/op", func(w http.ResponseWriter, r *http.Request) {
		body, err := readStudioBody(w, r)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		q := r.URL.Query()
		lang := q.Get("format")
		if lang == "" {
			lang = sourceLang
		}
		ci, _ := strconv.Atoi(q.Get("ci"))
		// op ∈ add|delete|duplicate, kind ∈ node|edge → one EditOp kind.
		op := isotopo.EditOp{Kind: q.Get("op"), Target: q.Get("kind"), ID: q.Get("id"), CI: ci}
		switch q.Get("op") {
		case "scope", "arrange":
			op.IDs = q["part"]
			op.Fields = map[string]string{"action": q.Get("action")}
			for _, k := range []string{"label", "color", "scale"} {
				if q.Has(k) {
					op.Fields[k] = q.Get(k)
				}
			}
		case "service":
			op.Fields = map[string]string{"ref": q.Get("ref")}
			for _, k := range []string{"centerX", "centerY", "parent", "view"} {
				if q.Has(k) {
					op.Fields[k] = q.Get(k)
				}
			}
		case "add", "delete", "duplicate", "add-edge", "reparent", "clone":
		default:
			http.Error(w, "op must be add|add-edge|delete|duplicate|clone|service|reparent|scope|arrange", 400)
			return
		}
		var summary *editing.CloneSummary
		if op.Kind == "clone" {
			op.IDs = q["part"]
			if len(op.IDs) == 0 {
				op.IDs = []string{op.ID}
			}
			op.Fields = map[string]string{"reconnect": q.Get("reconnect")}
			details, err := editing.DescribeCloneLinks(body, op.IDs, op.Fields["reconnect"])
			if err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			summary = &details
		}
		if q.Get("op") == "add-edge" {
			op.Fields = map[string]string{
				"from": q.Get("from"), "to": q.Get("to"),
				"fromAnchor": q.Get("fanchor"), "toAnchor": q.Get("tanchor"), "arrow": q.Get("arrow"),
			}
		}
		if q.Get("op") == "reparent" {
			// reparent's Target is the DESTINATION group id ("" = scene root),
			// not a node|edge kind.
			op.Target = q.Get("target")
		}
		outB, res, oerr := apply(lang, body, op, r)
		if oerr != nil {
			http.Error(w, oerr.Error(), 422)
			return
		}
		out := string(outB)
		w.Header().Set("Content-Type", "application/json")
		reply := map[string]any{"yaml": out, "svg": res.svg, "issues": res.issues, "model": res.model, "routes": res.routes, "screenLabels": res.screenLabels, "planLabels": res.planLabels, "layout_state": res.state, "report": res.report}
		if summary != nil {
			reply["clone"] = summary
		}
		json.NewEncoder(w).Encode(reply)
	})
	// The per-part gallery the footer links to. The render command writes
	// these as files; serve answers them on the fly from the CURRENT file
	// content so the link works in live mode too.
	mux.HandleFunc("GET /nodes/", func(w http.ResponseWriter, r *http.Request) {
		data, _, err := readStudioSource(in)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		doc, err := loadDocument(sourceLang, data)
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/nodes/")
		if name == "" || name == "_index.html" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(isotopo.NodesIndexHTML(isotopo.PartIDs(doc))))
			return
		}
		ext := filepath.Ext(name)
		id := strings.TrimSuffix(name, ext)
		switch ext {
		case ".svg":
			svg := isotopo.RenderParts(doc)[id]
			if svg == "" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "image/svg+xml")
			w.Write([]byte(svg))
		case ".yaml":
			f := isotopo.PartFragments(doc)[id]
			if f == nil {
				http.NotFound(w, r)
				return
			}
			y, err := isotopo.MarshalFragmentYAML(f)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			w.Header().Set("Content-Type", "text/yaml; charset=utf-8")
			w.Write(y)
		case ".html":
			svg := isotopo.RenderParts(doc)[id]
			if svg == "" {
				http.NotFound(w, r)
				return
			}
			var fragYAML []byte
			if f := isotopo.PartFragments(doc)[id]; f != nil {
				fragYAML, _ = isotopo.MarshalFragmentYAML(f)
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(isotopo.NodeHTML(id, svg, string(fragYAML))))
		default:
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("GET /topology.svg", func(w http.ResponseWriter, r *http.Request) {
		data, options, err := readStudioSource(in)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		res, _ := render(context.Background(), sourceLang, data, "", options)
		svg := res.svg
		if strings.Contains(svg, `data-empty-scene="1"`) {
			http.Error(w, "Add a service before exporting", http.StatusUnprocessableEntity)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Write([]byte(svg))
	})
	// Exported element pages link to topology.html; keep that return link valid in serve mode.
	mux.HandleFunc("GET /topology.html", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusFound)
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		raw, err := os.ReadFile(in)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		data, options, err := decodeStudioSource(in, raw)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		res, _ := render(context.Background(), sourceLang, data, "", options)
		svg := res.svg
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Frame-Options", "DENY")
		// Never let the browser serve a stale Studio page — the template
		// changes between builds and a cached copy would run old JS (the
		// source of the "still teleports after I fixed it" reports).
		w.Header().Set("Cache-Control", "no-store, must-revalidate")
		var page string
		if projectMode {
			if res.state == nil {
				res.state = options.Previous
			}
			page = isotopo.DesignTopologyHTML(svg, string(data), sourceLang, absIn, *res.state)
			if c, e := delivery.ProjectContract(raw); e != nil {
				http.Error(w, e.Error(), 422)
				return
			} else if c != nil {
				encoded, _ := json.Marshal(c)
				page = strings.Replace(page, "</head>", `<script type="application/json" id="requirement-data">`+string(encoded)+`</script></head>`, 1)
			}
		} else {
			page = isotopo.TopologyHTML(svg, string(data), sourceLang, absIn)
		}
		// Pin the tab to the exact bytes it opened, including layout and metadata.
		io.WriteString(w, strings.Replace(page, "<head>", `<head><meta name="isotopo-file" content=`+studioFileTag(raw)+`>`+traceHead, 1))
	})

	if projectMode {
		return studioProjectRequests(mux, sourceLang), nil
	}
	return mux, nil
}

func serveFile(in string) error {
	handler, err := studioHandler(in)
	if err != nil {
		return err
	}
	port := os.Getenv("ISOTOPO_PORT")
	if port == "" {
		port = "8731"
	}
	listener, err := net.Listen("tcp", "localhost:"+port)
	if err != nil {
		return err
	}
	defer listener.Close()
	if readyPath := os.Getenv(studioReadyEnv); readyPath != "" {
		source, err := filepath.Abs(in)
		if err != nil {
			return err
		}
		ready := studioReady{PID: os.Getpid(), URL: "http://" + listener.Addr().String(), Source: source}
		data, err := json.Marshal(ready)
		if err != nil {
			return err
		}
		if err := os.WriteFile(readyPath, data, 0600); err != nil {
			return err
		}
	}
	if networkFile(in) {
		fmt.Printf("isotopo Studio · %s\nopen:  http://localhost:%s\nDownload the edited inventory to save a copy. The source stays unchanged.\n", in, port)
	} else {
		fmt.Printf("isotopo Studio · %s\nopen:  http://localhost:%s\nlive editing — UI changes auto-save to %s, and external edits to it reload in the UI\n", in, port, in)
	}
	return http.Serve(listener, handler)
}
