package integration_test

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/editing"
)

// Original service graphs exercise grouped traversal, fan-out, reverse links
// and a later, local insertion. IDs are unrelated to the layout algorithm.
func TestReadingPresentation(t *testing.T) {
	run := func(t *testing.T, source string, width float64, old *iso.LayoutState, edges, bends, cross int) iso.DesignResult {
		t.Helper()
		doc, e := iso.ParseYAML([]byte(source))
		if e != nil {
			t.Fatal(e)
		}
		before, _ := json.Marshal(doc)
		options := iso.DesignOptions{Width: width, Previous: old}
		if e = editing.RequestReadingGrid(&options); e != nil {
			t.Fatal(e)
		}
		r, e := iso.DesignScene(doc, options)
		if e != nil {
			t.Fatal(e)
		}
		after, _ := json.Marshal(doc)
		if string(before) != string(after) {
			t.Fatal("design mutated authored graph")
		}
		score := r.Report.Readability
		if score.Tunnels+score.Occlusions+score.BodyOcclusions+score.Overlaps > 0 || score.Crossings > cross || score.Bends > bends || len(r.Scene.Routes) != edges {
			t.Fatalf("incorrect geometry: %+v, routes %d", score, len(r.Scene.Routes))
		}
		if d := r.Report.Display; d == nil || d.Targets[0].MinimumEmPX < 12 {
			t.Fatalf("undersized type %+v", d)
		}
		for _, route := range r.Scene.Routes {
			if d := route.Drawing; d == nil || len(d.Points) < 2 || len(d.Arrow) != 3 {
				t.Fatalf("lost edge %d", route.Index)
			} else if d.Label != nil {
				if gap := diagnostics.LabelGap(d) * width / r.Report.Display.SVGWidth; gap > 4 {
					t.Errorf("edge %d: gap %.2f", route.Index, gap)
				}
			}
		}
		replay, e := iso.DesignScene(doc, iso.DesignOptions{Previous: &r.State})
		if e != nil || r.Scene.SVG != replay.Scene.SVG {
			t.Fatal("project reopen drift", e)
		}
		return r
	}
	t.Run("return and forward", func(t *testing.T) {
		r := run(t, buildReviewScene("handdrawn-paper", []string{"dev:Operator:person", "bot:Operator", "repo:State:cylinder", "model:Planner", "shell:Console", "patch:Patch"}, []string{"dev bot start", "bot repo read state", "bot model plan", "bot shell run checks", "shell bot results", "bot patch publish"}), 900, nil, 6, 7, 0)
		if len(r.State.Positions) != 6 {
			t.Fatal("missing standalone part")
		}
	})
	t.Run("dispatch", func(t *testing.T) {
		r := run(t, buildReviewScene("navy-glass", []string{
			"entry:接入:group fetch:入口:cloud mux:分发",
			"apps:集群:group find:查询 add:下单 bill:支付 profile:账户 worker:库存",
			"storage:持久层:group q:事件:cylinder db:主库:cylinder cache:缓存:cylinder blob:归档:cylinder",
			"watch:指标", "remote:银行",
		}, []string{"fetch mux TLS", "fetch blob 图片", "mux find", "mux add", "mux bill", "mux profile", "add q 事件", "q worker 消费", "apps db 读写", "apps cache 缓存", "bill remote 支付", "watch apps 指标"}), 1600, nil, 12, 18, 1)
		if len(r.State.Positions) != 16 {
			t.Fatal("missing grouped part")
		}
		checkReadingStretch(t, r, 4, 2)
	})
	t.Run("insert without moving siblings", func(t *testing.T) {
		groups := []string{"reader:使用者", "api:查询:group gate:网关 search:检索端 answer:生成器 index:索引", "persist:存储:group db:文档库:cylinder audit:统计", "jobs:批处理:group load:数据源 split:分块 encode:编码"}
		edges := []string{"reader gate HTTPS", "gate search", "search index 检索", "search answer 生成", "load split", "split encode", "encode db 入库", "index db 读取", "search audit 日志"}
		a := run(t, buildReviewScene("clean-light", groups, edges), 960, nil, 9, 8, 0)
		checkReadingStretch(t, a, 2, 1.8)
		groups[1] += " filter:审核"
		edges = append(edges[:4:4], append([]string{"answer filter 输出", "filter reader 返回"}, edges[4:]...)...)
		d := run(t, buildReviewScene("clean-light", groups, edges), 960, &a.State, 11, 12, 1)
		if len(d.State.Positions) != 14 {
			t.Fatal("missing part after insertion")
		}
		for key, p := range a.State.Positions {
			q, ok := d.State.Positions[key]
			if !ok || p.X != q.X || p.Y != q.Y || p.Z != q.Z {
				t.Errorf("moved %q", key)
			}
		}
		x, y := a.Report.Display, d.Report.Display
		if y.SVGWidth*y.SVGHeight > 1.25*x.SVGWidth*x.SVGHeight || d.Report.Readability.Length > 1.4*a.Report.Readability.Length {
			t.Errorf("insertion growth exceeded: %v → %v", a.Report.Readability, d.Report.Readability)
		}
	})
}
func checkReadingStretch(t *testing.T, r iso.DesignResult, index int, limit float64) {
	t.Helper()
	p := r.Scene.Routes[index].Drawing.Points
	dist := func(i, j int) float64 { return math.Hypot(p[i][0]-p[j][0], p[i][1]-p[j][1]) }
	length := 0.
	for j := 1; j < len(p); j++ {
		length += dist(j-1, j)
	}
	if ratio := length / dist(0, len(p)-1); ratio > limit {
		t.Errorf("route %d: %.4f times direct distance", index, ratio)
	}
}
func buildReviewScene(theme string, groups, edges []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "theme: {use: %s}\nnodes:\n  scene:\n    shape: composite\n    parts:\n", theme)
	for _, g := range groups {
		for j, part := range strings.Fields(g) {
			f := strings.Split(part, ":")
			shape := "rectangle"
			if len(f) == 3 {
				shape = f[2]
			}
			indent := "    "
			if j != 0 {
				indent += "  "
			}
			fmt.Fprintf(&b, "%s- id: %s\n%s  shape: %s\n%s  label: %s\n", indent, f[0], indent, shape, indent, f[1])
			if shape == "group" {
				b.WriteString("      parts:\n")
			}
		}
	}
	b.WriteString("    connectors:\n")
	for _, edge := range edges {
		f := strings.SplitN(edge, " ", 3)
		fmt.Fprintf(&b, "    - {from: %s, to: %s, routing: orthogonal, arrow: triangle", f[0], f[1])
		if len(f) == 3 {
			fmt.Fprintf(&b, ", label: %q", f[2])
		}
		b.WriteString("}\n")
	}
	return b.String()
}

