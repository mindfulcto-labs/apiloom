package marketplace

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PartnerFilter controls partner list queries.
type PartnerFilter struct {
	Status *PartnerStatus
	OrgID  *uuid.UUID
	Limit  int
	Offset int
}

// ListingFilter controls listing list and search queries.
type ListingFilter struct {
	PartnerID    *uuid.UUID
	Category     string
	PricingModel *PricingModel
	Status       *ListingStatus
	Query        string // free-text search on title/description
	Limit        int
	Offset       int
}

// Store provides PostgreSQL persistence for marketplace partners and listings.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore creates a new marketplace Store.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// --- Partner operations ---

// CreatePartner inserts a new partner.
func (s *Store) CreatePartner(ctx context.Context, p *Partner) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO partners (id, org_id, company_name, contact_email, website, description, status, tier_id, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		p.ID, p.OrgID, p.CompanyName, p.ContactEmail, p.Website, p.Description, p.Status, p.TierID, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("creating partner: %w", err)
	}
	return nil
}

// GetPartner retrieves a partner by ID.
func (s *Store) GetPartner(ctx context.Context, id uuid.UUID) (*Partner, error) {
	var p Partner
	err := s.pool.QueryRow(ctx,
		`SELECT id, org_id, company_name, contact_email, website, description, status, tier_id, created_at, updated_at
		 FROM partners WHERE id = $1`, id,
	).Scan(&p.ID, &p.OrgID, &p.CompanyName, &p.ContactEmail, &p.Website, &p.Description, &p.Status, &p.TierID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("getting partner %s: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("getting partner: %w", err)
	}
	return &p, nil
}

// ListPartners returns partners matching the filter.
func (s *Store) ListPartners(ctx context.Context, f PartnerFilter) ([]Partner, error) {
	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}

	var (
		clauses []string
		args    []any
		argIdx  int
	)

	if f.Status != nil {
		argIdx++
		clauses = append(clauses, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *f.Status)
	}
	if f.OrgID != nil {
		argIdx++
		clauses = append(clauses, fmt.Sprintf("org_id = $%d", argIdx))
		args = append(args, *f.OrgID)
	}

	query := "SELECT id, org_id, company_name, contact_email, website, description, status, tier_id, created_at, updated_at FROM partners"
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY created_at DESC"
	argIdx++
	query += fmt.Sprintf(" LIMIT $%d", argIdx)
	args = append(args, limit)
	argIdx++
	query += fmt.Sprintf(" OFFSET $%d", argIdx)
	args = append(args, f.Offset)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing partners: %w", err)
	}
	defer rows.Close()

	var partners []Partner
	for rows.Next() {
		var p Partner
		if err := rows.Scan(&p.ID, &p.OrgID, &p.CompanyName, &p.ContactEmail, &p.Website, &p.Description, &p.Status, &p.TierID, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning partner: %w", err)
		}
		partners = append(partners, p)
	}
	return partners, rows.Err()
}

// UpdatePartnerStatus updates a partner's status with transition validation.
func (s *Store) UpdatePartnerStatus(ctx context.Context, id uuid.UUID, status PartnerStatus) (*Partner, error) {
	p, err := s.GetPartner(ctx, id)
	if err != nil {
		return nil, err
	}
	if !p.CanTransitionTo(status) {
		return nil, fmt.Errorf("partner %s cannot transition from %s to %s: %w", id, p.Status, status, ErrInvalidTransition)
	}

	now := time.Now().UTC()
	_, err = s.pool.Exec(ctx,
		`UPDATE partners SET status = $1, updated_at = $2 WHERE id = $3`,
		status, now, id,
	)
	if err != nil {
		return nil, fmt.Errorf("updating partner status: %w", err)
	}

	p.Status = status
	p.UpdatedAt = now
	return p, nil
}

// --- Listing operations ---

// CreateListing inserts a new listing.
func (s *Store) CreateListing(ctx context.Context, l *Listing) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO marketplace_listings (id, partner_id, title, description, version, category, pricing_model, price, status, endpoints, metadata, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		l.ID, l.PartnerID, l.Title, l.Description, l.Version, l.Category, l.PricingModel, l.Price, l.Status, l.Endpoints, l.Metadata, l.CreatedAt, l.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("creating listing: %w", err)
	}
	return nil
}

