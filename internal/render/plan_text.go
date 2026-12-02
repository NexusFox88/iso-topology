package render

import (
	"fmt"
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/svgdoc"
)

func emitPlanLabel(sb *strings.Builder, p routing.PlanTextLayout, color string, fonts map[string]bool) {
	if !fonts[p.Font.Hash()] {
		sb.WriteString(p.Font.CSS())
		fonts[p.Font.Hash()] = true
	}
	anchor := "middle"
	if p.Left {
		anchor = "start"
	}
	fmt.Fprintf(sb, `<g data-plan-label="%d" data-plan-label-fit="%s">`, p.Record.PartIndex, p.Record.Status)
	for _, line := range p.Record.Lines {
		fmt.Fprintf(sb, `<text x="%.2f" y="%.2f" font-family="Source Sans Pro" font-size="%.2f" font-weight="%s" fill="%s" text-anchor="%s" xml:space="preserve" xml:lang="en" lang="en" style="white-space:pre;font-kerning:normal;font-variant-ligatures:normal">%s</text>`, line.X, line.Baseline, p.Record.FontSize, p.Record.FontWeight, svgdoc.PlanEsc(color), anchor, svgdoc.EscapeXML(line.Text))
	}
	sb.WriteString(`</g>`)
}
