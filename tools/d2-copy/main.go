// Command d2-copy is a deliberately narrow experiment. Use the normal D2
// renderer for general input. This tool never writes to the original file.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"gopkg.in/yaml.v3"
)

// Keep the independent inventory small enough to verify every declaration.
// Do not feed imports, URLs or arbitrary D2 to the compiler through this path.
const id = `[a-z][a-z0-9_]*(?:\.[a-z][a-z0-9_]*)*`
const label = `(?: *: *([\pL\pN][\pL\pN _]*))?`

var node = regexp.MustCompile("^(" + id + ")" + label + "$")
var edge = regexp.MustCompile("^(" + id + ") *-> *(" + id + ")" + label + "$")

type link struct{ from, to, label string }
type inventory struct {
	names map[string]string
	links []link
}

func readInventory(source string) (inventory, error) {
	want := inventory{names: map[string]string{}}
	for i, raw := range strings.Split(source, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if m := edge.FindStringSubmatch(line); m != nil {
			want.links = append(want.links, link{m[1], m[2], m[3]})
			continue
		}
		m := node.FindStringSubmatch(line)
		if m == nil || want.names[m[1]] != "" {
			return want, fmt.Errorf("line %d: unsupported syntax or repeated ID", i+1)
		}
		name := m[2]
		if name == "" {
			name = m[1][strings.LastIndexByte(m[1], '.')+1:]
		}
		want.names[m[1]] = name
	}
	if len(want.names) == 0 {
		return want, fmt.Errorf("no nodes declared")
	}
	for key := range want.names {
		if dot := strings.LastIndexByte(key, '.'); dot >= 0 && want.names[key[:dot]] == "" {
			return want, fmt.Errorf("declare the parent of %s", key)
		}
	}
	for _, e := range want.links {
		if want.names[e.from] == "" || want.names[e.to] == "" {
			return want, fmt.Errorf("undeclared endpoint on %s -> %s", e.from, e.to)
		}
	}
	return want, nil
}

func endpoint(s string) string {
	if strings.Contains(s, ".") {
		return strconv.Quote(s)
	}
	return s
}

func (want inventory) verify(doc *iso.Document) error {
	scene := doc.Nodes["scene"]
	if len(doc.Nodes) != 1 || scene == nil || len(scene.Connectors) != len(want.links) {
		return fmt.Errorf("scene or edge count changed")
	}
	seen := map[string]bool{}
	var walk func([]*iso.CompositePart, string) error
	walk = func(parts []*iso.CompositePart, parent string) error {
		for _, p := range parts {
			actualParent := ""
			if dot := strings.LastIndexByte(p.ID, '.'); dot >= 0 {
				actualParent = p.ID[:dot]
			}
			if parent != actualParent || seen[p.ID] || want.names[p.ID] == "" || p.Label != want.names[p.ID] {
				return fmt.Errorf("ID, parent or label mismatch at %q", p.ID)
			}
			seen[p.ID] = true
			if err := walk(p.Parts, p.ID); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(scene.Parts, ""); err != nil {
		return err
	}
	if len(seen) != len(want.names) {
		return fmt.Errorf("node count changed")
	}
	for i, c := range scene.Connectors {
		e := want.links[i]
		if c.From != endpoint(e.from) || c.To != endpoint(e.to) || c.Label != e.label || c.Arrow != "triangle" {
			return fmt.Errorf("edge %d changed direction, endpoint, label or order", i+1)
		}
	}
	return nil
}

func convert(src []byte) (iso.DesignProject, error) {
	var out iso.DesignProject
	want, err := readInventory(string(src))
	if err != nil {
		return out, err
	}
	doc, err := iso.LoadInput(context.Background(), "d2", src, iso.LayoutDagre)
	if err != nil {
		return out, err
	}
	data, err := yaml.Marshal(doc)
	if err != nil {
		return out, err
	}
	copyDoc, err := iso.ParseYAML(data)
	if err != nil {
		return out, err
	}
	if err = want.verify(copyDoc); err != nil {
		return out, err
	}
	result, err := iso.DesignScene(copyDoc, iso.DesignOptions{})
	if err != nil {
		return out, err
	}
	for _, issue := range result.Issues {
		if issue.Severity == "error" {
			return out, fmt.Errorf("%s: %s", issue.Path, issue.Message)
		}
	}
	return iso.DesignProject{Version: 1, Format: "yaml", Source: string(data), State: result.State}, nil
}

func run(input, output string) error {
	source, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	project, err := convert(source)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(project, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.OpenFile(output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	_, err = file.Write(append(data, '\n'))
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(output)
	}
	return err
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: go run ./tools/d2-copy source.d2 new.isotopo.json")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "New YAML project with recomputed layout. Check spacing and routes in Studio.")
}
