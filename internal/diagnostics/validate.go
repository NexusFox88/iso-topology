package diagnostics

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/iso25d"
)

func Validate(doc *model.Document) []model.Issue {
	if doc == nil {
		return []model.Issue{{Severity: model.SeverityError, Path: "$", Message: "document is nil"}}
	}
	var issues []model.Issue

	issues = append(issues, modelAssetIssues(doc)...)
	issues = append(issues, themeRoleIssues(doc)...)
	issues = append(issues, faceDetailIssues(doc)...)
	issues = append(issues, structuredContentIssues(doc)...)

	// Build the universe of valid ids (every CompositePart in every
	// scene, including nested-in-groups). Connector and annotation
	// references must point into this set.
	//
	// Stack expansion is accounted for: a part with stack.count = 3
	// contributes ids "pods_a", "pods_a~1", "pods_a~2" — same ids the
	// lowering pass will emit at render time. Without this, every
	// existing showcase using stacked replicas would false-fail.
	allIDs := map[string]struct{}{}
	registerID := func(p *model.CompositePart) {
		if p.ID == "" {
			return
		}
		allIDs[p.ID] = struct{}{}
		if p.Stack != nil && p.Stack.Count > 1 {
			for k := 1; k < p.Stack.Count; k++ {
				allIDs[fmt.Sprintf("%s~%d", p.ID, k)] = struct{}{}
			}
		}
	}
	for _, n := range doc.Nodes {
		scene.WalkAtomicParts(n.Parts, registerID)
		// group nodes themselves are addressable too
		var collectGroupIDs func(parts []*model.CompositePart)
		collectGroupIDs = func(parts []*model.CompositePart) {
			for _, p := range parts {
				if model.IsContainerShape(p.Shape) {
					registerID(p)
					collectGroupIDs(p.Parts)
				}
			}
		}
		collectGroupIDs(n.Parts)
	}

	// Duplicate part ids: connectors and annotations bind targets BY id, so two
	// parts sharing an id make every reference to it ambiguous — the renderer
	// silently picks the first and the second is unreachable. (Direct-manip
	// "duplicate" of a container used to mint exactly this; this catches it
	// wherever it comes from, including hand-edited YAML.)
	idCount := map[string]int{}
	var countIDs func(parts []*model.CompositePart)
	countIDs = func(parts []*model.CompositePart) {
		for _, p := range parts {
			if p == nil {
				continue
			}
			if p.ID != "" {
				idCount[p.ID]++
				// Mirror registerID's stack expansion so a replica id (a~1) that
				// collides with an explicit part of the same id is caught too.
				if p.Stack != nil && p.Stack.Count > 1 {
					for k := 1; k < p.Stack.Count; k++ {
						idCount[fmt.Sprintf("%s~%d", p.ID, k)]++
					}
				}
			}
			countIDs(p.Parts)
		}
	}
	for _, n := range doc.Nodes {
		countIDs(n.Parts)
	}
	dupIDs := make([]string, 0)
	for id, c := range idCount {
		if c > 1 {
			dupIDs = append(dupIDs, id)
		}
	}
	sort.Strings(dupIDs)
	for _, id := range dupIDs {
		issues = append(issues, model.Issue{
			Severity: model.SeverityError,
			Path:     "nodes",
			Message:  fmt.Sprintf("duplicate part id %q — %d parts share it; connector/annotation references to it are ambiguous", id, idCount[id]),
		})
	}

	if doc.Canvas != nil && doc.Canvas.Routing != "" && doc.Canvas.Routing != "negotiated" {
		issues = append(issues, model.Issue{Severity: model.SeverityError, Path: "canvas.routing", Message: "routing policy must be negotiated or empty"})
	}
	if doc.Canvas != nil {
		issues = append(issues, scopeIssues(doc.Canvas.Scopes, allIDs)...)
	}
	if doc.Canvas != nil && !model.Contains([]string{"", "face", "upright", "floating"}, doc.Canvas.IconMode) {
		issues = append(issues, model.Issue{Severity: model.SeverityError, Path: "canvas.iconMode", Message: "expected face, upright or floating"})
	}
	// Validate canvas.projection
	if doc.Canvas != nil && doc.Canvas.Projection != "" {
		valid := []string{"iso", "top"}
		if !model.Contains(valid, strings.ToLower(doc.Canvas.Projection)) {
			issues = append(issues, model.Issue{
				// Warning, not Error: render falls back to iso, so a typo
				// shouldn't blank the whole diagram.
				Severity: model.SeverityWarning,
				Path:     "canvas.projection",
				Message:  fmt.Sprintf("unknown projection %q (using iso)", doc.Canvas.Projection),
				Suggest:  model.Nearest(doc.Canvas.Projection, valid),
			})
		}
	}

	// Validate canvas.grid
	if doc.Canvas != nil && doc.Canvas.Grid != "" {
		valid := []string{"iso", "dots", "hatch", "solid", "none"}
		if !model.Contains(valid, strings.ToLower(doc.Canvas.Grid)) {
			issues = append(issues, model.Issue{
				// Warning, not Error: render falls back to the default grid.
				Severity: model.SeverityWarning,
				Path:     "canvas.grid",
				Message:  fmt.Sprintf("unknown grid mode %q (using default)", doc.Canvas.Grid),
				Suggest:  model.Nearest(doc.Canvas.Grid, valid),
			})
		}
	}

	// v5.2 — canvas.depthSort only affects the iso painter order; the top-down
	// plan view has no painter stacking, so the combination is silently inert.
	// Surface it as a warning so the author knows the flag isn't doing anything.
	if doc.Canvas != nil && doc.Canvas.DepthSort && strings.ToLower(doc.Canvas.Projection) == "top" {
		issues = append(issues, model.Issue{
			Severity: model.SeverityWarning,
			Path:     "canvas.depthSort",
			Message:  "canvas.depthSort has no effect with projection: top (plan view has no painter stacking)",
			Suggest:  "remove depthSort or use the default iso projection",
		})
	}

	// canvas.padding feeds the viewBox directly; a non-finite or astronomically
	// large value overflows it (the renderer also clamps as the safety net).
	if doc.Canvas != nil {
		if p := doc.Canvas.Padding; math.IsNaN(p) || math.IsInf(p, 0) || p > model.MaxGeomDim {
			issues = append(issues, model.Issue{
				Severity: model.SeverityError,
				Path:     "canvas.padding",
				Message:  fmt.Sprintf("canvas.padding=%g must be a finite, reasonable value", p),
			})
		}
	}

	validShapes := ValidShapeList()

	// Walk every Node and its Parts. We collect node and part issues
	// with full JSONPath-style locators.
	for nodeID, n := range doc.Nodes {
		nodePath := fmt.Sprintf("nodes.%s", nodeID)
		if !model.Contains(validShapes, n.Shape) {
			issues = append(issues, model.Issue{
				Severity: model.SeverityError,
				Path:     nodePath + ".shape",
				Message:  fmt.Sprintf("unknown shape %q", n.Shape),
				Suggest:  model.Nearest(n.Shape, validShapes),
			})
		}
		checkGeom(n.Geom, nodePath, &issues)
		for i, p := range n.Parts {
			validatePart(p, fmt.Sprintf("%s.parts[%d]", nodePath, i), validShapes, &issues)
		}
		for i, c := range n.Connectors {
			cPath := fmt.Sprintf("%s.connectors[%d]", nodePath, i)
			if c == nil {
				issues = append(issues, model.Issue{Severity: model.SeverityError, Path: cPath, Message: "connector must be an object"})
				continue
			}
			if c.Stroke != nil {
				if _, ok := style.ConnectorDash(c.Stroke.Dash); !ok {
					issues = append(issues, model.Issue{Severity: model.SeverityWarning, Path: cPath + ".stroke.dash", Message: "invalid connector dash pattern, expected solid, dashed, dotted or non-negative SVG lengths"})
				}
			}
			for _, endpoint := range []struct{ ref, field string }{{c.From, "from"}, {c.To, "to"}} {
				if routing.IsFixedPortRef(endpoint.ref) {
					if p := scene.FindPart(doc, model.EdgeEndpointBase(endpoint.ref)); p != nil && !routing.HasPortBody(p.Shape) {
						issues = append(issues, model.Issue{Severity: model.SeverityError, Path: cPath + "." + endpoint.field, Message: "fixed contour ports require a shape body; use a legacy anchor for text-only parts"})
					}
				}
			}
			// A plan loop can deliberately return to a different port on the same part.
			if c.From != "" && model.ConnectorTarget(c.From) == model.ConnectorTarget(c.To) && !routedPlanLoop(doc.Canvas, c) {
				issues = append(issues, model.Issue{
					Severity: model.SeverityWarning,
					Path:     cPath,
					Message:  fmt.Sprintf("self-loop connector (from==to==%q) renders as a zero-length edge", model.ConnectorTarget(c.From)),
				})
			}
			if _, ok := allIDs[model.ConnectorTarget(c.From)]; !ok && c.From != "" {
				issues = append(issues, model.Issue{
					Severity: model.SeverityError,
					Path:     cPath + ".from",
					Message:  fmt.Sprintf("connector references unknown part id %q", c.From),
					Suggest:  model.NearestID(c.From, allIDs),
				})
			}
			if _, ok := allIDs[model.ConnectorTarget(c.To)]; !ok && c.To != "" {
				issues = append(issues, model.Issue{
					Severity: model.SeverityError,
					Path:     cPath + ".to",
					Message:  fmt.Sprintf("connector references unknown part id %q", c.To),
					Suggest:  model.NearestID(c.To, allIDs),
				})
			}
			for _, route := range []struct {
				key    string
				points []model.WorldPoint
			}{{"waypoints3d", c.Waypoints3D}, {"planWaypoints", c.PlanWaypoints}} {
				if len(route.points) == 0 {
					continue
				}
				path := cPath + "." + route.key
				if c.Routing != "orthogonal" && c.Routing != "orthogonal2" {
					issues = append(issues, model.Issue{Severity: model.SeverityWarning, Path: path, Message: route.key + " is inactive outside orthogonal/orthogonal2 routing; remove it to discard the saved route"})
				}
				if len(route.points) > 512 {
					issues = append(issues, model.Issue{Severity: model.SeverityError, Path: path, Message: route.key + " exceeds 512 corners"})
				}
				for j, p := range route.points {
					for _, v := range []float64{p.WX, p.WY, p.WZ} {
						if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > model.MaxGeomDim {
							issues = append(issues, model.Issue{Severity: model.SeverityError, Path: fmt.Sprintf("%s[%d]", path, j), Message: "waypoint coordinate must be finite and within geometry bounds"})
							break
						}
					}
				}
			}
			// A bad anchor suffix ("db.lft") resolves the part fine then
			// silently falls back to top-mid — a wrong render with no signal.
			// Validate it so the agent gets a "did you mean .left" instead.
			checkAnchor(c.From, cPath+".from", allIDs, &issues)
			checkAnchor(c.To, cPath+".to", allIDs, &issues)
			// arrow/routing typos likewise fall back silently to the default.
			if c.Arrow != "" && !model.Contains(model.ArrowNames, c.Arrow) {
				issues = append(issues, model.Issue{
					// Warning, not Error: the renderer falls back to the default
					// arrow, so a typo shouldn't blank the whole diagram.
					Severity: model.SeverityWarning, Path: cPath + ".arrow",
					Message: fmt.Sprintf("unknown arrow %q (using default)", c.Arrow),
					Suggest: model.Nearest(c.Arrow, model.ArrowNames),
				})
			}
			if c.Routing != "" && !model.Contains(model.RoutingNames, c.Routing) {
				issues = append(issues, model.Issue{
					// Warning, not Error: the renderer falls back to a straight
					// route, so a typo shouldn't blank the whole diagram.
					Severity: model.SeverityWarning, Path: cPath + ".routing",
					Message: fmt.Sprintf("unknown routing %q (using default)", c.Routing),
					Suggest: model.Nearest(c.Routing, model.RoutingNames),
				})
			}
		}
	}

	// v2.5 — preset references must exist in theme.presets.
	presetNames := map[string]struct{}{}
	if doc.Theme != nil {
		for name := range doc.Theme.Presets {
			presetNames[name] = struct{}{}
		}
	}
	checkPreset := func(preset, path string) {
		if preset == "" {
			return
		}
		if _, ok := presetNames[preset]; !ok {
			cand := make([]string, 0, len(presetNames))
			for n := range presetNames {
				cand = append(cand, n)
			}
			issues = append(issues, model.Issue{
				Severity: model.SeverityError,
				Path:     path + ".preset",
				Message:  fmt.Sprintf("preset %q is not defined in theme.presets", preset),
				Suggest:  model.Nearest(preset, cand),
			})
		}
	}
	for nodeID, n := range doc.Nodes {
		checkPreset(n.Preset, "nodes."+nodeID)
		var walkPresets func(parts []*model.CompositePart, prefix string)
		walkPresets = func(parts []*model.CompositePart, prefix string) {
			for i, p := range parts {
				if p == nil {
					continue
				}
				pp := fmt.Sprintf("%s.parts[%d]", prefix, i)
				checkPreset(p.Preset, pp)
				walkPresets(p.Parts, pp)
			}
		}
		walkPresets(n.Parts, "nodes."+nodeID)
	}

	// v2.9 — icon URIs must resolve: an unknown iso://… icon renders
	// as a silently-missing image, which is worse than an error.
	checkIcon := func(icon, path string) {
		if icon == "" {
			return
		}
		// Only built-in iso://… refs are validated against the catalog. Any
		// other value (a data: URI, an http(s) URL, or a local file path the
		// renderer inlines) is an external resource — pass it through.
		if !strings.HasPrefix(icon, "iso://") {
			return
		}
		if iso25d.KnownIsoIconURI(icon) {
			return
		}
		issues = append(issues, model.Issue{
			Severity: model.SeverityError,
			Path:     path + ".icon",
			Message:  fmt.Sprintf("unknown built-in icon %q", icon),
			Suggest:  model.Nearest(icon, iso25d.IconNames()),
		})
	}
	for nodeID, n := range doc.Nodes {
		checkIcon(n.Icon, "nodes."+nodeID)
		var walkIcons func(parts []*model.CompositePart, prefix string)
		walkIcons = func(parts []*model.CompositePart, prefix string) {
			for i, p := range parts {
				if p == nil {
					continue
				}
				pp := fmt.Sprintf("%s.parts[%d]", prefix, i)
				checkIcon(p.Icon, pp)
				walkIcons(p.Parts, pp)
			}
		}
		walkIcons(n.Parts, "nodes."+nodeID)
	}

	// v3.3 — style.faces structural checks.
	checkFaces := func(st *model.Style, path string) {
		if st == nil || st.Faces == nil {
			return
		}
		kinds := []string{"solid", "linearGradient", "radialGradient", "pattern"}
		for name, face := range st.Faces {
			if face == nil || face.Fill == nil {
				continue
			}
			fp := fmt.Sprintf("%s.faces.%s.fill", path, name)
			f := face.Fill
			if f.Kind != "" && !model.Contains(kinds, f.Kind) {
				issues = append(issues, model.Issue{
					Severity: model.SeverityError, Path: fp + ".kind",
					Message: fmt.Sprintf("unknown fill kind %q", f.Kind),
					Suggest: model.Nearest(f.Kind, kinds),
				})
			}
			if strings.Contains(f.Kind, "Gradient") {
				if len(f.Stops) < 2 {
					issues = append(issues, model.Issue{
						Severity: model.SeverityError, Path: fp + ".stops",
						Message: "gradient needs at least 2 stops",
					})
				}
				for i, s := range f.Stops {
					if s.Offset < 0 || s.Offset > 1 {
						issues = append(issues, model.Issue{
							Severity: model.SeverityError,
							Path:     fmt.Sprintf("%s.stops[%d].offset", fp, i),
							Message:  "offset must be within 0..1",
						})
					}
				}
			}
			if f.Kind == "pattern" && f.Pattern == nil {
				issues = append(issues, model.Issue{
					Severity: model.SeverityError, Path: fp + ".pattern",
					Message: "kind: pattern requires a pattern block",
				})
			}
		}
	}
	for nodeID, n := range doc.Nodes {
		checkFaces(n.Style, "nodes."+nodeID+".style")
		var walkFaceStyles func(parts []*model.CompositePart, prefix string)
		walkFaceStyles = func(parts []*model.CompositePart, prefix string) {
			for i, p := range parts {
				if p == nil {
					continue
				}
				pp := fmt.Sprintf("%s.parts[%d]", prefix, i)
				checkFaces(p.Style, pp+".style")
				walkFaceStyles(p.Parts, pp)
			}
		}
		walkFaceStyles(n.Parts, "nodes."+nodeID)
	}
	if doc.Theme != nil {
		for name, ps := range doc.Theme.Presets {
			checkFaces(ps, "theme.presets."+name)
		}
	}

	// v2.2 — layout/place dry run (dangling refs, cycles, conflicting
	// constraints → errors; post-solve sibling overlaps → warnings).
	// Runs against a clone so Validate never mutates the document.
	for nodeID, n := range doc.Nodes {
		if n.Shape != "composite" {
			continue
		}
		// v5 — layout.engine misuse the solve dry-run can't see (engine on a
		// non-auto root layout is ignored; unknown values still get a
		// did-you-mean). Active mode-auto engines are checked by the solver
		// itself, so the dry-run below surfaces those.
		issues = append(issues, layout.LayoutEngineIssues(n.Layout, "nodes."+nodeID+".layout", true)...)
		for _, iss := range layout.LayoutIssues(n, doc.Canvas) {
			iss.Path = strings.Replace(iss.Path, "nodes.scene", "nodes."+nodeID, 1)
			issues = append(issues, iss)
		}
	}

	// Annotations — document-level and node-level (v3.0) share checks.
	type annAt struct {
		a    *model.Annotation
		path string
	}
	var annList []annAt
	for i, a := range doc.Annotations {
		annList = append(annList, annAt{a, fmt.Sprintf("annotations[%d]", i)})
	}
	for nodeID, n := range doc.Nodes {
		for i, a := range n.Annotations {
			annList = append(annList, annAt{a, fmt.Sprintf("nodes.%s.annotations[%d]", nodeID, i)})
		}
	}
	for _, item := range annList {
		a, aPath := item.a, item.path
		if a.Anchor == "" {
			issues = append(issues, model.Issue{
				Severity: model.SeverityError,
				Path:     aPath + ".anchor",
				Message:  "annotation requires an anchor (part id)",
			})
			continue
		}
		if _, ok := allIDs[a.Anchor]; !ok {
			issues = append(issues, model.Issue{
				Severity: model.SeverityError,
				Path:     aPath + ".anchor",
				Message:  fmt.Sprintf("annotation anchor %q does not match any part id", a.Anchor),
				Suggest:  model.NearestID(a.Anchor, allIDs),
			})
		}
		if a.Side != "" && !model.Contains(model.AnnotationSides, a.Side) {
			issues = append(issues, model.Issue{
				Severity: model.SeverityError,
				Path:     aPath + ".side",
				Message:  fmt.Sprintf("unknown side %q", a.Side),
				Suggest:  model.Nearest(a.Side, model.AnnotationSides),
			})
		}
	}

	// v: render-time geometry lint — cross-container part collisions a
	// structural pass can't see (see lint.go).
	issues = append(issues, VisualLint(doc)...)

	// v: plan-view footprint collisions — node/group footprints that touch,
	// cross, or cover one another in the top-down projection (see validate_plan.go).
	issues = append(issues, PlanFootprintIssues(doc)...)

	// v: label occlusion — a node sitting over a group label / title (the silent
	// render-time auto-fix surfaced as negative feedback; see occlusion.go).
	issues = append(issues, LabelOcclusionIssues(doc)...)

	// v: container fit — a child bursting a fixed-size group (>90% on an axis,
	// effective dims; see validate_fit.go).
	issues = append(issues, ContainerFitIssues(doc)...)
	issues = append(issues, ContentFitIssues(doc)...)

	// v: rounded side band — a solid palette.right silently dropped on a rounded
	// (or default-rounded group) part (see validate_rounded.go).
	issues = append(issues, RoundedSideIgnoredIssues(doc)...)

	// v: visual quality warnings (contrast, labels, connectivity, nesting).
	issues = append(issues, VisualContrastIssues(doc)...)
	issues = append(issues, LabelIssues(doc)...)
	issues = append(issues, OutDegreeIssues(doc)...)
	issues = append(issues, ConnectorTierIssues(doc)...)
	issues = append(issues, NestingIssues(doc)...)
	issues = append(issues, faceSplitIssues(doc)...)
	issues = append(issues, StyleConsistencyIssues(doc)...)

	return issues
}

