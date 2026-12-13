package migrator

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Migrator struct {
	pool  *pgxpool.Pool
	files embed.FS
	dir   string
}

func New(pool *pgxpool.Pool, files embed.FS, dir string) *Migrator {
	return &Migrator{
		pool:  pool,
		files: files,
		dir:   dir,
	}
}

func (m *Migrator) Run(ctx context.Context) error {
	conn, err := m.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire conn: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`); err != nil {
		return fmt.Errorf("create migrations table: %w", err)
	}

	entries, err := fs.ReadDir(m.files, m.dir)
	if err != nil {
		return fmt.Errorf("read dir: %w", err)
	}

	var ups []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".up.sql") {
			ups = append(ups, e.Name())
		}
	}
	sort.Strings(ups)

	for _, name := range ups {
		var exists bool
		err := conn.QueryRow(ctx, `
			SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)
		`, name).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check version %s: %w", name, err)
		}

		if exists {
			continue
		}

		rawSQL, err := fs.ReadFile(m.files, m.dir+"/"+name)
		if err != nil {
			return fmt.Errorf("read file %s: %w", name, err)
		}
		sqlText := string(rawSQL)

		tx, err := conn.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			return err
		}
		defer func() {
			_ = tx.Rollback(ctx)
		}()

		if _, err := tx.Exec(ctx, sqlText); err != nil {
			return fmt.Errorf("exec %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO schema_migrations (version) VALUES ($1)
		`, name); err != nil {
			return fmt.Errorf("record %s: %w", name, err)
		}
		tx.Commit(ctx)
	}

	return nil
}
