//go:build integration

// Package testutil provides shared test infrastructure for FlexGateway integration tests.
package testutil

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/flexgateway/flexgateway/internal/config"
)

// SetupTestDB starts a Postgres 16-alpine testcontainer, applies migrations,
// and returns a connection pool and DSN. The container and pool are cleaned up
// automatically via t.Cleanup.
func SetupTestDB(t testing.TB) (*pgxpool.Pool, string) {
	t.Helper()

	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("flexgateway_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
	)
	if err != nil {
		t.Fatalf("starting postgres container: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := pgContainer.Terminate(ctx); err != nil {
			t.Logf("terminating postgres container: %v", err)
		}
	})

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("getting connection string: %v", err)
	}

	// Apply migrations using the embedded SQL from the config package.
	src, err := iofs.New(config.Migrations, "migrations")
	if err != nil {
		t.Fatalf("creating migration source: %v", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		t.Fatalf("creating migrator: %v", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("running migrations: %v", err)
	}

	srcErr, dbErr := m.Close()
	if srcErr != nil {
		t.Fatalf("closing migration source: %v", srcErr)
	}
	if dbErr != nil {
		t.Fatalf("closing migration db: %v", dbErr)
	}

	// Create connection pool.
	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parsing pool config: %v", err)
	}
	poolCfg.MinConns = 2
	poolCfg.MaxConns = 10

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		t.Fatalf("creating pool: %v", err)
	}

	// Verify connectivity.
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		t.Fatalf("pinging database: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	fmt.Fprintf(TestWriter(t), "testcontainer postgres ready: %s\n", dsn)

	return pool, dsn
}

// TestWriter adapts testing.TB to an io.Writer for log output.
type testWriter struct {
	t testing.TB
}

// TestWriter returns an io.Writer that writes to t.Log.
func TestWriter(t testing.TB) *testWriter {
	return &testWriter{t: t}
}

func (w *testWriter) Write(p []byte) (n int, err error) {
	w.t.Log(string(p))
	return len(p), nil
}
