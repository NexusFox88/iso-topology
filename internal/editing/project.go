package editing

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
)

// DesignProject is the portable source/state pair used by the browser and local
// Studio. Source remains verbatim DSL, not a serialization of resolved nodes.
type DesignProject struct {
	Version int                `json:"version"`
	Format  string             `json:"format,omitempty"`
	Source  string             `json:"source"`
	State   layout.LayoutState `json:"layout_state"`
}

func ParseDesignProject(data []byte) (DesignProject, error) {
	var p DesignProject
	if err := json.Unmarshal(data, &p); err != nil {
		return p, fmt.Errorf("project: %w", err)
	}
	if p.Version != 1 {
		return p, fmt.Errorf("unsupported project version %d", p.Version)
	}
	if p.Format == "" {
		p.Format = "yaml"
	}
	switch p.Format {
	case "yaml", "json", "d2":
	default:
		return p, fmt.Errorf("unsupported project format %q", p.Format)
	}
	if strings.TrimSpace(p.Source) == "" {
		return p, fmt.Errorf("project source must not be empty")
	}
	if err := layout.ValidateLayoutState(&model.Node{}, &p.State); err != nil {
		return p, fmt.Errorf("project: %w", err)
	}
	return p, nil
}
