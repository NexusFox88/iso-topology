// export emits editable YAML templates from the gallery's maintained sources.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/provider"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	var cases []struct{ ID, Source string }
	b, err := os.ReadFile("tools/gallery/catalog.json")
	must(err)
	must(json.Unmarshal(b, &cases))
	out := map[string]string{}
	for _, c := range cases {
		src, err := os.ReadFile(c.Source)
		must(err)
		ext := filepath.Ext(c.Source)
		if ext == ".json" {
			var tree yaml.Node
			must(yaml.Unmarshal(src, &tree))
			var block func(*yaml.Node)
			block = func(n *yaml.Node) {
				n.Style = 0
				for _, child := range n.Content {
					block(child)
				}
			}
			block(&tree)
			src, err = yaml.Marshal(&tree)
			must(err)
		} else if ext == ".d2" {
			doc, err := iso.LoadInput(context.Background(), "d2", src, iso.LayoutDagre)
			must(err)
			src, err = yaml.Marshal(doc)
			must(err)
		}
		out[c.ID] = string(src)
	}
	for _, name := range provider.Templates() {
		src, err := provider.Template(name)
		must(err)
		out["cloud/"+name] = project([]byte(src))
	}
	for _, dir := range []string{"field-notes", "solutions"} {
		files, err := filepath.Glob("docs/assets/" + dir + "/*.yaml")
		must(err)
		for _, file := range files {
			src, err := os.ReadFile(file)
			must(err)
			name := strings.TrimSuffix(filepath.Base(file), ".yaml")
			out[dir+"/"+name] = project(src)
		}
	}
	b, err = json.Marshal(out)
	must(err)
	fmt.Println(string(b))
}

func project(src []byte) string {
	doc, err := iso.ParseYAML(src)
	must(err)
	result, err := iso.DesignScene(doc, iso.DesignOptions{Width: 960})
	must(err)
	data, err := editing.PortableServiceSource("yaml", src)
	must(err)
	project, err := json.MarshalIndent(iso.DesignProject{Version: 1, Format: "yaml", Source: string(data), State: result.State}, "", "  ")
	must(err)
	return string(project) + "\n"
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
