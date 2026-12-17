package migrations

import "embed"

// FS embeds all SQL migration files so the compiled binary can run migrations
// without external SQL files on the target host.
//
//go:embed *.sql
var FS embed.FS
