package audit

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestExporter creates an Exporter backed by a stub list function (no real DB needed).
func newTestExporter(fn func(ctx context.Context, params ImmutableAuditListParams) (*ImmutableAuditPage, error)) *Exporter {
	return &Exporter{listFn: fn}
}

func TestExporter_JSON_empty(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	e := newTestExporter(func(_ context.Context, _ ImmutableAuditListParams) (*ImmutableAuditPage, error) {
		return &ImmutableAuditPage{Data: nil, HasMore: false}, nil
	})

	var buf bytes.Buffer
	err := e.Stream(context.Background(), &buf, orgID, ExportParams{Format: FormatJSON})
	require.NoError(t, err)
	assert.Empty(t, buf.String(), "zero entries should produce empty output")
}

func TestExporter_JSON_two_entries(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	now := time.Now().UTC().Truncate(time.Second)

	entries := []ImmutableAuditEntry{
		{
			ID:        uuid.New(),
			OrgID:     orgID,
			ActorType: ActorUser,
			ActorID:   "user-1",
			Action:    "route.create",
			IP:        "1.2.3.4",
			PrevHash:  "abc123",
			CreatedAt: now,
		},
		{
			ID:        uuid.New(),
			OrgID:     orgID,
			ActorType: ActorSystem,
			ActorID:   "system",
			Action:    "route.delete",
			PrevHash:  "def456",
			CreatedAt: now.Add(time.Second),
		},
	}

	called := 0
	e := newTestExporter(func(_ context.Context, _ ImmutableAuditListParams) (*ImmutableAuditPage, error) {
		called++
		if called == 1 {
			return &ImmutableAuditPage{Data: entries, HasMore: false}, nil
		}
		return &ImmutableAuditPage{Data: nil, HasMore: false}, nil
	})

	var buf bytes.Buffer
	err := e.Stream(context.Background(), &buf, orgID, ExportParams{Format: FormatJSON})
	require.NoError(t, err)

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	require.Len(t, lines, 2, "expected two NDJSON lines")

	for i, line := range lines {
		var got ImmutableAuditEntry
		require.NoError(t, json.Unmarshal([]byte(line), &got), "line %d must be valid JSON", i)
		assert.Equal(t, entries[i].ID, got.ID)
		assert.Equal(t, entries[i].Action, got.Action)
	}
}

func TestExporter_CSV_two_entries(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	now := time.Now().UTC().Truncate(time.Second)

	entries := []ImmutableAuditEntry{
		{
			ID:        uuid.New(),
			OrgID:     orgID,
			ActorType: ActorUser,
			ActorID:   "user-1",
			Action:    "route.create",
			IP:        "1.2.3.4",
			PrevHash:  "abc123",
			CreatedAt: now,
		},
		{
			ID:        uuid.New(),
			OrgID:     orgID,
			ActorType: ActorAgent,
			ActorID:   "agent-2",
			Action:    "consumer.update",
			PrevHash:  "def456",
			CreatedAt: now.Add(time.Second),
		},
	}

	e := newTestExporter(func(_ context.Context, _ ImmutableAuditListParams) (*ImmutableAuditPage, error) {
		return &ImmutableAuditPage{Data: entries, HasMore: false}, nil
	})

	var buf bytes.Buffer
	err := e.Stream(context.Background(), &buf, orgID, ExportParams{Format: FormatCSV})
	require.NoError(t, err)

	r := csv.NewReader(&buf)
	records, err := r.ReadAll()
	require.NoError(t, err)

	// Header + 2 data rows.
	require.Len(t, records, 3, "expected header + 2 data rows")

	// Verify header.
	expectedHeader := []string{"id", "org_id", "actor_type", "actor_id", "action", "resource_type", "resource_id", "ip", "created_at", "prev_hash"}
	assert.Equal(t, expectedHeader, records[0])

	// Verify row count matches column count.
	assert.Len(t, records[1], len(expectedHeader))
	assert.Len(t, records[2], len(expectedHeader))

	// Verify known fields.
	assert.Equal(t, entries[0].ActorID, records[1][3])
	assert.Equal(t, entries[1].ActorID, records[2][3])
}

