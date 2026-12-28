package render

import (
	"encoding/json"
	"fmt"
	"github.com/NexusFox88/iso-topology/internal/layout"
	"html"
	"path/filepath"
	"sort"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/studio"
	yaml "gopkg.in/yaml.v3"
)

// PartFragments returns one round-trip-able mini-Document per atomic
// part — in the same id-space as RenderParts. Each fragment is itself a
// valid isotopo Document with a single top-level node, so the user can
// drop it in a file and re-render it standalone via `isotopo render`.
// For composite scenes we lift each CompositePart up into its own Node
// (recursing into groups); for non-composite docs each top-level Node
// is its own fragment.
func PartFragments(doc *model.Document) map[string]*model.Document {
	out := make(map[string]*model.Document)
	for id, n := range doc.Nodes {
		if n.Shape != "composite" {
			out[id] = &model.Document{Assets: doc.Assets, Theme: doc.Theme, Nodes: map[string]*model.Node{id: n}}
			continue
		}
		scene.WalkAtomicParts(n.Parts, func(p *model.CompositePart) {
			sub := &model.Node{
				Shape: p.Shape, Appearance: p.Appearance,
				Geom:    p.Geom,
				Style:   p.Style,
				Label:   p.Label,
				Icon:    p.Icon,
				Content: p.Content,
			}
			out[p.ID] = &model.Document{
				Assets: doc.Assets,
				Theme:  doc.Theme,
				Nodes:  map[string]*model.Node{p.ID: sub},
			}
		})
	}
	return out
}

// MarshalFragmentYAML serializes a per-part fragment Document to YAML
// bytes suitable for writing to disk and re-rendering standalone.
func MarshalFragmentYAML(d *model.Document) ([]byte, error) {
	return yaml.Marshal(d)
}

// PartIDs returns the sorted id list of every atomic part in the
// document, matching the keys produced by RenderParts / PartFragments.
// v2 — recurses into groups so children show up in the gallery.
func PartIDs(doc *model.Document) []string {
	seen := map[string]struct{}{}
	for id, n := range doc.Nodes {
		if n.Shape != "composite" {
			seen[id] = struct{}{}
			continue
		}
		scene.WalkAtomicParts(n.Parts, func(p *model.CompositePart) {
			seen[p.ID] = struct{}{}
		})
	}
	out := make([]string, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// TopologyHTML wraps the topology SVG together with embed-ready snippets
// and the editable source DSL. The HTML is self-contained: a single
// file the user can open, copy embed code from, or hand to a designer.
//
// sourceLang is "yaml", "json", or "d2" — used only to label the source
// block. sourceText is the original DSL bytes; we drop them into a
// <textarea> with copy / download buttons so the user can iterate on
// the topology without losing fidelity to what produced this SVG.
var studioShell = studioAsset("studio.html")

var studioCSS = studioAsset("font.css") + "\n" + studioAsset("studio.css") + "\n" + studioAsset("workbench.css") + "\n" + studioAsset("review.css") + "\n" + studioAsset("motion.css")

var StudioJS = strings.Join([]string{
	studioAsset("file-binding.js"),
	studioAsset("host.js"),
	studioAsset("export.js"),
	studioAsset("studio.js"),
	studioAsset("review.js"),
	studioAsset("project-copy.js"),
	studioAsset("bundle.js"),
	studioAsset("motion.js"),
}, "\n")

var StudioSelectionJS = studioAsset("selection.js")

func TopologyHTML(svg, sourceText, sourceLang, sourceFilename string) string {
	// Assemble the Studio page from three embedded assets (studio/*.{html,css,js}):
	// first inline the CSS/JS into the shell, then fill in the per-render data.
	page := strings.NewReplacer("{{CSS}}", studioCSS, "{{JS}}", StudioSelectionJS+"\n"+StudioJS).Replace(studioShell)
	base := filepath.Base(sourceFilename)
	// The HTML parser discards the first LF in a textarea and folds literal
	// CRs. Keep the original text in defaultValue for lossless file saves.
	sourceHTML := strings.ReplaceAll(html.EscapeString(sourceText), "\r", "&#13;")
	if strings.HasPrefix(sourceHTML, "\n") {
		sourceHTML = "\n" + sourceHTML
	}
	return strings.NewReplacer(
		"{{LANG}}", html.EscapeString(sourceLang),
		"{{SVG}}", svg,
		"{{SRC}}", sourceHTML,
		"{{LANGQ}}", fmt.Sprintf("%q", sourceLang),
		"{{PATHQ}}", fmt.Sprintf("%q", sourceFilename),
		"{{FILE}}", html.EscapeString(base),
	).Replace(page)
}

// DesignTopologyHTML bootstraps explicit state without inserting JSON into executable script.
func DesignTopologyHTML(svg, sourceText, sourceLang, sourceFilename string, state layout.LayoutState) string {
	data, _ := json.Marshal(state)
	page := TopologyHTML(svg, sourceText, sourceLang, sourceFilename)
	return strings.Replace(page, "<script>", `<script type="application/json" id="design-state">`+string(data)+`</script><script>`, 1)
}

// NodeHTML wraps a single per-part SVG with its embed snippet and DSL
// fragment. The fragment is editable in the same way as the topology
// page — drop it into a YAML doc and render it standalone.
var nodeShell = studioAsset("node.html")

func NodeHTML(id, svg, yamlFragment string) string {
	return strings.NewReplacer(
		"{{BG}}", "#FAFAFB",
		"{{SVG}}", svg,
		"{{FRAG}}", html.EscapeString(yamlFragment),
		"{{ID}}", html.EscapeString(id),
	).Replace(nodeShell)
}

// NodesIndexHTML is a tiny gallery linking to every per-part page so
// users can browse the parts of a topology like a sticker sheet.
var nodesIndexShell = studioAsset("nodes-index.html")

func NodesIndexHTML(ids []string) string {
	var cards strings.Builder
	for _, id := range ids {
		fmt.Fprintf(&cards,
			`<a class="card" href="./%s.html"><h3>%s</h3><div class="stage"><img src="./%s.svg" alt="%s"/></div></a>`+"\n",
			id, html.EscapeString(id), id, html.EscapeString(id))
	}
	return strings.NewReplacer(
		"{{COUNT}}", fmt.Sprintf("%d", len(ids)),
		"{{CARDS}}", cards.String(),
	).Replace(nodesIndexShell)
}

// Asset names are fixed at build time; missing assets are a packaging error.
func studioAsset(name string) string {
	data, err := studio.Assets.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return string(data)
}
