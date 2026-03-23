package marketplace

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PartnerStore provides PostgreSQL persistence for partner_accounts, api_products,
// and marketplace_subscriptions. It also handles atomic approval with proxy route creation.
type PartnerStore struct {
	pool *pgxpool.Pool
}

// NewPartnerStore creates a new PartnerStore.
func NewPartnerStore(pool *pgxpool.Pool) *PartnerStore {
	return &PartnerStore{pool: pool}
}

// CreatePartnerAccount inserts a new partner account with status=pending.
func (s *PartnerStore) CreatePartnerAccount(ctx context.Context, account PartnerAccount) error {
	if account.Tier == "" {
		account.Tier = "community"
	}
	if account.Status == "" {
		account.Status = "pending"
	}
	if account.ID == uuid.Nil {
		account.ID = uuid.New()
	}
	if account.CreatedAt.IsZero() {
		account.CreatedAt = time.Now().UTC()
	}

	_, err := s.pool.Exec(ctx,
		`INSERT INTO partner_accounts (id, company_name, contact_email, tier, stripe_connect_id, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		account.ID, account.CompanyName, account.ContactEmail, account.Tier,
		account.StripeConnectID, account.Status, account.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("creating partner account: %w", err)
	}
	return nil
}

// GetPartnerAccount retrieves a partner account by ID.
func (s *PartnerStore) GetPartnerAccount(ctx context.Context, id uuid.UUID) (PartnerAccount, error) {
	var a PartnerAccount
	err := s.pool.QueryRow(ctx,
		`SELECT id, company_name, contact_email, tier, COALESCE(stripe_connect_id, ''), status, created_at
		 FROM partner_accounts WHERE id = $1`, id,
	).Scan(&a.ID, &a.CompanyName, &a.ContactEmail, &a.Tier, &a.StripeConnectID, &a.Status, &a.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return PartnerAccount{}, fmt.Errorf("getting partner account %s: %w", id, ErrNotFound)
		}
		return PartnerAccount{}, fmt.Errorf("getting partner account: %w", err)
	}
	return a, nil
}

// SubmitProduct inserts a new API product with status=pending_review and returns the saved product.
func (s *PartnerStore) SubmitProduct(ctx context.Context, product APIProduct) (APIProduct, error) {
	if product.ID == uuid.Nil {
		product.ID = uuid.New()
	}
	product.Status = APIProductStatusPendingReview
	if product.CreatedAt.IsZero() {
		product.CreatedAt = time.Now().UTC()
	}
	if product.SLAUptimePct <= 0 {
		product.SLAUptimePct = 99.9
	}

	tagsJSON, err := json.Marshal(product.CategoryTags)
	if err != nil {
		return APIProduct{}, fmt.Errorf("marshaling category_tags: %w", err)
	}

	_, err = s.pool.Exec(ctx,
		`INSERT INTO api_products
			(id, partner_id, name, description, spec_yaml, price_monthly_usd, sla_uptime_pct,
			 category_tags, backend_url, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		product.ID, product.PartnerID, product.Name, product.Description,
		product.SpecYAML, product.PriceMonthlyUSD, product.SLAUptimePct,
		tagsJSON, product.BackendURL, product.Status, product.CreatedAt,
	)
	if err != nil {
		return APIProduct{}, fmt.Errorf("submitting api product: %w", err)
	}
	return product, nil
}

// ApproveProduct atomically sets the product status=approved, sets published_at=now,
// and creates a proxy route in the routes table via CreateProxyRoute.
func (s *PartnerStore) ApproveProduct(ctx context.Context, productID, approverID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Fetch the product.
	var product APIProduct
	var tagsJSON []byte
	err = tx.QueryRow(ctx,
		`SELECT id, partner_id, name, description, spec_yaml, price_monthly_usd, sla_uptime_pct,
		        category_tags, backend_url, status, created_at
		 FROM api_products WHERE id = $1 FOR UPDATE`, productID,
	).Scan(
		&product.ID, &product.PartnerID, &product.Name, &product.Description,
		&product.SpecYAML, &product.PriceMonthlyUSD, &product.SLAUptimePct,
		&tagsJSON, &product.BackendURL, &product.Status, &product.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("approving product %s: %w", productID, ErrNotFound)
		}
		return fmt.Errorf("fetching product for approval: %w", err)
	}
	if tagsJSON != nil {
		_ = json.Unmarshal(tagsJSON, &product.CategoryTags)
	}

	if product.Status != APIProductStatusPendingReview {
		return fmt.Errorf("approving product %s: %w: expected pending_review, got %s",
			productID, ErrInvalidTransition, product.Status)
	}

	now := time.Now().UTC()

	// Update status and published_at.
	_, err = tx.Exec(ctx,
		`UPDATE api_products SET status = $1, published_at = $2 WHERE id = $3`,
		APIProductStatusApproved, now, productID,
	)
	if err != nil {
		return fmt.Errorf("updating product status: %w", err)
	}

	// Create proxy route in the routes table.
	spec := ProxyRouteSpec{
		PartnerProductID: productID,
		ProductName:      product.Name,
		BackendURL:       product.BackendURL,
	}
	if err := createProxyRouteInTx(ctx, tx, spec); err != nil {
		return fmt.Errorf("creating proxy route: %w", err)
	}

	return tx.Commit(ctx)
}