func routedPlanLoop(canvas *model.Canvas, c *model.Connector) bool {
	if canvas == nil || canvas.Projection != "top" || (c.Routing != "orthogonal" && c.Routing != "orthogonal2") ||
		(len(c.PlanWaypoints) == 0 && len(c.Waypoints3D) == 0) {
		return false
	}
	// Compare positions on a unit footprint without resolving or mutating layout.
	// A side midpoint and its explicit 50% spelling denote the same port.
	unit := geometry.PlanRect{W: 1, D: 1}
	_, from, _ := model.SplitConnectorRef(c.From)
	_, to, _ := model.SplitConnectorRef(c.To)
	a, okA := routing.PlanPort(unit, from)
	b, okB := routing.PlanPort(unit, to)
	return okA && okB && (a.WX != b.WX || a.WY != b.WY)
}

// themeRoleIssues checks the named-theme surface: theme.use must name a
// built-in theme (a typo would silently render unthemed — the exact class of
// silent fallback capabilities warns agents about), and role: must be one of
// the semantic slots themes style (or a custom role the theme itself defines).
func themeRoleIssues(doc *model.Document) []model.Issue {
	var issues []model.Issue
	if doc.Theme != nil && doc.Theme.Use != "" {
		if _, ok := style.BuiltinThemes[doc.Theme.Use]; !ok {
			issues = append(issues, model.Issue{
				Severity: model.SeverityError,
				Path:     "theme.use",
				Message:  fmt.Sprintf("unknown theme %q — the scene would render unthemed", doc.Theme.Use),
				Suggest:  model.Nearest(doc.Theme.Use, style.ThemeNames()),
			})
		}
	}
	validRoles := map[string]bool{}
	for _, r := range *style.RoleNamesSource {
		validRoles[r] = true
	}
	if doc.Theme != nil {
		for r := range doc.Theme.Roles { // a theme may define custom roles
			validRoles[r] = true
		}
	}
	known := make([]string, 0, len(validRoles))
	for r := range validRoles {
		known = append(known, r)
	}
	sort.Strings(known)
	for nodeID, n := range doc.Nodes {
		if n == nil {
			continue
		}
		var walk func(parts []*model.CompositePart, prefix string)
		walk = func(parts []*model.CompositePart, prefix string) {
			for i, p := range parts {
				if p == nil {
					continue
				}
				path := fmt.Sprintf("%s.parts[%d]", prefix, i)
				if p.ID != "" {
					path = fmt.Sprintf("%s.parts[%s]", prefix, p.ID)
				}
				if p.Role != "" && !validRoles[p.Role] {
					issues = append(issues, model.Issue{
						Severity: model.SeverityWarning,
						Path:     path + ".role",
						Message:  fmt.Sprintf("unknown role %q (known: %s) — the part renders unstyled by the theme", p.Role, strings.Join(known, ", ")),
						Suggest:  model.Nearest(p.Role, known),
					})
				}
				walk(p.Parts, path)
			}
		}
		walk(n.Parts, "nodes."+nodeID)
	}
	return issues
}
