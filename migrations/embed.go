package migrations

import "embed"

// Files contains only non-destructive migrations applied by the API at startup.
//
//go:embed auto/*.up.sql
var Files embed.FS
