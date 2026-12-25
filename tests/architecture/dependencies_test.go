package architecture_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Explicit boundaries, rather than an import snapshot: lower layers cannot
// call rendering, diagnosis, editing, or report coordination. Parse all files
// so native-only and WASM-only implementations receive the same checks.
func TestInternalDependencyDirection(t *testing.T) {
	allowed := map[string]string{
		"motion":      "model",
		"model":       "",
		"geometry":    "",
		"svgdoc":      "",
		"typography":  "",
		"d2input":     "",
		"raster":      "",
		"nodecraft":   "",
		"brand":       "",
		"provider":    "brand",
		"style":       "model geometry brand",
		"scene":       "model geometry typography style",
		"input":       "model style d2input provider",
		"catalog":     "model input style",
		"quality":     "geometry scene typography",
		"layout":      "model geometry scene d2input",
		"routing":     "model geometry scene style typography quality",
		"render":      "motion model geometry scene style typography quality svgdoc layout routing",
		"diagnostics": "model geometry scene style typography quality svgdoc layout routing render input catalog d2input",
		"editing":     "model geometry scene style typography quality layout routing render input catalog d2input diagnostics provider",
		"engine":      "model geometry scene style typography quality svgdoc layout routing render input catalog d2input diagnostics editing",
	}
	const prefix = "github.com/NexusFox88/iso-topology/"
	err := filepath.WalkDir("../../internal", func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		owner := filepath.Base(filepath.Dir(path))
		permitted, ok := allowed[owner]
		if !ok {
			t.Errorf("%s: declare the new domain's dependency boundary", path)
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if imported == strings.TrimSuffix(prefix, "/") || strings.HasPrefix(imported, prefix+"cmd/") {
				t.Errorf("%s: internal domain must not import public facade or command %s", path, imported)
			}
			if owner == "diagnostics" && imported == prefix+"yamledit" {
				t.Errorf("%s: diagnostics must observe data, not perform source edits", path)
			}
			if !strings.HasPrefix(imported, prefix+"internal/") {
				continue
			}
			dependency := strings.TrimPrefix(imported, prefix+"internal/")
			if !strings.Contains(" "+permitted+" ", " "+dependency+" ") {
				t.Errorf("%s: %s must not depend on %s; move the shared contract to its lower owner", path, owner, dependency)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