func TestExporter_CSV_special_chars(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	now := time.Now().UTC().Truncate(time.Second)

	entries := []ImmutableAuditEntry{
		{
			ID:        uuid.New(),
			OrgID:     orgID,
			ActorType: ActorUser,
			ActorID:   `actor,"with,commas"`,
			Action:    "route.create",
			PrevHash:  "abc",
			CreatedAt: now,
		},
	}

	e := newTestExporter(func(_ context.Context, _ ImmutableAuditListParams) (*ImmutableAuditPage, error) {
		return &ImmutableAuditPage{Data: entries, HasMore: false}, nil
	})

	var buf bytes.Buffer
	err := e.Stream(context.Background(), &buf, orgID, ExportParams{Format: FormatCSV})
	require.NoError(t, err)

	r := csv.NewReader(&buf)
	records, err := r.ReadAll()
	require.NoError(t, err)
	require.Len(t, records, 2)
	assert.Equal(t, entries[0].ActorID, records[1][3], "special chars in actor_id must be properly quoted/unquoted")
}

func TestExporter_context_cancellation(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	now := time.Now().UTC()

	// Return HasMore=true on first call to trigger a second page attempt.
	// After the first page, cancel the context so Stream returns ctx.Err().
	firstPage := []ImmutableAuditEntry{
		{
			ID: uuid.New(), OrgID: orgID, ActorType: ActorUser,
			ActorID: "u1", Action: "a", PrevHash: "h", CreatedAt: now,
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	called := 0

	e := newTestExporter(func(_ context.Context, _ ImmutableAuditListParams) (*ImmutableAuditPage, error) {
		called++
		if called == 1 {
			// Cancel context after returning first page.
			cancel()
			return &ImmutableAuditPage{Data: firstPage, HasMore: true, NextCursor: firstPage[0].ID.String()}, nil
		}
		return &ImmutableAuditPage{Data: nil, HasMore: false}, nil
	})

	var buf bytes.Buffer
	err := e.Stream(ctx, &buf, orgID, ExportParams{Format: FormatJSON})
	assert.ErrorIs(t, err, context.Canceled, "Stream should return ctx.Err() on cancellation")
}

func TestExporter_pagination_cursor_loop(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	now := time.Now().UTC()

	page1 := []ImmutableAuditEntry{
		{ID: uuid.New(), OrgID: orgID, ActorType: ActorUser, ActorID: "u1", Action: "a1", PrevHash: "h1", CreatedAt: now},
		{ID: uuid.New(), OrgID: orgID, ActorType: ActorUser, ActorID: "u2", Action: "a2", PrevHash: "h2", CreatedAt: now.Add(time.Second)},
	}
	page2 := []ImmutableAuditEntry{
		{ID: uuid.New(), OrgID: orgID, ActorType: ActorUser, ActorID: "u3", Action: "a3", PrevHash: "h3", CreatedAt: now.Add(2 * time.Second)},
	}

	var capturedCursors []string
	call := 0
	e := newTestExporter(func(_ context.Context, params ImmutableAuditListParams) (*ImmutableAuditPage, error) {
		call++
		capturedCursors = append(capturedCursors, params.Cursor)
		if call == 1 {
			return &ImmutableAuditPage{Data: page1, HasMore: true, NextCursor: page1[1].ID.String()}, nil
		}
		return &ImmutableAuditPage{Data: page2, HasMore: false}, nil
	})

	var buf bytes.Buffer
	err := e.Stream(context.Background(), &buf, orgID, ExportParams{Format: FormatJSON})
	require.NoError(t, err)
	assert.Equal(t, 2, call, "should call listFn twice for two pages")
	assert.Equal(t, "", capturedCursors[0], "first call cursor should be empty")
	assert.Equal(t, page1[1].ID.String(), capturedCursors[1], "second call should use cursor from first page")

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	assert.Len(t, lines, 3, "all entries from both pages should be written")
}
