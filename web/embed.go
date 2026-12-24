// Package web holds the built frontend.
package web

import "embed"

// Dist is empty until `npm run build` has run.
//
//go:embed all:dist
var Dist embed.FS
