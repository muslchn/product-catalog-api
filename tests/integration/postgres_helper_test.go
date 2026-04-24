//go:build integration
// +build integration

package integration_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/lib/pq"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func setupPostgres(t *testing.T) (context.Context, *sql.DB, func()) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)

	pg, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("product_catalog"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
	)
	if err != nil {
		cancel()
		t.Fatalf("start postgres container: %v", err)
	}

	connStr, err := pg.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = pg.Terminate(ctx)
		cancel()
		t.Fatalf("postgres connection string: %v", err)
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		_ = pg.Terminate(ctx)
		cancel()
		t.Fatalf("open postgres db: %v", err)
	}

	if err := waitForDatabase(ctx, db); err != nil {
		_ = db.Close()
		_ = pg.Terminate(ctx)
		cancel()
		t.Fatalf("ping postgres db: %v", err)
	}

	migratePath := filepath.Join("..", "..", "migrations", "000001_create_products.up.sql")
	migrationSQL, err := os.ReadFile(migratePath)
	if err != nil {
		_ = db.Close()
		_ = pg.Terminate(ctx)
		cancel()
		t.Fatalf("read migration file: %v", err)
	}

	if _, err := db.ExecContext(ctx, string(migrationSQL)); err != nil {
		_ = db.Close()
		_ = pg.Terminate(ctx)
		cancel()
		t.Fatalf("apply migration: %v", err)
	}

	cleanup := func() {
		_ = db.Close()
		_ = pg.Terminate(ctx)
		cancel()
	}

	return ctx, db, cleanup
}

func waitForDatabase(ctx context.Context, db *sql.DB) error {
	var lastErr error
	for i := 0; i < 30; i++ {
		if err := db.PingContext(ctx); err == nil {
			return nil
		} else {
			lastErr = err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(1 * time.Second):
		}
	}
	return lastErr
}
