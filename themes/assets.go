// Package themes owns the built-in theme source files.
package themes

import "embed"

// Files contains the named YAML themes.
//
//go:embed *.yaml
var Files embed.FS
