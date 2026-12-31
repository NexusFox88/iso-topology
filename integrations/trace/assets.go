// Package trace bundles the JavaScript trace adapter for the CLI and local Studio.
package trace

import "embed"

// Files contains the adapter, without examples or user input.
//
//go:embed *.js cli.mjs package.json
var Files embed.FS
