//go:build js && wasm && playgroundlite

package d2input

import (
	"context"
	"errors"

	"oss.terrastruct.com/d2/d2target"
)

// Only the small, first-load Playground worker uses this build. Its requests
// run synchronously. Discard the whole provisional result if the request
// reached D2, even when a caller would normally recover with another layout.
var NeedsFullEngine bool

func CompileD2(context.Context, string, LayoutEngine) (*d2target.Diagram, error) {
	NeedsFullEngine = true
	return nil, errors.New("loading full layout engine")
}
