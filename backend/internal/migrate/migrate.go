// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package migrate runs embedded database migrations on application startup.
//
// Migrations are tracked in the standard schema_migrations table managed by
// golang-migrate. Only pending migrations are applied; already-applied
// migrations are skipped. This makes startup idempotent — safe to run on
// every boot.
package migrate

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // postgres driver
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// Run applies all pending migrations from the embedded filesystem to the
// database at databaseURL. The subdir parameter is the path within the
// embed.FS to the migration files (e.g. "migrations/primary").
//
// It is safe to call on every startup — already-applied migrations are
// skipped and ErrNoChange is silently ignored.
func Run(migrations fs.FS, subdir string, databaseURL string) error {
	source, err := iofs.New(migrations, subdir)
	if err != nil {
		return fmt.Errorf("creating migration source from embedded files: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", source, databaseURL)
	if err != nil {
		return fmt.Errorf("creating migrate instance: %w", err)
	}
	defer m.Close()

	err = m.Up()
	if errors.Is(err, migrate.ErrNoChange) {
		slog.Info("migrations: database is up to date")
		return nil
	}
	if err != nil {
		// A dirty schema_migrations row means a previous migration failed
		// partway. golang-migrate then refuses to run anything (including on
		// every subsequent boot), so surface an actionable message instead of
		// a bare failure. We deliberately do NOT auto-force: the operator must
		// inspect the database, fix the underlying cause, and clear the flag.
		var dirty migrate.ErrDirty
		if errors.As(err, &dirty) {
			return dirtyStateError(dirty.Version, err)
		}
		if version, isDirty, verr := m.Version(); verr == nil && isDirty {
			return dirtyStateError(int(version), err)
		}
		return fmt.Errorf("applying migrations: %w", err)
	}

	version, dirty, _ := m.Version()
	slog.Info("migrations: applied successfully",
		slog.Uint64("version", uint64(version)),
		slog.Bool("dirty", dirty),
	)
	return nil
}

// dirtyStateError builds an actionable error for a dirty schema_migrations
// state: it names the stuck version and tells the operator how to recover.
func dirtyStateError(version int, cause error) error {
	return fmt.Errorf(
		"migration version %d is marked dirty: a previous migration failed partway, "+
			"and the server will refuse to start until this is resolved. "+
			"Inspect the database and the failing migration, fix the underlying cause "+
			"(the schema may be partially applied), then clear the dirty flag with the "+
			"golang-migrate CLI: `migrate -path <migrations dir> -database <database url> force %d` "+
			"and restart the server: %w",
		version, version, cause,
	)
}