// CreateProxyRoute creates a standalone proxy route (for testing/external callers).
// In normal approval flow, route creation is embedded in the ApproveProduct transaction.
func (s *PartnerStore) CreateProxyRoute(ctx context.Context, product APIProduct) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	spec := ProxyRouteSpec{
		PartnerProductID: product.ID,
		ProductName:      product.Name,
		BackendURL:       product.BackendURL,
	}
	if err := createProxyRouteInTx(ctx, tx, spec); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// GetPartnerAnalytics returns aggregated analytics for all API products owned by partnerID.
func (s *PartnerStore) GetPartnerAnalytics(ctx context.Context, partnerID uuid.UUID) (PartnerAnalytics, error) {
	analytics := PartnerAnalytics{PartnerID: partnerID}

	// Subscriber count from marketplace_subscriptions.
	err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM marketplace_subscriptions ms
		 JOIN api_products ap ON ms.product_id = ap.id
		 WHERE ap.partner_id = $1 AND ms.status = 'active'`,
		partnerID,
	).Scan(&analytics.SubscriberCount)
	if err != nil {
		return PartnerAnalytics{}, fmt.Errorf("counting subscribers: %w", err)
	}

	// Revenue from billing_outbox for partner's products.
	var revenueUSD *float64
	err = s.pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount_usd), 0)
		 FROM billing_outbox bo
		 JOIN marketplace_subscriptions ms ON ms.route_id::text = bo.consumer_id::text
		 JOIN api_products ap ON ms.product_id = ap.id
		 WHERE ap.partner_id = $1`,
		partnerID,
	).Scan(&revenueUSD)
	if err == nil && revenueUSD != nil {
		analytics.RevenueUSD = *revenueUSD
	}
	// Revenue query failure is non-fatal (table may not have matching data yet).

	return analytics, nil
}

// --- Internal helpers ---

// txExecer abstracts the Exec method on both *pgxpool.Pool and pgx.Tx for createProxyRouteInTx.
type txExecer interface {
	Exec(ctx context.Context, sql string, args ...any) (interface{ RowsAffected() int64 }, error)
}

// createProxyRouteInTx inserts a partner proxy route into the routes table within an existing transaction.
func createProxyRouteInTx(ctx context.Context, tx pgx.Tx, spec ProxyRouteSpec) error {
	routeID := uuid.New()
	routeName := fmt.Sprintf("partner-product-%s", spec.PartnerProductID)

	// Build a minimal route config with the partner's backend URL.
	routeConfig := map[string]any{
		"backend_url": spec.BackendURL,
		"extra_config": map[string]any{
			"partner_product_id": spec.PartnerProductID.String(),
		},
	}
	configJSON, err := json.Marshal(routeConfig)
	if err != nil {
		return fmt.Errorf("marshaling route config: %w", err)
	}

	checksum := fmt.Sprintf("%x", sha256.Sum256(configJSON))
	metadata := map[string]any{
		"partner_product_id": spec.PartnerProductID.String(),
		"source":             "marketplace",
	}
	metadataJSON, _ := json.Marshal(metadata)

	_, err = tx.Exec(ctx,
		`INSERT INTO routes (id, name, version, config, metadata, checksum, is_active, created_at, updated_at)
		 VALUES ($1, $2, 1, $3, $4, $5, true, NOW(), NOW())
		 ON CONFLICT (name) DO UPDATE SET config = EXCLUDED.config, updated_at = NOW()`,
		routeID, routeName, configJSON, metadataJSON, checksum,
	)
	if err != nil {
		return fmt.Errorf("inserting partner proxy route %s: %w", routeName, err)
	}
	return nil
}
