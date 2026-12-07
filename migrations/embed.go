package migrations

import "embed"

// Files embeds all SQL migration files into the compiled binary.
//
//go:embed *.sql
var Files embed.FS
