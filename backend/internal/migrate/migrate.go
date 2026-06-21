// Package migrate wraps Goose (used as a library, not the CLI) to run the
// embedded versioned migrations against a *sql.DB. Running migrations from
// inside the server binary keeps the offline deployment to a single executable.
package migrate

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/pressly/goose/v3"

	"labms/migrations"
)

func provider(db *sql.DB) (*goose.Provider, error) {
	p, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		return nil, fmt.Errorf("build migration provider: %w", err)
	}
	return p, nil
}

// Up applies all pending migrations and returns a short human-readable summary.
func Up(ctx context.Context, db *sql.DB) (string, error) {
	p, err := provider(db)
	if err != nil {
		return "", err
	}
	results, err := p.Up(ctx)
	if err != nil {
		return "", fmt.Errorf("goose up: %w", err)
	}
	if len(results) == 0 {
		return "already up to date", nil
	}
	out := ""
	for _, r := range results {
		out += fmt.Sprintf("up   %d %s (%s)\n", r.Source.Version, r.Source.Path, r.Duration)
	}
	return out, nil
}

// DownOne rolls back the most recently applied migration.
func DownOne(ctx context.Context, db *sql.DB) (string, error) {
	p, err := provider(db)
	if err != nil {
		return "", err
	}
	r, err := p.Down(ctx)
	if err != nil {
		return "", fmt.Errorf("goose down: %w", err)
	}
	return fmt.Sprintf("down %d %s (%s)\n", r.Source.Version, r.Source.Path, r.Duration), nil
}

// Reset rolls every applied migration back to version 0 (each migration's Down
// runs, newest first). Used to verify full reversibility.
func Reset(ctx context.Context, db *sql.DB) (string, error) {
	p, err := provider(db)
	if err != nil {
		return "", err
	}
	results, err := p.DownTo(ctx, 0)
	if err != nil {
		return "", fmt.Errorf("goose reset: %w", err)
	}
	if len(results) == 0 {
		return "nothing to roll back", nil
	}
	out := ""
	for _, r := range results {
		out += fmt.Sprintf("down %d %s (%s)\n", r.Source.Version, r.Source.Path, r.Duration)
	}
	return out, nil
}

// Status reports each migration's applied/pending state and the current version.
func Status(ctx context.Context, db *sql.DB) (string, error) {
	p, err := provider(db)
	if err != nil {
		return "", err
	}
	statuses, err := p.Status(ctx)
	if err != nil {
		return "", fmt.Errorf("goose status: %w", err)
	}
	version, err := p.GetDBVersion(ctx)
	if err != nil {
		return "", fmt.Errorf("goose version: %w", err)
	}
	out := fmt.Sprintf("current DB version: %d\n", version)
	for _, s := range statuses {
		state := "pending"
		if s.State == goose.StateApplied {
			state = "applied"
		}
		out += fmt.Sprintf("%-8s %d %s\n", state, s.Source.Version, s.Source.Path)
	}
	return out, nil
}
