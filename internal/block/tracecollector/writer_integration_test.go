//go:build integration

package tracecollector_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/flexgateway/flexgateway/internal/block/tracecollector"
	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
)

var integrationPool *pgxpool.Pool

func TestMain(m *testing.M) {
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("flexgateway_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		panic(fmt.Sprintf("starting postgres container: %v", err))
	}

	defer func() {
		tctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = pgContainer.Terminate(tctx)
	}()

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic(fmt.Sprintf("getting DSN: %v", err))
	}

	// Run all migrations so we have request_traces (migration 027).
	src, err := iofs.New(config.Migrations, "migrations")
	if err != nil {
		panic(fmt.Sprintf("creating migration source: %v", err))
	}
	mg, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		panic(fmt.Sprintf("creating migrator: %v", err))
	}
	if err := mg.Up(); err != nil && err != migrate.ErrNoChange {
		panic(fmt.Sprintf("running migrations: %v", err))
	}
	srcErr, dbErr := mg.Close()
	if srcErr != nil {
		panic(fmt.Sprintf("closing migration source: %v", srcErr))
	}
	if dbErr != nil {
		panic(fmt.Sprintf("closing migration db: %v", dbErr))
	}

	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		panic(fmt.Sprintf("parsing pool config: %v", err))
	}
	poolCfg.MinConns = 2
	poolCfg.MaxConns = 10

	integrationPool, err = pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		panic(fmt.Sprintf("creating pool: %v", err))
	}
	defer integrationPool.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := integrationPool.Ping(pingCtx); err != nil {
		panic(fmt.Sprintf("pinging database: %v", err))
	}

	os.Exit(m.Run())
}

func TestTraceWriter_FlushesToDB(t *testing.T) {
	ctx := context.Background()
	orgID := uuid.New()
	routeID := uuid.New()

	// Clean up rows inserted by this test.
	t.Cleanup(func() {
		cleanCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = integrationPool.Exec(cleanCtx,
			"DELETE FROM request_traces WHERE org_id = $1", orgID)
	})

	ch := tracecollector.NewChannel()
	writer := tracecollector.NewTraceWriter(
		integrationPool,
		ch,
		tracecollector.WithBatchSize(5),
		tracecollector.WithFlushInterval(10*time.Millisecond),
	)

	writerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	writerDone := make(chan error, 1)
	go func() {
		writerDone <- writer.Run(writerCtx)
	}()

	// Send 12 traces through the channel.
	for i := 0; i < 12; i++ {
		ch <- domain.RequestTrace{
			OrgID:     orgID,
			RouteID:   routeID,
			Method:    "GET",
			Path:      "/api/test",
			Status:    200,
			LatencyMs: float64(10 + i),
			TracedAt:  time.Now().UTC(),
		}
	}

	// Assert 12 rows appear within 500ms.
	require.Eventually(t, func() bool {
		var count int
		qCtx, qCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer qCancel()
		if err := integrationPool.QueryRow(qCtx,
			"SELECT COUNT(*) FROM request_traces WHERE org_id = $1", orgID,
		).Scan(&count); err != nil {
			return false
		}
		return count == 12
	}, 500*time.Millisecond, 25*time.Millisecond, "expected 12 traces in DB within 500ms")

	// Verify processed=false (TraceWriter never sets processed).
	var falseCount int
	qCtx, qCancel := context.WithTimeout(ctx, 2*time.Second)
	defer qCancel()
	err := integrationPool.QueryRow(qCtx,
		"SELECT COUNT(*) FROM request_traces WHERE org_id = $1 AND processed = FALSE", orgID,
	).Scan(&falseCount)
	require.NoError(t, err)
	require.Equal(t, 12, falseCount, "writer must not set processed=true")

	// Shut down writer cleanly.
	cancel()
	select {
	case err := <-writerDone:
		require.NoError(t, err, "writer.Run should return nil on clean shutdown")
	case <-time.After(2 * time.Second):
		t.Fatal("writer.Run did not return within 2s after context cancel")
	}
}
