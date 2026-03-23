package notification

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/domain"
)

const defaultLimit = 20

// Store persists and retrieves notifications using PostgreSQL.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore creates a Store backed by the given connection pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Create inserts a new notification and returns it with ID and CreatedAt populated.
func (s *Store) Create(ctx context.Context, n Notification) (*Notification, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var out Notification
	err := s.pool.QueryRow(ctx,
		`INSERT INTO notifications (org_id, type, title, body, severity, metadata)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, org_id, type, title, body, severity, is_read, metadata, created_at`,
		n.OrgID, n.Type, n.Title, n.Body, n.Severity, n.Metadata,
	).Scan(&out.ID, &out.OrgID, &out.Type, &out.Title, &out.Body, &out.Severity, &out.IsRead, &out.Metadata, &out.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating notification: %w", err)
	}
	return &out, nil
}

// List returns paginated notifications matching the filter.
// Returns (notifications, nextCursor, error). nextCursor is empty when no more pages.
func (s *Store) List(ctx context.Context, filter NotificationFilter) ([]Notification, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	limit := filter.Limit
	if limit <= 0 {
		limit = defaultLimit
	}

	// Decode cursor to get (created_at, id) for keyset pagination.
	var cursorTime time.Time
	var cursorID uuid.UUID
	hasCursor := false
	if filter.Cursor != "" {
		var err error
		cursorTime, cursorID, err = decodeCursor(filter.Cursor)
		if err != nil {
			return nil, "", fmt.Errorf("invalid cursor: %w", err)
		}
		hasCursor = true
	}

	// Build query with optional filters.
	var conditions []string
	args := []any{filter.OrgID}

	conditions = append(conditions, "org_id = $1")

	if filter.IsRead != nil {
		args = append(args, *filter.IsRead)
		conditions = append(conditions, fmt.Sprintf("is_read = $%d", len(args)))
	}

	if filter.Type != "" {
		args = append(args, filter.Type)
		conditions = append(conditions, fmt.Sprintf("type = $%d", len(args)))
	}

	if hasCursor {
		args = append(args, cursorTime, cursorID)
		conditions = append(conditions, fmt.Sprintf("(created_at, id) < ($%d, $%d)", len(args)-1, len(args)))
	}

	args = append(args, limit+1)
	whereClause := strings.Join(conditions, " AND ")
	query := fmt.Sprintf(
		`SELECT id, org_id, type, title, body, severity, is_read, metadata, created_at
		 FROM notifications
		 WHERE %s
		 ORDER BY created_at DESC, id DESC
		 LIMIT $%d`,
		whereClause, len(args),
	)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, "", fmt.Errorf("listing notifications: %w", err)
	}
	defer rows.Close()

	var notifications []Notification
	for rows.Next() {
		var n Notification
		if scanErr := rows.Scan(&n.ID, &n.OrgID, &n.Type, &n.Title, &n.Body, &n.Severity, &n.IsRead, &n.Metadata, &n.CreatedAt); scanErr != nil {
			return nil, "", fmt.Errorf("scanning notification: %w", scanErr)
		}
		notifications = append(notifications, n)
	}
	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("iterating notifications: %w", err)
	}

	// Determine if there are more pages.
	nextCursor := ""
	if len(notifications) > limit {
		notifications = notifications[:limit]
		last := notifications[limit-1]
		nextCursor = encodeCursor(last.CreatedAt, last.ID)
	}

	return notifications, nextCursor, nil
}

// MarkRead sets is_read=true for the given notification, scoped to the org for BOLA prevention.
// Returns domain.ErrNotFound if the notification doesn't exist or belongs to a different org.
func (s *Store) MarkRead(ctx context.Context, id uuid.UUID, orgID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tag, err := s.pool.Exec(ctx,
		`UPDATE notifications SET is_read = true WHERE id = $1 AND org_id = $2`,
		id, orgID,
	)
	if err != nil {
		return fmt.Errorf("marking notification read: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// UnreadCount returns the number of unread notifications for an org.
func (s *Store) UnreadCount(ctx context.Context, orgID uuid.UUID) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var count int
	err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM notifications WHERE org_id = $1 AND is_read = false`,
		orgID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("counting unread notifications: %w", err)
	}
	return count, nil
}

// Delete removes a notification, scoped to the org for BOLA prevention.
// Returns domain.ErrNotFound if the notification doesn't exist or belongs to a different org.
func (s *Store) Delete(ctx context.Context, id uuid.UUID, orgID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tag, err := s.pool.Exec(ctx,
		`DELETE FROM notifications WHERE id = $1 AND org_id = $2`,
		id, orgID,
	)
	if err != nil {
		return fmt.Errorf("deleting notification: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// encodeCursor encodes (createdAt, id) as an opaque base64 cursor string.
func encodeCursor(createdAt time.Time, id uuid.UUID) string {
	type cursorData struct {
		CreatedAt time.Time `json:"t"`
		ID        uuid.UUID `json:"i"`
	}
	b, _ := json.Marshal(cursorData{CreatedAt: createdAt, ID: id})
	return base64.RawURLEncoding.EncodeToString(b)
}

// decodeCursor decodes an opaque cursor string into (createdAt, id).
func decodeCursor(cursor string) (time.Time, uuid.UUID, error) {
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, uuid.Nil, fmt.Errorf("decoding cursor: %w", err)
	}
	type cursorData struct {
		CreatedAt time.Time `json:"t"`
		ID        uuid.UUID `json:"i"`
	}
	var d cursorData
	if err := json.Unmarshal(b, &d); err != nil {
		return time.Time{}, uuid.Nil, fmt.Errorf("parsing cursor: %w", err)
	}
	return d.CreatedAt, d.ID, nil
}
