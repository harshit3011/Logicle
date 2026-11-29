// Package migrations embeds the forward-only SQL migrations, applied in filename order.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
