package integration_test

import (
	"encoding/xml"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/engine"
	"github.com/NexusFox88/iso-topology/internal/input"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/provider"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// Azure uses locally available probes, not redistributed vendor assets.
func cloudFixture(t *testing.T, path string) *model.Document {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := input.ParseYAML(raw)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}
func cloudImages(t *testing.T, s string, projected bool) map[string]string {
	t.Helper()
	images := map[string]string{}
	dec := xml.NewDecoder(strings.NewReader(s))
	ids := []string{""}
	onFace := []bool{false}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		switch v := tok.(type) {
		case xml.StartElement:
			attrs := map[string]string{}
			for _, a := range v.Attr {
				attrs[a.Name.Local] = a.Value
			}
			id := ids[len(ids)-1]
			if attrs["data-part-id"] != "" {
				id = attrs["data-part-id"]
			}
			ids = append(ids, id)
			plane := onFace[len(onFace)-1]
			if attrs["data-face"] == "top-content" {
				plane = strings.HasPrefix(attrs["transform"], `matrix(0.8660 0.5000 -0.8660 0.5000 `)
			}
			onFace = append(onFace, plane)
			if v.Name.Local == "image" {
				if id == "" || images[id] != "" || attrs["href"] == "" {
					t.Fatalf("missing or repeated icon owner %q", id)
				}
				if projected != plane {
					t.Errorf("service %q projected=%t, want %t", id, plane, projected)
				}
				images[id] = attrs["href"]
			}
		case xml.EndElement:
			ids = ids[:len(ids)-1]
			onFace = onFace[:len(onFace)-1]
		}
	}
	return images
}
func TestCloudProjectionIdentity(t *testing.T) {
	for path, want := range map[string]int{"tests/integration/testdata/cloud/azure.yaml": 9, "docs/assets/aws-agent/after.yaml": 7} {
		t.Run(path, func(t *testing.T) {
			d := cloudFixture(t, path)
			view := func(proj string) string {
				c := *d.Canvas
				c.Projection = proj
				return render.RenderWithCanvas(d.Nodes["scene"], d.Theme, &c, d.Annotations)
			}
			first := view("iso")
			expected := cloudImages(t, first, true)
			if len(expected) != want {
				t.Fatalf("baseline count = %d", len(expected))
			}
			if got := len(cloudImages(t, view("top"), false)); got != 0 {
				t.Fatalf("legacy structural view changed (%d images)", got)
			}
			for _, mode := range []string{"upright", "floating", "face"} {
				d.Canvas.IconMode = mode
				for _, proj := range []string{"iso", "top"} {
					svg := view(proj)
					actual := cloudImages(t, svg, mode == "face" && proj == "iso")
					if proj == "top" && strings.Contains(svg, `data-face="top-content"`) {
						t.Error("plan icons inherit an isometric transform")
					}
					for id, href := range expected {
						if actual[id] != href {
							t.Errorf("%s/%s: wrong or missing service %s", mode, proj, id)
						}
					}
					if len(actual) != want {
						t.Errorf("%s/%s: got %d images", mode, proj, len(actual))
					}
					if mode != "face" && strings.Count(svg, "data-service-icon=") != want {
						t.Errorf("%s/%s: service icon geometry missing", mode, proj)
					}
				}
			}
			d.Canvas.IconMode = ""
			if view("iso") != first {
				t.Error("switch mutated source")
			}
		})
	}
}

func TestCloudTemplates(t *testing.T) {
	if len(provider.Templates()) < 15 {
		t.Fatal("missing reference architectures")
	}
	for _, name := range provider.Templates() {
		t.Run(name, func(t *testing.T) {
			src, err := provider.Template(name)
			if err != nil {
				t.Fatal(err)
			}
			if strings.ContainsFunc(src, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
				t.Error("bundled templates should use English labels in every UI locale")
			}
			data, err := editing.PortableServiceSource("yaml", []byte(src))
			if err != nil {
				t.Fatal(err)
			}
			doc, err := input.ParseYAML(data)
			if err != nil {
				t.Fatal(err)
			}
			for _, issue := range diagnostics.Validate(doc) {
				if issue.Severity == model.SeverityError || strings.Contains(issue.Message, "unknown anchor") {
					t.Error(issue)
				}
			}
			icons := 0
			scene.WalkAtomicParts(doc.Scene().Parts, func(p *model.CompositePart) {
				if !strings.HasPrefix(p.Icon, "data:image/") {
					t.Errorf("unresolved service %s", p.ID)
				}
				icons++
			})
			for _, proj := range []string{"iso", "top"} {
				doc.Canvas.Projection = proj
				result, report := engine.RenderSceneWithReport(doc)
				if len(result.Errors) != 0 {
					t.Fatal(result.Errors)
				}
				if len(cloudImages(t, result.SVG, proj == "iso")) != icons {
					t.Error("incomplete icon coverage")
				}
				for _, defect := range report.Defects {
					t.Errorf("%s: %v", proj, defect)
				}
				for i, s := range doc.Canvas.Scopes {
					if strings.Count(result.SVG, "data-scope-member=") != len(s.Members) {
						t.Errorf("missing scope members in %s", proj)
					}
					doc.Canvas.Scopes[i].Hidden = true
					hidden := render.RenderScene(doc)
					if strings.Contains(hidden.SVG, "data-scope-member=") || len(hidden.Routes) != len(result.Routes) {
						t.Error("hiding scope changed topology")
					}
					doc.Canvas.Scopes[i].Hidden = false
				}
			}
		})
	}
}

