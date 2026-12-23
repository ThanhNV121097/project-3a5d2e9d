// Package migrations holds the schema as timestamped .up.sql/.down.sql pairs.
// The server applies every pending .up.sql in filename order on boot
// (internal/db.Migrate); the embed sits here because a //go:embed pattern is
// resolved relative to the file that declares it.
package migrations

import "embed"

// FS is every migration file.
//
//go:embed *.sql
var FS embed.FS
