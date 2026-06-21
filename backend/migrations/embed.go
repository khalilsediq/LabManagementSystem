// Package migrations embeds the Goose SQL migration files so the server binary
// can run migrations without the standalone goose CLI or the source tree being
// present. This is important for the fully-offline single-machine deployment
// target.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
