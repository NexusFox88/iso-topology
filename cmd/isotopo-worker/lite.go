//go:build js && wasm && playgroundlite

package main

import "github.com/NexusFox88/iso-topology/internal/d2input"

func init() {
	needsFullEngine = func() bool { return d2input.NeedsFullEngine }
}
