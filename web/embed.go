// Package web holds the built frontend, and the languages it shares with the
// server.
package web

import "embed"

// Dist is empty until `npm run build` has run.
//
//go:embed all:dist
var Dist embed.FS

// Languages is a JSON object with the code and name of every language of the
// interface. Card sets can use the same ones.
//
//go:embed src/languages.json
var Languages []byte
