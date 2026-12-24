package migrations

import "embed"

// Files embeds versioned goose SQL migrations for optional startup migration.
//
//go:embed *.sql
var Files embed.FS