func TestReadingNestedAndExplicitOptOut(t *testing.T) {
	const source = `nodes:
  scene:
    shape: composite
    parts:
    - id: system
      shape: group
      label: Customers
      parts:
      - id: team
        shape: group
        label: Applications
        parts:
        - {id: alpha, shape: rectangle, label: API, icon: ""}
        - {id: beta, shape: cylinder, label: Data}
    connectors:
    - {from: alpha, to: beta, arrow: triangle}
`
	doc, err := iso.ParseYAML([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	opts := iso.DesignOptions{}
	if err = editing.RequestReadingGrid(&opts); err != nil {
		t.Fatal(err)
	}
	r, err := iso.DesignScene(doc, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.State.Positions) != 4 || len(r.Scene.Routes) != 1 {
		t.Fatalf("incomplete group state: %+v", r.State)
	}
	view := editing.DesignViewDocument(r, "iso")
	children := view.Scene().Parts[0].Parts[0].Parts
	if children[0].Icon != "" || children[1].Icon == "" || doc.Scene().Parts[0].Parts[0].Parts[1].Icon != "" {
		t.Fatalf("icon ownership: %q %q", children[0].Icon, children[1].Icon)
	}
	opts.Previous = &r.State
	again, err := iso.DesignScene(doc, opts)
	if err != nil || again.Scene.SVG != r.Scene.SVG {
		t.Fatalf("nested replay changed: %v", err)
	}
}

func TestReadingLegacyStateIsExplicitlyUpgraded(t *testing.T) {
	old := iso.LayoutState{Version: 1, Presentation: "reading-v1", Purpose: "overview", DisplayWidth: 900}
	opts := iso.DesignOptions{Previous: &old}
	if err := editing.RequestReadingGrid(&opts); err != nil || opts.Previous.Presentation != "reading-v1" {
		t.Fatalf("legacy replay: %v", err)
	}
	opts.Reflow = true
	if err := editing.RequestReadingGrid(&opts); err != nil || opts.Previous.Presentation != "reading-v2" || old.Presentation != "reading-v1" {
		t.Fatalf("upgrade: %v", err)
	}
}
