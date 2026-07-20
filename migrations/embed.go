package migrations

import "embed"

// FS holds the SQL migration files, embedded so the server can run migrations
// without an external migrate CLI.
//
//go:embed *.sql
var FS embed.FS