// GetListing retrieves a listing by ID.
func (s *Store) GetListing(ctx context.Context, id uuid.UUID) (*Listing, error) {
	var l Listing
	err := s.pool.QueryRow(ctx,
		`SELECT id, partner_id, title, description, version, category, pricing_model, price, status, endpoints, metadata, created_at, updated_at
		 FROM marketplace_listings WHERE id = $1`, id,
	).Scan(&l.ID, &l.PartnerID, &l.Title, &l.Description, &l.Version, &l.Category, &l.PricingModel, &l.Price, &l.Status, &l.Endpoints, &l.Metadata, &l.CreatedAt, &l.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("getting listing %s: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("getting listing: %w", err)
	}
	return &l, nil
}

// ListListings returns listings matching the filter.
func (s *Store) ListListings(ctx context.Context, f ListingFilter) ([]Listing, error) {
	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}

	var (
		clauses []string
		args    []any
		argIdx  int
	)

	if f.PartnerID != nil {
		argIdx++
		clauses = append(clauses, fmt.Sprintf("partner_id = $%d", argIdx))
		args = append(args, *f.PartnerID)
	}
	if f.Category != "" {
		argIdx++
		clauses = append(clauses, fmt.Sprintf("category = $%d", argIdx))
		args = append(args, f.Category)
	}
	if f.PricingModel != nil {
		argIdx++
		clauses = append(clauses, fmt.Sprintf("pricing_model = $%d", argIdx))
		args = append(args, *f.PricingModel)
	}
	if f.Status != nil {
		argIdx++
		clauses = append(clauses, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *f.Status)
	}

	query := "SELECT id, partner_id, title, description, version, category, pricing_model, price, status, endpoints, metadata, created_at, updated_at FROM marketplace_listings"
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY created_at DESC"
	argIdx++
	query += fmt.Sprintf(" LIMIT $%d", argIdx)
	args = append(args, limit)
	argIdx++
	query += fmt.Sprintf(" OFFSET $%d", argIdx)
	args = append(args, f.Offset)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing listings: %w", err)
	}
	defer rows.Close()

	var listings []Listing
	for rows.Next() {
		var l Listing
		if err := rows.Scan(&l.ID, &l.PartnerID, &l.Title, &l.Description, &l.Version, &l.Category, &l.PricingModel, &l.Price, &l.Status, &l.Endpoints, &l.Metadata, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning listing: %w", err)
		}
		listings = append(listings, l)
	}
	return listings, rows.Err()
}

// UpdateListing updates a listing's mutable fields. Only draft/rejected listings can be updated.
func (s *Store) UpdateListing(ctx context.Context, id uuid.UUID, title, description, version, category string, pricing PricingModel, price int64) (*Listing, error) {
	l, err := s.GetListing(ctx, id)
	if err != nil {
		return nil, err
	}
	if !l.IsEditable() {
		return nil, fmt.Errorf("listing %s in status %s is not editable: %w", id, l.Status, ErrInvalidTransition)
	}

	now := time.Now().UTC()
	_, err = s.pool.Exec(ctx,
		`UPDATE marketplace_listings SET title = $1, description = $2, version = $3, category = $4, pricing_model = $5, price = $6, updated_at = $7 WHERE id = $8`,
		title, description, version, category, pricing, price, now, id,
	)
	if err != nil {
		return nil, fmt.Errorf("updating listing: %w", err)
	}

	l.Title = title
	l.Description = description
	l.Version = version
	l.Category = category
	l.PricingModel = pricing
	l.Price = price
	l.UpdatedAt = now
	return l, nil
}

// UpdateListingStatus updates a listing's status with transition validation.
func (s *Store) UpdateListingStatus(ctx context.Context, id uuid.UUID, status ListingStatus) (*Listing, error) {
	l, err := s.GetListing(ctx, id)
	if err != nil {
		return nil, err
	}
	if !l.CanTransitionTo(status) {
		return nil, fmt.Errorf("listing %s cannot transition from %s to %s: %w", id, l.Status, status, ErrInvalidTransition)
	}

	now := time.Now().UTC()
	_, err = s.pool.Exec(ctx,
		`UPDATE marketplace_listings SET status = $1, updated_at = $2 WHERE id = $3`,
		status, now, id,
	)
	if err != nil {
		return nil, fmt.Errorf("updating listing status: %w", err)
	}

	l.Status = status
	l.UpdatedAt = now
	return l, nil
}

// SearchListings performs a text search on listing title and description, filtered by category.
func (s *Store) SearchListings(ctx context.Context, query, category string, limit, offset int) ([]Listing, error) {
	if limit <= 0 {
		limit = 20
	}

	var (
		clauses []string
		args    []any
		argIdx  int
	)

	// Only show published listings in search.
	argIdx++
	clauses = append(clauses, fmt.Sprintf("status = $%d", argIdx))
	args = append(args, ListingStatusPublished)

	if query != "" {
		argIdx++
		clauses = append(clauses, fmt.Sprintf("(title ILIKE '%%' || $%d || '%%' OR description ILIKE '%%' || $%d || '%%')", argIdx, argIdx))
		args = append(args, query)
	}
	if category != "" {
		argIdx++
		clauses = append(clauses, fmt.Sprintf("category = $%d", argIdx))
		args = append(args, category)
	}

	q := "SELECT id, partner_id, title, description, version, category, pricing_model, price, status, endpoints, metadata, created_at, updated_at FROM marketplace_listings"
	if len(clauses) > 0 {
		q += " WHERE " + strings.Join(clauses, " AND ")
	}
	q += " ORDER BY created_at DESC"
	argIdx++
	q += fmt.Sprintf(" LIMIT $%d", argIdx)
	args = append(args, limit)
	argIdx++
	q += fmt.Sprintf(" OFFSET $%d", argIdx)
	args = append(args, offset)

	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("searching listings: %w", err)
	}
	defer rows.Close()

	var listings []Listing
	for rows.Next() {
		var l Listing
		if err := rows.Scan(&l.ID, &l.PartnerID, &l.Title, &l.Description, &l.Version, &l.Category, &l.PricingModel, &l.Price, &l.Status, &l.Endpoints, &l.Metadata, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning listing: %w", err)
		}
		listings = append(listings, l)
	}
	return listings, rows.Err()
}
