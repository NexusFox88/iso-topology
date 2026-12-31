package style

import (
	"math"
	"strings"
	"unicode"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/iso25d"
	"github.com/NexusFox88/iso-topology/textmetrics"
)

// FitReadingFaces budgets for the widest authored line, including mixed
// scripts, before the grid is occupied. Explicitly sized parts stay fixed.
func FitReadingFaces(d *model.Document, width float64, autoSize map[*model.CompositePart]bool) {
	grouped := false
	for _, root := range d.Scene().Parts {
		grouped = grouped || len(root.Parts) > 0
	}
	for _, root := range d.Scene().Parts {
		for _, p := range readingCards(root) {
			if len(p.Parts) > 0 {
				continue
			}
			if !*model.CompositePartInferredCard(p) && !autoSize[p] {
				if p.Style.Text.Orient == "" && (d.Theme.Text == nil || d.Theme.Text.Orient == "") && p.Geom != nil && p.Geom.W < 160 && p.Icon != "" && (strings.Contains(p.Label, "\n") || textmetrics.TextPx(p.Label, 1, .57) > 5) {
					p.Style.Text.Orient = "screen"
				}
				continue
			}
			if *model.CompositePartInferredCard(p) && d.Canvas.IconMode == "" && !*model.NoReadingMark(p) && (p.Icon == "" || *model.ReadingMark(p)) {
				if mark := cardMark(p.Label); mark != "" {
					p.Icon = mark
					*model.ReadingMark(p) = true
				}
			}
			if builtinIconNoSuffix(p.Icon) {
				eff := ResolveStyleWithRole(d.Theme, p.Shape, p.Role, p.Preset, p.Style)
				if lum, ok := LumOf(TopFillColor(eff)); ok && lum < .18 {
					p.Icon += "/light"
				}
			}
			lines := strings.Split(strings.Replace(p.Label, "（", "\n（", 1), "\n")
			advance := 0.
			for _, s := range lines {
				advance = max(advance, textmetrics.TextPx(s, 1, .57))
			}
			if grouped && p.Shape == "cylinder" && width >= 1280 && advance >= 3.5 {
				p.Geom.W, p.Geom.D = max(262, p.Geom.W), max(262, p.Geom.D)
			}
			if width >= 1280 || !grouped {
				if p.Shape == "rectangle" {
					p.Geom.W = max(p.Geom.W, min(256, math.Ceil(advance*36+24)))
					if len(lines) > 1 || advance > 6 {
						p.Geom.D = max(p.Geom.D, 218)
					}
				}
				continue
			}
			if p.Shape == "rectangle" {
				p.Geom.W = max(p.Geom.W, min(256, math.Ceil(advance*41+28)))
				if p.Role == "hero" && *model.CompositePartInferredCard(p) && (p.Icon == "" || *model.ReadingMark(p)) {
					// A high-degree tile has the larger type of a heading.
					p.Geom.W = max(p.Geom.W, min(258, math.Ceil(advance*47+30)))
				}
				if advance >= 3.5 {
					p.Geom.D = max(p.Geom.D, 174)
				}
				if len(lines) > 1 || advance > 6 {
					p.Geom.D = max(p.Geom.D, 218)
					if p == root && len(lines) > 1 {
						p.Geom.W = max(p.Geom.W, 288)
						p.Geom.D = max(p.Geom.D, 274)
					}
				}
			} else if p.Shape == "cylinder" && advance > 2.5 {
				p.Geom.W, p.Geom.D = max(288, p.Geom.W), max(288, p.Geom.D)
			} else if p.Shape == "hexagon" && advance > 3 {
				p.Geom.W, p.Geom.D = max(214, p.Geom.W), max(186, p.Geom.D)
			}
		}
	}
}

// cardMark recognises a single named component. A boundary qualifier is
// metadata, not part of the product name. Do not guess from substrings.
func cardMark(label string) string {
	words := strings.Fields(label)
	if len(words) == 0 {
		return ""
	}
	if len(words) > 1 {
		switch strings.ToLower(words[0]) {
		case "external", "internal", "外部", "内部":
			words = words[1:]
			label = strings.Join(words, " ")
		}
	}
	name := strings.ToLower(words[0])
	glyph := ""
	switch name {
	case "code", "repo", "repository", "source":
		glyph = "code"
	case "shell", "terminal", "console":
		glyph = "terminal"
	case "coding", "assistant", "bot":
		glyph = "cpu"
	case "developer", "operator":
		glyph = "user"
	case "pull", "pr", "merge", "agent", "branch", "负载均衡":
		glyph = "graph"
	case "cdn", "internet":
		glyph = "globe"
	case "payment", "支付服务":
		glyph = "shield"
	case "storage", "对象存储":
		glyph = "cloud"
	}
	if glyph == "" {
		glyph = neutralGlyph(label)
	}
	if glyph != "" && iso25d.KnownIsoIconURI("iso://glyph/"+glyph) {
		return "iso://glyph/" + glyph
	}
	for _, w := range words[1:] {
		if strings.ContainsAny(w, "+/&") || strings.ToLower(w) != strings.ToUpper(w) {
			return ""
		}
	}
	// Catalog slugs include ordinary words such as "box" and "line".
	// Infer only recognized software names. Explicit icons still have
	// access to the full catalog.
	if !iso25d.KnownIsoIconURI("iso://brand/" + name) {
		switch name {
		case "grafana", "prometheus", "stripe", "datadog", "cloudflare", "fastly", "nginx", "traefik", "gitlab", "bitbucket", "jenkins", "elasticsearch", "rabbitmq", "mongodb", "clickhouse", "duckdb", "snowflake", "databricks", "vaultwarden", "opentelemetry", "fluentbit", "grafanaloki", "sqlite", "supabase", "netlify", "vercel", "terraform", "consul", "envoyproxy", "apachekafka":
		default:
			return ""
		}
	}
	uri := "iso://si/" + name
	if iso25d.KnownIsoIconURI(uri) {
		return uri
	}
	if iso25d.KnownIsoIconURI("iso://brand/"+name) && iso25d.KnownIsoIconURI("iso://si/apache"+name) {
		return "iso://si/apache" + name
	}
	return ""
}

// BalanceDiskLabel keeps whole ideographs on balanced lines when the
// inscribed square would otherwise squeeze the entire word to one line.
func BalanceDiskLabel(label string, diameter, em float64) (string, bool) {
	runes := []rune(label)
	if len(runes) < 3 || em <= 0 || textmetrics.TextPx(label, em, .57) <= diameter*.61 {
		return label, false
	}
	for _, r := range runes {
		if !unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
			return label, false
		}
	}
	mid := (len(runes) + 1) / 2
	return string(runes[:mid]) + "\n" + string(runes[mid:]), true
}
