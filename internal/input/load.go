package input

import (
	"context"
	"fmt"

	"github.com/MarkovWangRR/iso-topology/internal/d2input"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

// LoadInput parses diagram source of the given format ("yaml", "json",
// or "d2") into a Document. YAML and JSON parse directly; d2 compiles
// through the given layout engine (LayoutDagre when engine is empty)
// and translates the laid-out diagram.
func LoadInput(ctx context.Context, format string, data []byte, engine d2input.LayoutEngine) (*model.Document, error) {
	switch format {
	case "d2":
		if engine == "" {
			engine = d2input.LayoutDagre
		}
		diagram, err := d2input.CompileD2(ctx, string(data), engine)
		if err != nil {
			return nil, err
		}
		return Translate(diagram, model.DefaultRenderOpts()), nil
	case "yaml", "json", "":
		return Parse(data)
	default:
		return nil, fmt.Errorf("isotopo: unknown input format %q (yaml | json | d2)", format)
	}
}
