//go:build integration

package golden_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/golden"
)

var integPool *pgxpool.Pool

func TestMain(m *testing.M) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://localhost:5432/flexgateway_test?sslmode=disable"
	}
	var err error
	integPool, err = pgxpool.New(context.Background(), dsn)
	if err != nil {
		panic("connecting to test DB: " + err.Error())
	}
	defer integPool.Close()
	os.Exit(m.Run())
}

func TestPGStore_GetSystemTemplate(t *testing.T) {
	store := golden.NewPGStore(integPool)
	orgID := uuid.New()

	// System template (seeded in migration 038) should be accessible for any org
	tmpl, err := store.Get(context.Background(), orgID, "rest-api-standard")
	require.NoError(t, err)
	assert.Equal(t, "rest-api-standard", tmpl.Slug)
	assert.True(t, tmpl.IsBuiltin)
	assert.Len(t, tmpl.Blocks, 4)
}

func TestPGStore_CreateAndGet(t *testing.T) {
	store := golden.NewPGStore(integPool)
	orgID := uuid.New()

	t.Cleanup(func() {
		// cleanup any created templates for this org
	})

	tmpl := &golden.Template{
		ID:          uuid.New(),
		OrgID:       orgID,
		Name:        "Custom Template",
		Slug:        "custom-" + orgID.String()[:8],
		Description: "org-specific test template",
		Blocks: []golden.TemplateBlock{
			{Name: "auth-jwt", ConfigOverride: map[string]any{}},
		},
		Defaults:  map[string]any{"timeout_ms": 5000},
		IsBuiltin: false,
	}

	require.NoError(t, store.Create(context.Background(), tmpl))

	got, err := store.Get(context.Background(), orgID, tmpl.Slug)
	require.NoError(t, err)
	assert.Equal(t, tmpl.ID, got.ID)
	assert.Equal(t, "Custom Template", got.Name)
	assert.Len(t, got.Blocks, 1)
}

func TestPGStore_Delete_SystemTemplateNotAffected(t *testing.T) {
	store := golden.NewPGStore(integPool)
	orgID := uuid.New()

	// Deleting a non-existent org template returns NotFound
	err := store.Delete(context.Background(), orgID, uuid.New())
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrNotFound)

	// System template still accessible after failed delete
	_, err = store.Get(context.Background(), orgID, "rest-api-standard")
	require.NoError(t, err)
}
