package catalog

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/NexusFox88/iso-topology/iso25d"
)

type Match struct {
	Query  string   `json:"query"`
	Status string   `json:"status"`
	Values []string `json:"values,omitempty"`
	Hint   string   `json:"hint,omitempty"`
}

// Lookup resolves a bounded list against the installed build. Never use fuzzy
// matching to replace one product by a different company's logo.
func Lookup(section, query string) (string, error) {
	fields := strings.Split(query, ",")
	if len(fields) > 48 || len(query) > 4096 {
		return "", fmt.Errorf("capabilities: use up to 48 comma-separated terms (4096 bytes)")
	}
	matches := make([]Match, 0, len(fields))
	for _, field := range fields {
		term := strings.TrimSpace(field)
		if term == "" {
			return "", fmt.Errorf("capabilities: supply a comma-separated query for %s", section)
		}
		m := Match{Query: term, Status: "unknown"}
		switch section {
		case "icons":
			m = MatchIcon(term)
		case "themes":
			for _, v := range buildThemeCaps() {
				if strings.EqualFold(v.Name, term) {
					m.Values = []string{v.Name}
					m.Hint = v.Description
				}
			}
		case "shapes":
			for _, v := range buildShapeCaps() {
				for _, alias := range v.AcceptedAs {
					if strings.EqualFold(alias, term) {
						m.Values = []string{alias}
						m.Hint = v.Notes
					}
				}
			}
		default:
			return "", fmt.Errorf("unsupported lookup %q", section)
		}
		if m.Status == "unknown" && len(m.Values) > 0 {
			m.Status = "exact"
		}
		matches = append(matches, m)
	}
	b, err := json.Marshal(matches)
	return string(b), err
}

func MatchIcon(term string) Match {
	m := Match{Query: term, Status: "unknown", Hint: "Keep the label and role. Omit icon for the automatic symbol."}
	name := strings.ToLower(term)
	suffix := ""
	if strings.HasPrefix(name, "iso://") {
		if iso25d.KnownIsoIconURI(term) {
			return Match{Query: term, Status: "exact", Values: []string{term}}
		}
		parts := strings.Split(strings.TrimPrefix(term, "iso://"), "/")
		if len(parts) < 2 || len(parts) > 3 {
			return m
		}
		name = strings.ToLower(parts[1])
		if len(parts) == 3 {
			suffix = "/" + parts[2]
		}
	}
	if strings.ContainsAny(name, "/:") {
		return m
	}
	name = strings.NewReplacer(" ", "", "-", "", "_", "").Replace(name)
	// Simple Icons uses full product slugs for foundation projects.
	if !iso25d.KnownIsoIconURI("iso://si/"+name) && iso25d.KnownIsoIconURI("iso://brand/"+name) && iso25d.KnownIsoIconURI("iso://si/apache"+name+suffix) {
		m.Values = append(m.Values, "iso://si/apache"+name+suffix)
	}
	for _, family := range []string{"si", "glyph", "brand"} {
		uri := "iso://" + family + "/" + name + suffix
		if iso25d.KnownIsoIconURI(uri) {
			m.Values = append(m.Values, uri)
		}
	}
	if len(m.Values) > 0 {
		m.Status, m.Hint = "exact", ""
		if strings.HasPrefix(term, "iso://") {
			m.Status = "alternative"
			m.Hint = "Check the icon family before replacing."
		}
		if len(m.Values) > 1 {
			m.Status = "multiple"
			m.Hint = "Use si for a product, glyph for a concept."
		}
		return m
	}
	// Only offer an unbranded symbol for a named generic role. Never
	// reinterpret an explicit URI, a vendor name or a partial match.
	if !strings.HasPrefix(term, "iso://") {
		var glyph string
		switch name {
		case "cdn", "edge", "gateway", "internet":
			glyph = "globe"
		case "loadbalancer", "network", "router", "branch":
			glyph = "graph"
		case "server", "worker", "compute", "processor":
			glyph = "cpu"
		case "storage", "objectstorage", "bucket", "cache":
			glyph = "database"
		case "report", "dashboard", "metrics", "monitoring":
			glyph = "chart"
		case "file", "document", "order":
			glyph = "doc"
		case "service", "microservice", "job":
			glyph = "gear"
		}
		if glyph != "" && iso25d.KnownIsoIconURI("iso://glyph/"+glyph) {
			m.Status, m.Hint = "alternative", "Optional generic symbol for this role."
			m.Values = []string{"iso://glyph/" + glyph}
		}
	}
	return m
}
