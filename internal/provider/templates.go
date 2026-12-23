package provider

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed templates/*.yaml
var templates embed.FS

func Templates() []string {
	files, _ := templates.ReadDir("templates")
	names := make([]string, 0, len(files))
	for _, f := range files {
		names = append(names, strings.TrimSuffix(f.Name(), ".yaml"))
	}
	return names
}

func Template(id string) (string, error) {
	if key.MatchString(id) {
		b, err := templates.ReadFile("templates/" + id + ".yaml")
		if err == nil {
			return string(b), nil
		}
	}
	return "", fmt.Errorf("unknown template %q; list templates with isotopo cloud template", id)
}
