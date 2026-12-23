package hub

import "embed"

//go:embed all:dist
var embeddedUI embed.FS
