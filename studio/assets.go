// Package studio owns the embedded, self-contained browser UI.
package studio

import "embed"

// Assets contains the shipped HTML, CSS and JavaScript, without generated copies.
//
//go:embed *.html *.css *.js
var Assets embed.FS
