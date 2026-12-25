package handoff

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"html/template"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
)

//go:embed locator.html
var locator string
var locatorPage = template.Must(template.New("locator").Parse(locator))

func (b *Bundle) locator(doc *model.Document, nodes map[string]bool, edges map[int]bool) error {
	suffix := ".svg"
	if len(edges) > 0 {
		suffix = "-focus.svg"
	}
	svg, continuous, err := render.TurnSVG(doc, string(b.Files["top"+suffix]), string(b.Files["iso"+suffix]), nodes, edges)
	// A static handoff remains available for split strokes or custom assets
	// that cannot be safely reused in a dynamic document.
	if err != nil || len(svg) > 8<<20 {
		return nil
	}
	if continuous {
		b.Files["turn.svg"] = []byte(svg)
	}
	_, script, _ := strings.Cut(locator, "<script>")
	script, _, _ = strings.Cut(script, "</script>")
	hash := sha256.Sum256([]byte(strings.ReplaceAll(script, "\r\n", "\n")))
	var buf bytes.Buffer
	data := struct {
		Content, Hash string
		Continuous    bool
		Inventory
	}{
		base64.StdEncoding.EncodeToString([]byte(svg)), base64.StdEncoding.EncodeToString(hash[:]), continuous, b.Manifest.Views["iso"].Inventory,
	}
	if err := locatorPage.Execute(&buf, data); err != nil {
		return err
	}
	b.Files["views.html"] = buf.Bytes()
	return nil
}
