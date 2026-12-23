package main

import (
	"context"
	"fmt"
	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"os"
	"path/filepath"
	"strings"
)

// loadDocument routes the input through the right parser based on file
// extension. YAML/JSON go through the composite parser directly; .d2 is
// compiled + auto-laid-out by d2lib first, then translated to a
// composite document. The layout engine comes from the --layout CLI
// flag (default dagre).
func loadDocument(lang string, data []byte) (*isotopo.Document, error) {
	engine := isotopo.LayoutDagre
	if flagLayout == "elk" {
		engine = isotopo.LayoutELK
	}
	return isotopo.LoadInput(context.Background(), lang, data, engine)
}

// Unwrap a Studio project before choosing a parser. A project is a pair of
// authored source and layout history, not a JSON topology.
func decodeInput(path string, data []byte) (string, string, []byte, *isotopo.LayoutState, error) {
	if !isStudioProject(path) {
		lang, ext := classifyInput(path)
		return lang, ext, data, nil, nil
	}
	project, err := isotopo.ParseDesignProject(data)
	if err != nil {
		return "", "", nil, nil, err
	}
	return project.Format, "." + project.Format, []byte(project.Source), &project.State, nil
}

// Resolve a saved design before any view override. The resolved document is
// for observation only. Never serialize its offsets into the authored source.
func loadView(path string, data []byte) (*isotopo.Document, string, []byte, *isotopo.LayoutState, error) {
	lang, _, source, state, err := decodeInput(path, data)
	if err != nil {
		return nil, "", nil, nil, err
	}
	doc, err := loadDocument(lang, source)
	if err == nil && state != nil {
		design, e := isotopo.DesignScene(doc, isotopo.DesignOptions{Previous: state})
		if e != nil {
			return nil, "", nil, nil, e
		}
		doc, state = editing.DesignViewDocument(design, ""), &design.State
	}
	return doc, lang, source, state, err
}

// classifyInput maps an input path to (sourceLang, fileExtension). The
// language drives loadDocument; the extension drives the
// `topology.<ext>` source-copy filename so users can re-render later.
func classifyInput(path string) (lang, ext string) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".d2":
		return "d2", ".d2"
	case ".json":
		return "json", ".json"
	default:
		return "yaml", ".yaml"
	}
}

func writeFile(path string, data []byte) error {
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
