// Package reading writes optional, same-source detail artifacts alongside a
// complete overview and project. It does not modify the authored graph/state.
package reading

import (
	"encoding/json"
	"fmt"
	iso "github.com/NexusFox88/iso-topology"
	"os"
	"path/filepath"
	"strings"
)

func Write(out string, bundle iso.ReadingBundle, doc *iso.Document) ([]string, error) {
	dir := filepath.Join(out, "reading")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	var paths []string
	write := func(name string, data []byte) error {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0644); err != nil {
			return err
		}
		paths = append(paths, path)
		return nil
	}
	var index strings.Builder
	fmt.Fprintf(&index, "# Reading views\n\n[Complete overview](../topology.svg) · [Editable project](../project.isotopo.json)\n\nTarget width: %.0fpx. Coverage complete: **%t**. These views supplement the full graph; they do not replace it.\n\n", bundle.Width, bundle.Complete)
	if doc != nil {
		list := outline(doc, bundle.ModelSHA256)
		page, err := list.page()
		if err != nil {
			return nil, err
		}
		data, err := json.MarshalIndent(list, "", "  ")
		if err != nil {
			return nil, err
		}
		if err = write("outline.json", data); err != nil {
			return nil, err
		}
		if err = write("index.html", page); err != nil {
			return nil, err
		}
		index.WriteString("[Read nodes and connections](index.html) · [Structured outline](outline.json)\n\n")
	}
	for _, v := range bundle.Views {
		if err := write(v.ID+".svg", []byte(v.SVG)); err != nil {
			return nil, err
		}
		fmt.Fprintf(&index, "- [%s](%s.svg): %s (%d connections).\n", v.ID, v.ID, strings.Join(v.Nodes, ", "), len(v.Edges))
	}
	if !bundle.Complete {
		fmt.Fprintf(&index, "\nUncovered nodes: %v. Uncovered connection indexes: %v.\n", bundle.UncoveredNodes, bundle.UncoveredEdges)
	}
	for _, limitation := range bundle.Limitations {
		fmt.Fprintf(&index, "\n%s\n", limitation)
	}
	index.WriteString("\n[Coverage and measured reports](coverage.json). Connection indexes refer to the complete source, including parallel connections.\n")
	encoded, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := write("coverage.json", encoded); err != nil {
		return nil, err
	}
	if err := write("README.md", []byte(index.String())); err != nil {
		return nil, err
	}
	return paths, nil
}
