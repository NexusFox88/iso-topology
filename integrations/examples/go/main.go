// Preview a saved project without persisting automatic layout.
package main

import (
	"fmt"
	"os"

	iso "github.com/NexusFox88/iso-topology"
)

func preview(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	project, err := iso.ParseDesignProject(data)
	if err != nil {
		return "", err
	}
	var doc *iso.Document
	switch project.Format {
	case "yaml":
		doc, err = iso.ParseYAML([]byte(project.Source))
	case "json":
		doc, err = iso.ParseJSON([]byte(project.Source))
	default:
		return "", fmt.Errorf("expected YAML or JSON")
	}
	if err != nil {
		return "", err
	}
	result, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &project.State})
	if err != nil {
		return "", err
	}
	if len(result.Scene.Errors) > 0 {
		return "", fmt.Errorf("render: %s", result.Scene.Errors[0].Message)
	}
	return result.Scene.SVG, nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./integrations/examples/go network.isotopo.json > preview.svg")
		os.Exit(2)
	}
	svg, err := preview(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err = fmt.Print(svg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
