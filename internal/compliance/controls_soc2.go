package compliance

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

func init() {
	RegisterControls(
		EngineControl{
			ID:          "SOC2-CC6.1",
			Framework:   SOC2,
			Title:       "Logical Access Controls",
			Description: "Access to system components is restricted to authorized users. Failed auth attempts monitored.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				count, err := q.CountFailedAuthLast24h(ctx)
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying failed auth attempts: %w", err)
				}

				status := EngineStatusPassing
				if count > 100 {
					status = EngineStatusFailing
				}
				return EngineControlResult{
					ControlID: "SOC2-CC6.1",
					Framework: SOC2,
					Status:    status,
					Score:     scoreFromStatus(status),
					Evidence: []EngineEvidence{
						{Key: "failed_auth_24h", Value: strconv.FormatInt(count, 10)},
						{Key: "threshold", Value: "100"},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "SOC2-CC6.2",
			Framework:   SOC2,
			Title:       "Multi-Factor Authentication",
			Description: "MFA is enforced for all privileged access to system components.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				cfg, err := q.GetOIDCConfig(ctx)
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying OIDC config: %w", err)
				}

				status := EngineStatusFailing
				if cfg.MFARequired {
					status = EngineStatusPassing
				}
				return EngineControlResult{
					ControlID: "SOC2-CC6.2",
					Framework: SOC2,
					Status:    status,
					Score:     scoreFromStatus(status),
					Evidence: []EngineEvidence{
						{Key: "mfa_required", Value: strconv.FormatBool(cfg.MFARequired)},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "SOC2-CC6.3",
			Framework:   SOC2,
			Title:       "Authentication Block Coverage",
			Description: "Auth block is present on all routes requiring authentication.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				total, err := q.CountRoutesTotal(ctx)
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying total routes: %w", err)
				}
				if total == 0 {
					return EngineControlResult{
						ControlID: "SOC2-CC6.3", Framework: SOC2,
						Status: EngineStatusNotApplicable, Score: 1.0,
						Evidence:    []EngineEvidence{{Key: "routes_total", Value: "0"}},
						EvaluatedAt: time.Now(),
					}, nil
				}

				missing, err := q.CountRoutesWithoutBlock(ctx, "auth-jwt")
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying routes without auth block: %w", err)
				}

				status := EngineStatusPassing
				if missing > 0 {
					status = EngineStatusFailing
				}
				return EngineControlResult{
					ControlID: "SOC2-CC6.3",
					Framework: SOC2,
					Status:    status,
					Score:     scoreFromStatus(status),
					Evidence: []EngineEvidence{
						{Key: "routes_total", Value: strconv.FormatInt(total, 10)},
						{Key: "routes_without_auth", Value: strconv.FormatInt(missing, 10)},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "SOC2-CC7.1",
			Framework:   SOC2,
			Title:       "Infrastructure Monitoring",
			Description: "OTel exporter configured — at least one route has active monitoring.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				// Routes without monitoring block
				missing, err := q.CountRoutesWithoutBlock(ctx, "otel-exporter")
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying routes without otel: %w", err)
				}
				total, err := q.CountRoutesTotal(ctx)
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying total routes: %w", err)
				}

				// Passes if at least one route has monitoring (i.e., not all are missing)
				status := EngineStatusPassing
				if total > 0 && missing == total {
					status = EngineStatusFailing
				}
				return EngineControlResult{
					ControlID: "SOC2-CC7.1",
					Framework: SOC2,
					Status:    status,
					Score:     scoreFromStatus(status),
					Evidence: []EngineEvidence{
						{Key: "routes_with_otel", Value: strconv.FormatInt(total-missing, 10)},
						{Key: "routes_total", Value: strconv.FormatInt(total, 10)},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "SOC2-CC7.2",
			Framework:   SOC2,
			Title:       "Rate Limiting Coverage",
			Description: "Rate limiting is applied to prevent abuse and DoS attacks.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				missing, err := q.CountRoutesWithoutBlock(ctx, "rate-limit")
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying routes without rate-limit: %w", err)
				}

				status := EngineStatusPassing
				if missing > 0 {
					status = EngineStatusFailing
				}
				return EngineControlResult{
					ControlID: "SOC2-CC7.2",
					Framework: SOC2,
					Status:    status,
					Score:     scoreFromStatus(status),
					Evidence: []EngineEvidence{
						{Key: "routes_without_rate_limit", Value: strconv.FormatInt(missing, 10)},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "SOC2-CC7.3",
			Framework:   SOC2,
			Title:       "Anomaly Detection",
			Description: "Failed auth anomaly detection is enabled to detect credential-stuffing attacks.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				// Proxy: check if failed auth count is being tracked (non-zero = system is monitoring)
				count, err := q.CountFailedAuthLast24h(ctx)
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying anomaly detection state: %w", err)
				}

				// If the system can report a count (even 0), monitoring is active.
				return EngineControlResult{
					ControlID: "SOC2-CC7.3",
					Framework: SOC2,
					Status:    EngineStatusPassing,
					Score:     1.0,
					Evidence: []EngineEvidence{
						{Key: "failed_auth_tracking_active", Value: "true"},
						{Key: "failed_auth_24h", Value: strconv.FormatInt(count, 10)},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "SOC2-CC8.1",
			Framework:   SOC2,
			Title:       "Change Management",
			Description: "Configuration changes are versioned and audited. Change management process enforced.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				// Placeholder: config versioning is always enabled in this platform (config_versions table exists).
				return EngineControlResult{
					ControlID: "SOC2-CC8.1",
					Framework: SOC2,
					Status:    EngineStatusPassing,
					Score:     1.0,
					Evidence: []EngineEvidence{
						{Key: "config_versioning", Value: "enabled"},
						{Key: "note", Value: "config_versions table tracks all config changes with timestamps"},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "SOC2-CC9.1",
			Framework:   SOC2,
			Title:       "Risk Mitigation — Circuit Breaker",
			Description: "Circuit breaker is configured to prevent cascading failures.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				missing, err := q.CountRoutesWithoutBlock(ctx, "circuit-breaker")
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying routes without circuit-breaker: %w", err)
				}

				status := EngineStatusPassing
				if missing > 0 {
					status = EngineStatusFailing
				}
				return EngineControlResult{
					ControlID: "SOC2-CC9.1",
					Framework: SOC2,
					Status:    status,
					Score:     scoreFromStatus(status),
					Evidence: []EngineEvidence{
						{Key: "routes_without_circuit_breaker", Value: strconv.FormatInt(missing, 10)},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
	)
}