func TestCloudFaults(t *testing.T) {
	src, _ := provider.Template("aws-events")
	doc, err := input.ParseYAML([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	doc.Canvas.Projection = "iso"
	iso := render.RenderScene(doc).SVG
	for _, matrix := range []string{"1 0 0 1", "-0.8660 0.5000 0.8660 0.5000", "0.8660 0.5000 -0.8660 0.3000"} {
		bad := strings.Replace(iso, `data-face="top-content" transform="matrix(0.8660 0.5000 -0.8660 0.5000`, `data-face="top-content" transform="matrix(`+matrix, 1)
		found := false
		for _, d := range diagnostics.ServiceDefects(doc, bad) {
			if d.Kind == "service-icon-projection" && d.Location != "" {
				found = true
			}
		}
		if !found {
			t.Errorf("missed incorrect icon transform %s", matrix)
		}
	}
	doc.Canvas.Projection = "top"
	svg := render.RenderScene(doc).SVG
	href := cloudImages(t, svg, false)["api"]
	for _, tc := range []struct{ old, new, kind string }{
		{href, "", "icon-missing"},
		{href, "other", "icon-identity"},
		{`data-from="api"`, `data-from="unknown"`, "connection"},
		{`stroke-dasharray="7 5"`, "", "dash"},
		{`marker-end="`, `data-removed="`, "arrow"},
	} {
		bad := strings.ReplaceAll(svg, tc.old, tc.new)
		found := false
		for _, d := range diagnostics.ServiceDefects(doc, bad) {
			if d.Kind == "service-"+tc.kind && d.Location != "" {
				found = true
			}
		}
		if !found {
			t.Errorf("missed %s", tc.kind)
		}
	}
	doc.Canvas.Scopes = []model.Scope{{ID: "pool", Label: "bad", Members: []string{"pool", "missing"}}}
	for _, iss := range diagnostics.Validate(doc) {
		if strings.HasPrefix(iss.Path, "canvas.scopes") && iss.Severity == model.SeverityError {
			return
		}
	}
	t.Fatal("invalid scope accepted")
}

// Reuse the unadjusted reference positions. Automatic service ports must
// separate the queue/cache, database and monitoring paths without moving
// a node or replacing an authored endpoint in the document.
func TestCloudServiceBranchClearance(t *testing.T) {
	d := cloudFixture(t, "tests/integration/testdata/cloud/azure.yaml")
	d.Canvas.IconMode = "face"
	result, report := engine.RenderSceneWithReport(d)
	if len(result.Routes) != 9 {
		t.Fatalf("expected nine routes, got %d", len(result.Routes))
	}
	for _, defect := range report.Defects {
		if defect.Kind != "service-readability" {
			t.Error(defect)
		}
	}
	if d.Scene().Connectors[5].From != "web" || d.Scene().Connectors[7].To != "monitor" {
		t.Fatal("renderer changed authored references")
	}
}

// Reproduce the displaced Cosmos DB caption observed when the monitoring row
// was too close. Inject the observed gap so a better placement algorithm can
// fix the original layout without weakening this diagnostic regression.
func TestCloudDisplacedCaption(t *testing.T) {
	src, err := provider.Template("azure-web")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := input.ParseYAML([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	observed, bodies := render.RenderSceneForReport(doc)
	if observed.SVG != render.RenderScene(doc).SVG {
		t.Fatal("collecting caption bounds changed the drawing")
	}
	for i, label := range observed.ScreenLabels {
		if label.PartID == "cosmos" {
			observed.ScreenLabels[i].Bounds.Y = bodies[label.PartIndex].Y1 + 216
		}
	}
	defects := diagnostics.ServiceCaptionDefects(observed.ScreenLabels, bodies)
	if len(defects) != 1 || defects[0].Location != "cosmos" || defects[0].Kind != "service-label-distance" {
		t.Fatalf("expected one displaced caption, got %v", defects)
	}
}

func TestCloudSixLevelDeployment(t *testing.T) {
	src, err := os.ReadFile("tests/integration/testdata/cloud/deep-zones.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := input.ParseYAML(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range diagnostics.Validate(doc) {
		if i.Severity == model.SeverityError || strings.Contains(i.Message, "nesting depth") || strings.Contains(i.Message, "covered") || strings.Contains(i.Message, "bursts") {
			t.Error(i)
		}
	}
	for _, projection := range []string{"iso", "top"} {
		doc.Canvas.Projection = projection
		result, report := engine.RenderSceneWithReport(doc)
		if strings.Count(result.SVG, `data-connector="0"`) != 1 || strings.Count(result.SVG, "私有子网") != 2 || len(cloudImages(t, result.SVG, projection == "iso")) != 2 {
			t.Errorf("lost repeated subnets, icons or link in %s", projection)
		}
		if projection == "iso" && !strings.Contains(result.SVG, `fill="#000000" text-anchor="middle">主库`) {
			t.Error("default white ink on a white label")
		}
		for _, defect := range report.Defects {
			if defect.Kind != "service-readability" {
				t.Errorf("%s: %v", projection, defect)
			}
		}
	}
	moved, err := editing.ApplyOpText("yaml", src, editing.EditOp{Kind: "move", Target: "node", ID: "region", DWX: 80, DWY: 30})
	if err != nil {
		t.Fatal(err)
	}
	after, err := input.ParseYAML(moved)
	if err != nil {
		t.Fatal(err)
	}
	beforeModel := render.BuildInteractionModel(doc)
	changedModel := render.BuildInteractionModel(after)
	if len(changedModel) != len(beforeModel) {
		t.Fatal("lost nested nodes")
	}
	for i, p := range beforeModel {
		if p.ID == "org" {
			continue
		}
		next := changedModel[i]
		if p.ID != next.ID || next.X-p.X != 80 || next.Y-p.Y != 30 {
			t.Errorf("incorrect nested move for %s, delta %g,%g", p.ID, next.X-p.X, next.Y-p.Y)
		}
	}
	broken := strings.Replace(string(src), "id: subnet_a", "id: subnet_a\n              geom: {w: 70, d: 50, h: 10}", 1)
	invalid, err := input.ParseYAML([]byte(broken))
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range diagnostics.Validate(invalid) {
		if strings.Contains(i.Message, "bursts") && strings.Contains(i.Message, "subnet_a") {
			return
		}
	}
	t.Fatal("overflow not detected")
}

func TestCloudReconnectRecovery(t *testing.T) {
	raw, err := provider.Template("azure-recovery")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := input.ParseYAML([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	before, err := engine.DesignScene(doc, engine.DesignOptions{Width: 1440})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"primary/db", "recovery", "recovery/backup"} {
		pos, ok := before.State.Positions[id]
		if !ok {
			t.Fatal(id)
		}
		pos.Locked = true
		before.State.Positions[id] = pos
	}
	opts := engine.DesignOptions{Previous: &before.State, Width: 1440}
	op := editing.EditOp{Kind: "clone", ID: "recovery", Fields: map[string]string{"reconnect": "4"}}
	src, after, err := engine.ApplyDesignOpText("yaml", []byte(raw), op, opts)
	if err != nil {
		t.Fatal(err)
	}
	for id, old := range before.State.Positions {
		if p := after.State.Positions[id]; old != p {
			t.Fatalf("original %s moved or lost state (%+v -> %+v)", id, old, p)
		}
	}
	if !after.State.Positions["recovery-copy"].Locked || after.State.Positions["recovery-copy/backup-copy"] != before.State.Positions["recovery/backup"] {
		t.Fatal("copy lost local lock or position")
	}
	next, err := input.ParseYAML(src)
	if err != nil {
		t.Fatal(err)
	}
	c := next.Scene().Connectors
	if len(c) != 7 || c[6].From != "db.port-front" || c[6].To != "replica-copy.port-back" || c[6].Stroke.Dash != "7 5" || c[4].To != "replica.port-back" {
		t.Fatal("reconnected the wrong replicas")
	}
	for _, view := range []string{"iso", "top"} {
		next.Canvas.Projection = view
		result, report := engine.RenderSceneWithReport(next)
		if !strings.Contains(result.SVG, `data-from="db" data-to="replica-copy"`) || strings.Contains(result.SVG, `data-from="tm" data-to="backup-copy"`) {
			t.Errorf("%s: unexpected links", view)
		}
		for _, defect := range report.Defects {
			if defect.Kind != "service-readability" {
				t.Errorf("%s: %v", view, defect)
			}
		}
	}
	if len(after.Report.Defects) > 0 {
		t.Fatal(after.Report.Defects)
	}
	op.Fields["reconnect"] = "3"
	out, _, err := engine.ApplyDesignOpText("yaml", []byte(raw), op, opts)
	if err == nil || string(out) != raw || len(before.State.Positions) != 7 {
		t.Fatalf("failed clone changed the project: %v, %v", err, before.State.Positions)
	}
}

func TestCloudServiceShapeProjection(t *testing.T) {
	for _, shape := range strings.Fields("rectangle cylinder stored_data queue circle cloud hexprism octprism triprism rack wedge array1d array2d array3d person") {
		t.Run(shape, func(t *testing.T) {
			raw := `canvas: {background: '#ffffff'}
nodes:
  scene:
    shape: composite
    parts:
      - id: web
        label: Web
        shape: ` + shape + `
        geom: {w: 150, d: 140, h: 35}
        icon: cloud://azure@1/web-app
        style:
          text: {orient: screen}
`
			doc, err := input.ParseYAML([]byte(raw))
			if err != nil {
				t.Fatal(err)
			}
			if doc.Canvas.IconMode != "face" {
				t.Fatal("service did not select face projection")
			}
			var first, icon string
			for _, view := range []string{"iso", "top", "iso"} {
				doc.Canvas.Projection = view
				drawn, report := engine.RenderSceneWithReport(doc)
				if len(report.Defects) > 0 {
					t.Errorf("%s: %v", view, report.Defects)
				}
				got := cloudImages(t, drawn.SVG, view == "iso")["web"]
				if got == "" || icon != "" && icon != got {
					t.Fatal("missing or changed service mark")
				}
				icon = got
				if view == "iso" {
					if first != "" && first != drawn.SVG {
						t.Fatal("repeated projection changed geometry")
					}
					first = drawn.SVG
					if len(drawn.ScreenLabels) != 1 || !strings.Contains(first, `fill="#000000"`) {
						t.Fatal("caption missing on white background")
					}
				}
			}
		})
	}
}

func TestCloudCaptionBacking(t *testing.T) {
	raw := `canvas: {background: '#FFFFFF', iconMode: face}
nodes:
  scene:
    shape: composite
    parts:
      - id: web
        label: Web
        shape: rectangle
        icon: cloud://azure@1/web-app
        style:
          palette: {top: '#111111'}
          text: {orient: screen, color: '#FFFFFF'}
`
	doc, err := input.ParseYAML([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if !hasWarning(diagnostics.VisualContrastIssues(doc), "service caption") {
		t.Fatal("missed white on white caption")
	}
	doc.Scene().Parts[0].Style.Text.BoxBg = "#111111"
	if hasWarning(diagnostics.VisualContrastIssues(doc), "service caption") {
		t.Fatal("did not account for opaque caption box")
	}
}

// Sub-pixel noise in the inverse projection of a fractional face port used
// to switch equal-cost elbows between ARM64 and the browser's WASM runtime.
func TestCloudContourPortRoundoff(t *testing.T) {
	src, err := provider.Template("azure-hub")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := input.ParseYAML([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var fw *model.Geom
	scene.WalkAtomicParts(doc.Scene().Parts, func(p *model.CompositePart) {
		if p.ID == "fw" {
			fw = p.Geom
		}
	})
	if fw == nil {
		t.Fatal("missing firewall geometry")
	}
	origin := *fw
	want := render.RenderScene(doc).Routes
	if len(want) != 3 {
		t.Fatalf("got %d routes", len(want))
	}
	for _, delta := range []float64{-1e-12, -1e-13, 1e-13, 1e-12} {
		fw.W, fw.D = origin.W+delta, origin.D-delta
		got := render.RenderScene(doc).Routes
		if len(got) != len(want) {
			t.Fatal("lost route")
		}
		for i, route := range got {
			if len(route.World) < 2 || !slices.Equal(route.World, want[i].World) {
				t.Fatalf("route %d changed at size delta %g: %v vs %v", i, delta, route.World, want[i].World)
			}
		}
	}
}
