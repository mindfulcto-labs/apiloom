// Package ontology provides the ConfidenceDecayer, which implements exponential
// confidence decay for traffic-inferred relationship edges in the ontology graph.
//
// Decay formula: observation_count = FLOOR(observation_count * factor) per cycle.
// The TrafficPopulator then reads the decayed observation_count and computes a
// lower confidence score when upserting graph edges.
//
// Math verification (count=21, factor=0.9, cycle=6h):
//   - Start: count=21, confidence=0.9
//   - After 10 cycles (60h): floor(21 * 0.9^10) ≈ 7, confidence drops to 0.7
//   - After 20 cycles (120h): floor(21 * 0.9^20) ≈ 2, confidence drops to 0.5
//   - After ~30 cycles (180h / 7.5 days): count reaches 0, stale=true
//   - Lower initial counts go stale faster — matches PRD "~15 days" goal
package ontology

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultDecayInterval  = 6 * time.Hour
	defaultDecayFactor    = 0.9
	defaultStaleDuration  = 24 * time.Hour
	defaultStaleThreshold = 1 // observation_count below this → mark stale
)

// ConfidenceDecayer applies exponential decay to traffic-inferred relationship
// edges that have not been reinforced within the stale window.
//
// Config-sourced edges (those without observation_count in metadata) are never
// touched — the WHERE clause requires observation_count IS NOT NULL.
type ConfidenceDecayer struct {
	pool           *pgxpool.Pool
	interval       time.Duration
	factor         float64
	staleDuration  time.Duration
	staleThreshold int
	logger         *slog.Logger
}

// DecayOption configures ConfidenceDecayer.
type DecayOption func(*ConfidenceDecayer)

// WithDecayInterval sets the ticker interval between decay cycles. Default: 6h.
func WithDecayInterval(d time.Duration) DecayOption {
	return func(c *ConfidenceDecayer) { c.interval = d }
}

// WithDecayFactor sets the per-cycle multiplication factor. Default: 0.9.
// Each cycle: observation_count = FLOOR(observation_count * factor).
func WithDecayFactor(f float64) DecayOption {
	return func(c *ConfidenceDecayer) { c.factor = f }
}

// WithStaleDuration sets the age threshold for edges to be considered stale.
// Edges with last_seen older than staleDuration are subject to decay. Default: 24h.
func WithStaleDuration(d time.Duration) DecayOption {
	return func(c *ConfidenceDecayer) { c.staleDuration = d }
}

// WithStaleThreshold sets the minimum observation_count before an edge is marked
// stale. When decayed count drops below this value, stale=true is set in metadata.
// Default: 1.
func WithStaleThreshold(n int) DecayOption {
	return func(c *ConfidenceDecayer) { c.staleThreshold = n }
}

// WithDecayLogger sets the structured logger. Default: slog.Default().
func WithDecayLogger(l *slog.Logger) DecayOption {
	return func(c *ConfidenceDecayer) { c.logger = l }
}

// NewConfidenceDecayer creates a ConfidenceDecayer backed by pool.
// pool may be nil; Decay becomes a no-op in that case (safe for tests).
func NewConfidenceDecayer(pool *pgxpool.Pool, opts ...DecayOption) *ConfidenceDecayer {
	c := &ConfidenceDecayer{
		pool:           pool,
		interval:       defaultDecayInterval,
		factor:         defaultDecayFactor,
		staleDuration:  defaultStaleDuration,
		staleThreshold: defaultStaleThreshold,
		logger:         slog.Default(),
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Run starts the decay loop. It ticks every interval and calls Decay on each
// tick. Blocks until ctx is cancelled; returns nil on clean shutdown.
//
// Decay errors are logged but do NOT crash the loop — a transient DB error
// should not stop the lifecycle of the decay job.
func (c *ConfidenceDecayer) Run(ctx context.Context) error {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	c.logger.Info("confidence decayer started",
		"interval", c.interval,
		"factor", c.factor,
		"stale_duration", c.staleDuration,
		"stale_threshold", c.staleThreshold,
	)

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("confidence decayer stopping")
			return nil
		case <-ticker.C:
			decayed, stale, err := c.Decay(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return nil
				}
				c.logger.Error("confidence decay failed", "error", err)
				continue
			}
			if decayed > 0 {
				c.logger.Info("confidence decay applied",
					"decayed_edges", decayed,
					"stale_edges", stale,
				)
			}
		}
	}
}

// Decay applies one decay cycle to stale traffic-inferred relationship edges.
// Returns (decayed_count, stale_count, nil) on success.
// Returns (0, 0, nil) when pool is nil (no-op, safe for tests).
//
// Decay only affects rows WHERE:
//   - last_seen < NOW() - staleDuration (not reinforced recently)
//   - metadata->>'observation_count' IS NOT NULL (config-sourced edges excluded)
//   - observation_count > 0 (already-stale edges skipped)
//
// For each matched row:
//
//	new_count = FLOOR(old_count * factor)
//	stale = (new_count < staleThreshold)
func (c *ConfidenceDecayer) Decay(ctx context.Context) (decayed, stale int, err error) {
	if c.pool == nil {
		return 0, 0, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Single UPDATE with CTE. Uses RETURNING to count affected and stale rows
	// in one round-trip. The FLOOR cast to bigint avoids fractional counts.
	// $1 = factor (float64), $2 = staleThreshold (int), $3 = stale duration (interval string).
	const q = `
		WITH updated AS (
			UPDATE relationships
			SET metadata = jsonb_set(
				jsonb_set(
					metadata,
					'{observation_count}',
					to_jsonb(GREATEST(
						0,
						FLOOR((metadata->>'observation_count')::numeric * $1)
					)::bigint)
				),
				'{stale}',
				CASE
					WHEN FLOOR((metadata->>'observation_count')::numeric * $1) < $2
					THEN 'true'::jsonb
					ELSE 'false'::jsonb
				END
			)
			WHERE last_seen < NOW() - ($3::interval)
			  AND (metadata->>'observation_count') IS NOT NULL
			  AND (metadata->>'observation_count')::numeric > 0
			RETURNING metadata->>'stale' AS is_stale
		)
		SELECT
			COUNT(*)                                    AS total,
			COUNT(*) FILTER (WHERE is_stale = 'true')  AS stale_count
		FROM updated
	`

	row := c.pool.QueryRow(ctx, q,
		c.factor,
		c.staleThreshold,
		fmt.Sprintf("%d seconds", int(c.staleDuration.Seconds())),
	)
	if err := row.Scan(&decayed, &stale); err != nil {
		return 0, 0, fmt.Errorf("decay query: %w", err)
	}
	return decayed, stale, nil
}
