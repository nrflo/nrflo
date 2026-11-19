package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"be/internal/db/migrations"
	"be/internal/logger"
)

// migrateLog routes golang-migrate's per-migration progress into be.log, only when
// upgrading an existing DB (a fresh DB would log every migration). Prefetch
// "Start buffering" lines are dropped; "Read and execute" marks the real start.
type migrateLog struct{ verbose bool }

func (l migrateLog) Printf(format string, v ...interface{}) {
	msg := strings.TrimSpace(fmt.Sprintf(format, v...))
	if !l.verbose || strings.HasPrefix(msg, "Start buffering") {
		return
	}
	logger.Info(context.Background(), "migration: "+msg)
}

func (l migrateLog) Verbose() bool { return l.verbose }

// RunMigrations applies all pending migrations to the database.
//
// IMPORTANT: Do NOT call m.Close() — it closes the underlying *sql.DB which we still need.
func RunMigrations(sqlDB *sql.DB) error {
	sourceDriver, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("migration source: %w", err)
	}

	dbDriver, err := sqlite.WithInstance(sqlDB, &sqlite.Config{
		DatabaseName: "main",
		NoTxWrap:     true,
	})
	if err != nil {
		return fmt.Errorf("migration db driver: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", sourceDriver, "sqlite", dbDriver)
	if err != nil {
		return fmt.Errorf("migration init: %w", err)
	}

	from, _, verErr := m.Version()
	m.Log = migrateLog{verbose: verErr == nil}
	start := time.Now()
	err = m.Up()
	if errors.Is(err, migrate.ErrNoChange) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("migration up: %w", err)
	}
	to, _, _ := m.Version()
	logger.Info(context.Background(), "migrations applied", "from", from, "to", to, "took", time.Since(start).Round(time.Millisecond).String())
	return nil
}
