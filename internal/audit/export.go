package audit

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ExportFormat specifies the output format for audit log export.
type ExportFormat string

const (
	// FormatJSON streams entries as newline-delimited JSON (NDJSON).
	FormatJSON ExportFormat = "json"
	// FormatCSV streams entries as RFC 4180 CSV with a header row.
	FormatCSV ExportFormat = "csv"
)

// ExportParams holds parameters for a streaming audit export.
type ExportParams struct {
	From   *time.Time
	To     *time.Time
	Format ExportFormat
}

// listFunc is the function signature used to fetch a page of audit entries.
// Defined as a type to allow injection in tests without a real pool.
type listFunc func(ctx context.Context, params ImmutableAuditListParams) (*ImmutableAuditPage, error)

// csvHeader is the ordered list of CSV column names.
var csvHeader = []string{
	"id", "org_id", "actor_type", "actor_id", "action",
	"resource_type", "resource_id", "ip", "created_at", "prev_hash",
}

// pageSize is the number of rows fetched per Postgres round-trip during streaming.
const pageSize = 500

// Exporter streams the immutable audit log in JSON (NDJSON) or CSV format.
// It paginates internally so that large exports do not buffer all rows in memory.
type Exporter struct {
	// listFn is the function used to fetch pages of audit entries.
	// It is either the real ListImmutableAudit (pool-backed) or a test stub.
	listFn listFunc
}

// NewExporter creates an Exporter backed by the given Postgres connection pool.
func NewExporter(pool *pgxpool.Pool) *Exporter {
	return &Exporter{
		listFn: func(ctx context.Context, params ImmutableAuditListParams) (*ImmutableAuditPage, error) {
			return ListImmutableAudit(ctx, pool, params)
		},
	}
}

// NewTestExporter creates an Exporter backed by the given list function.
// Intended for use in tests that cannot or should not use a real Postgres pool.
func NewTestExporter(fn func(ctx context.Context, params ImmutableAuditListParams) (*ImmutableAuditPage, error)) *Exporter {
	return &Exporter{listFn: fn}
}

// Stream writes all audit entries for the given org to w in the requested format.
// Rows are fetched in pages of 500 from Postgres; no full result set is buffered
// in memory. The caller is responsible for setting Content-Type headers before
// calling Stream.
//
// Cancelling ctx between pages causes Stream to return ctx.Err().
// On a mid-stream Postgres error, Stream returns the error; the caller should
// log the error and not attempt to send an error body (headers may already be sent).
func (e *Exporter) Stream(ctx context.Context, w io.Writer, orgID uuid.UUID, params ExportParams) error {
	switch params.Format {
	case FormatCSV:
		return e.streamCSV(ctx, w, orgID, params)
	default:
		return e.streamJSON(ctx, w, orgID, params)
	}
}

// streamJSON writes NDJSON: one marshalled ImmutableAuditEntry per line.
func (e *Exporter) streamJSON(ctx context.Context, w io.Writer, orgID uuid.UUID, params ExportParams) error {
	cursor := ""
	for {
		// Check for cancellation before each page fetch.
		if err := ctx.Err(); err != nil {
			return err
		}

		page, err := e.listFn(ctx, ImmutableAuditListParams{
			OrgID:  orgID,
			From:   params.From,
			To:     params.To,
			Cursor: cursor,
			Limit:  pageSize,
		})
		if err != nil {
			return fmt.Errorf("fetching audit page: %w", err)
		}

		for i := range page.Data {
			line, err := json.Marshal(&page.Data[i])
			if err != nil {
				return fmt.Errorf("marshalling audit entry: %w", err)
			}
			if _, err := w.Write(line); err != nil {
				return fmt.Errorf("writing NDJSON line: %w", err)
			}
			if _, err := w.Write([]byte("\n")); err != nil {
				return fmt.Errorf("writing NDJSON newline: %w", err)
			}
		}

		// Flush if the writer supports it (e.g., http.ResponseWriter via http.Flusher).
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}

		if !page.HasMore {
			break
		}
		cursor = page.NextCursor

		// Check for cancellation after each page (before requesting the next).
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	return nil
}

// streamCSV writes RFC 4180 CSV: header row followed by one row per audit entry.
// The Details column is omitted to keep CSV tractable; use JSON format for full payloads.
func (e *Exporter) streamCSV(ctx context.Context, w io.Writer, orgID uuid.UUID, params ExportParams) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(csvHeader); err != nil {
		return fmt.Errorf("writing CSV header: %w", err)
	}

	cursor := ""
	for {
		// Check for cancellation before each page fetch.
		if err := ctx.Err(); err != nil {
			return err
		}

		page, err := e.listFn(ctx, ImmutableAuditListParams{
			OrgID:  orgID,
			From:   params.From,
			To:     params.To,
			Cursor: cursor,
			Limit:  pageSize,
		})
		if err != nil {
			return fmt.Errorf("fetching audit page: %w", err)
		}

		for i := range page.Data {
			entry := &page.Data[i]
			record := []string{
				entry.ID.String(),
				entry.OrgID.String(),
				string(entry.ActorType),
				entry.ActorID,
				entry.Action,
				entry.ResourceType,
				entry.ResourceID,
				entry.IP,
				entry.CreatedAt.UTC().Format(time.RFC3339),
				entry.PrevHash,
			}
			if err := cw.Write(record); err != nil {
				return fmt.Errorf("writing CSV record: %w", err)
			}
		}

		// Flush CSV writer after each page to enable progressive streaming.
		cw.Flush()
		if err := cw.Error(); err != nil {
			return fmt.Errorf("flushing CSV writer: %w", err)
		}

		if !page.HasMore {
			break
		}
		cursor = page.NextCursor

		// Check for cancellation after each page.
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	return nil
}
