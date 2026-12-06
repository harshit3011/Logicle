// Package content embeds the challenge files (content/<topic>/*.md), so the binary can seed a
// database without the repo checked out. Parsing and validation live in internal/content.
package content

import "embed"

// FS holds every <topic>/*.md file. The loader skips names starting with "_" or ".".
//
//go:embed */*.md
var FS embed.FS
