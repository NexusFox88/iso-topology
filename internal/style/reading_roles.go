package style

import (
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

// StyleReadingRoles adds generic marks to unstyled cards in the built-in
// presentation. The source inventory and explicit icons remain authoritative.
func StyleReadingRoles(d *model.Document) {
	if d == nil || d.Scene() == nil || d.Canvas == nil || d.Theme == nil {
		return
	}
	dark := PlanIsDark(d.Canvas.Background)
	isGlass := d.Theme.Use == "navy-glass"
	clean := d.Theme.Use == "clean-light"
	paper := d.Theme.Use == "handdrawn-paper"
	if !(clean || isGlass || paper) {
		return
	}
	root := d.Scene()
	in, out := map[string]int{}, map[string]int{}
	for _, c := range root.Connectors {
		out[model.ConnectorTarget(c.From)]++
		in[model.ConnectorTarget(c.To)]++
	}
	for _, parent := range root.Parts {
		for _, p := range readingCards(parent) {
			if !*model.CompositePartInferredCard(p) {
				continue
			}
			if len(p.Parts) > 0 {
				if isGlass {
					readingSurface(p, "#172D46", "#0C1629", "#0A1120", "#10233D", "#3B5F86", "#C0E0FF")
				}
				continue
			}
			if paper {
				if model.UsesAutomaticPorts(d.Canvas) && p.Icon == "" {
					switch {
					case p.Shape == "cylinder":
						readingSurface(p, "#DFF0E5", "#B7DBCD", "#609685", "#8AB5A6", "#326856", "#193B37")
					case in[p.ID] == 0 && out[p.ID] > 0:
						readingSurface(p, "#F8DFD1", "#EAB29A", "#AA6F53", "#C88C6D", "#83472B", "#402719")
					}
				}
				if p.Role == "hero" && p.Shape == "rectangle" {
					readingSurface(p, "#FFD480", "#F8B64C", "#B36E28", "#D19042", "#B87C3E", "#29231A")
					if model.UsesAutomaticPorts(d.Canvas) && p.Icon == "" {
						// A fine page edge follows the side plane, away from ink.
						readingEdge(p, "right", model.FaceDetail{Kind: "divider", X: .04, Y: .45, W: .92, H: .05, Stroke: "#945529", StrokeWidth: 1.6})
					}
				}
				if p.Shape == "cylinder" && p.Icon != "" {
					p.Geom.W, p.Geom.D = 252, 252
				}
				continue
			}
			a, b := in[p.ID], out[p.ID]
			hint := neutralGlyph(p.Label)
			// A reply does not turn the client into a processing step.
			// Use degree only as a fallback when the role is unknown.
			stableRole := !model.UsesAutomaticPorts(d.Canvas) || (clean && p.Role != "hero")
			if stableRole && (hint == "browser" || hint == "user") {
				a, b = 0, 1
			}
			if stableRole && (hint == "model" || hint == "chart") {
				a, b = 1, 0
			}
			long := len([]rune(p.Label)) > 10
			if !long && len([]rune(p.Label)) >= 7 && p.Shape == "rectangle" && p.Icon == "" {
				p.Geom.W, p.Geom.D = 222, 176
			}

			glyph := ""
			if p.Shape == "cylinder" {
				glyph = "database"
				if clean {
					readingSurface(p, "#C1F3EE", "#89DBDA", "#36828F", "#57B1BA", "#347F8C", "#0C3A47")
				}
				if isGlass {
					readingSurface(p, "#16484F", "#0F303B", "#0A2029", "#103842", "#346872", "#DCFFFA")
				}
			} else if p.Shape == "rectangle" {
				glyph = "gear"
				switch {
				case a+b >= 3:
					glyph = "graph"
				case a == 0 && b > 0:
					glyph = "layers"
				case b == 0 && a > 0:
					glyph = "cpu"
				case a == 0 && b == 0:
					glyph = ""
				}
				if clean && p.Icon == "" {
					switch {
					case a+b >= 3:
						readingSurface(p, "#3969E3", "#143BA3", "#0C2779", "#254EBD", "#294C9E", "#FFFFFF")
					case a == 0 && b > 0:
						readingSurface(p, "#273F62", "#13243F", "#0B1C32", "#1A3152", "#0C2447", "#FFFFFF")
					case b == 0 && a > 0:
						readingSurface(p, "#EBE8FF", "#C1CCFF", "#687DC1", "#91A5EB", "#7086C8", "#212B60")
					default:
						readingSurface(p, "#FFFFFF", "#DBE9FF", "#93AED2", "#B6CCE9", "#94ABCB", "#17375D")
					}
				} else if isGlass && p.Icon == "" && model.UsesAutomaticPorts(d.Canvas) {
					glassCard(p, a, b)
				} else if isGlass && p.Icon == "" {
					readingSurface(p, "#294E81", "#122B54", "#0D1A38", "#193564", "#44668F", "#F1F7FF")
				}
			}
			if model.UsesAutomaticPorts(d.Canvas) && p.Icon == "" && p.Shape == "rectangle" {
				switch {
				case hint == "queue":
					dye := "#71E7CA"
					if clean {
						dye = "#19547C"
					}
					readingEdge(p, "left", model.FaceDetail{Kind: "slots", Count: 3, X: .1, Y: .16, W: .8, H: .68, Fill: dye})
				case p.Role == "hero" && isGlass:
					readingEdge(p, "left", model.FaceDetail{Kind: "inset", X: .09, Y: .27, W: .82, H: .46, Fill: "#081F4B", Radius: .25},
						model.FaceDetail{Kind: "inset", X: .12, Y: .39, W: .58, H: .22, Fill: "#85E6FF", Radius: .2})
				case p.Role == "hero" && clean:
					readingEdge(p, "left", model.FaceDetail{Kind: "divider", X: .08, Y: .37, W: .84, H: .2, Stroke: "#789BFF", StrokeWidth: 2.5})
				case isGlass && a == 0 && b > 0:
					readingEdge(p, "right", model.FaceDetail{Kind: "inset", X: .16, Y: .32, W: .68, H: .36, Fill: "#A897DF"})
				}
			}
			if hint != "" && p.Shape == "rectangle" {
				glyph = hint
			}
			if model.UsesAutomaticPorts(d.Canvas) && clean && p.Icon == "" && p.Shape == "rectangle" && p.Role == "hero" {
				p.Style.Text.Weight = "700"
			}
			if p.Icon == "" && glyph != "" && !long && d.Canvas.IconMode == "" && !*model.NoReadingMark(p) {
				color := strings.TrimPrefix(p.Style.Text.Color, "#")
				if len(color) != 6 {
					color = "17375D"
					if dark {
						color = "F1F7FF"
					}
				}
				p.Icon = "iso://glyph/" + glyph + "/" + color
				*model.ReadingMark(p) = true
			}
		}
	}
}

// Only decorate a surface chosen by the automatic palette. The authored
// material and any explicit face details take precedence.
func readingEdge(p *model.CompositePart, side string, marks ...model.FaceDetail) {
	if p.Style.Faces != nil && p.Style.Faces[side] == nil {
		var fx model.Effects
		if p.Style.Effects != nil {
			fx = *p.Style.Effects
		}
		if fx.FaceSplit != nil && !*fx.FaceSplit {
			return
		}
		split := true
		fx.FaceSplit = &split
		p.Style.Effects = &fx
		p.Style.Faces[side] = &model.FaceStyle{Details: marks}
	}
}

func readingSurface(p *model.CompositePart, from, to, left, right, rim, ink string) {
	color := model.ColorStop{Offset: 1, Color: to}
	p.Style.Palette = &model.Palette{Top: from, Left: left, Right: right}
	p.Style.Faces = map[string]*model.FaceStyle{"top": {Fill: &model.FillSpec{Kind: "linearGradient", Angle: 120, Stops: []model.ColorStop{{Color: from}, color}}}}
	p.Style.Stroke = &model.Stroke{Color: rim}
	p.Style.Text.Color = ink
}

// Only generic vocabulary maps to local, unbranded glyphs. Compound names
// and unfamiliar products never trigger a vendor lookup.
func neutralGlyph(name string) string {
	for _, v := range strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return strings.ContainsRune(" -_/()（）", r)
	}) {
		if len([]rune(v)) > 2 {
			v = strings.TrimSuffix(v, "服务")
		}
		// Ignore a generic Chinese category prefix, while keeping whole
		// Latin tokens to avoid accidental substring matches.
		for _, ending := range []string{"检索", "看板", "审核", "文档", "上传", "搜索", "网关", "用户", "报表"} {
			if strings.HasSuffix(v, ending) {
				v = ending
				break
			}
		}
		switch v {
		case "browser", "web", "网页", "客户端":
			return "browser"
		case "user", "用户":
			return "user"
		case "model", "模型", "大模型", "llm":
			return "model"
		case "api", "gateway", "网关":
			return "globe"
		case "report", "metrics", "dashboard", "报表", "看板":
			return "chart"
		case "worker", "compute", "processor", "处理器":
			return "cpu"
		case "vector", "向量", "向量化":
			return "vector"
		case "search", "retrieval", "检索", "搜索":
			return "search"
		case "order", "orders", "订单":
			return "doc"
		case "product", "catalog", "商品":
			return "layers"
		case "queue", "broker", "队列":
			return "queue"
		case "review", "moderation", "审核":
			return "shield"
		case "document", "upload", "文档", "上传":
			return "doc"
		}
	}
	return ""
}
func readingCards(p *model.CompositePart) []*model.CompositePart {
	parts := []*model.CompositePart{p}
	for _, child := range p.Parts {
		parts = append(parts, readingCards(child)...)
	}
	return parts
}
