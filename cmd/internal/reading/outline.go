package reading

import (
	"bytes"
	"html/template"

	iso "github.com/NexusFox88/iso-topology"
)

// The outline describes the model in source order, independently of whether
// geometric detail views passed their width checks. Preserve parallel edges.
type outlineNode struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Parent string `json:"parent,omitempty"`
}
type outlineEdge struct {
	Index int    `json:"index"`
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label,omitempty"`
	Arrow string `json:"arrow,omitempty"`
}
type outlineData struct {
	Version int           `json:"version"`
	Model   string        `json:"model_sha256"`
	Nodes   []outlineNode `json:"nodes"`
	Edges   []outlineEdge `json:"edges"`
}

func outline(doc *iso.Document, model string) outlineData {
	d := outlineData{1, model, []outlineNode{}, []outlineEdge{}}
	var walk func([]*iso.CompositePart, string)
	walk = func(parts []*iso.CompositePart, parent string) {
		for _, p := range parts {
			if p == nil {
				continue
			}
			d.Nodes = append(d.Nodes, outlineNode{p.ID, p.Label, parent})
			walk(p.Parts, p.ID)
		}
	}
	root := doc.Scene()
	walk(root.Parts, "")
	for i, c := range root.Connectors {
		if c != nil {
			d.Edges = append(d.Edges, outlineEdge{i, c.From, c.To, c.Label, c.Arrow})
		}
	}
	return d
}
func (d outlineData) page() ([]byte, error) {
	var buf bytes.Buffer
	names := make(map[string]string, len(d.Nodes))
	for _, node := range d.Nodes {
		names[node.ID] = node.Name
	}
	err := outlineTemplate.Execute(&buf, struct {
		outlineData
		Names map[string]string
	}{d, names})
	return buf.Bytes(), err
}

var outlineTemplate = template.Must(template.New("outline").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Diagram outline</title><style>
:root{color-scheme:light dark;--bg:#fafbfe;--fg:#0c182b;--ink:#244fc5;--dim:#485875;--line:#d2dae7}
@media(prefers-color-scheme:dark){:root{--bg:#090b10;--fg:#f1f4fd;--ink:#9bbafa;--dim:#acb7cb;--line:#283144}}
body{font:16px/1.55 system-ui;background:var(--bg);color:var(--fg);margin:auto;padding:clamp(16px,4vw,52px);max-width:48rem;overflow-wrap:anywhere}
nav,li{display:flex;align-items:baseline;flex-wrap:wrap;gap:4px 1em}nav{justify-content:space-between}
a{color:var(--ink);padding:10px 0;text-underline-offset:4px}a:focus-visible{outline:2px solid;outline-offset:3px}
h1{font-size:clamp(1.7rem,5vw,2.25rem);letter-spacing:-.04em;margin:1em 0 0}h2{font-size:1.2rem;margin:1.6em 0 .5em}
p{margin:.45em 0;color:var(--dim)}ol{padding:0;list-style:none}li{min-height:26px;padding:10px 0;border-top:1px solid var(--line)}
code,small{font:14px/1.5 ui-monospace,monospace;color:var(--dim)}small{margin-left:auto}
li>*{min-width:0}strong{font-weight:600}li span{color:var(--ink)}.member{padding-left:1em}
</style><main>
<nav><a href="../topology.svg">Full diagram ↗</a><a href="../project.isotopo.json" download>Download project ↓</a></nav>
<h1>Diagram outline</h1><p>Labels and connections reflect the saved project. Counts refer to that snapshot.</p>
<h2>Connections ({{len .Edges}})</h2><ol role="list">{{range .Edges}}
<li data-edge="{{.Index}}"><div><strong>{{or (index $.Names .From) .From}}</strong> <span>{{if eq .Arrow "none"}}—{{else}}→{{end}}</span> <strong>{{or (index $.Names .To) .To}}</strong>{{if .Label}} · {{.Label}}{{end}}</div>
<small>{{.From}} {{if eq .Arrow "none"}}—{{else}}to{{end}} {{.To}}</small></li>{{end}}</ol>
<h2>Nodes ({{len .Nodes}})</h2><ol role="list">{{range .Nodes}}
<li data-node="{{.ID}}"{{if .Parent}} class="member"{{end}}><strong>{{or .Name .ID}}</strong><small>{{if .Parent}}{{.Parent}} / {{end}}{{.ID}}</small></li>{{end}}</ol>
</main></html>`))
