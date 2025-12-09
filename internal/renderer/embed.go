// Package renderer provides documentation rendering capabilities.
package renderer

import (
	_ "embed"
)

//go:embed static/styles.css
var cssStyles string

//go:embed static/interactive.js
var jsInteractive string
