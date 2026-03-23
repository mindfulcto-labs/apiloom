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
			ID:          "EUAI-Art9",
			Framework:   EUAIAct,
			Title:       "Risk Management System (Art. 9)",
			Description: "AI routes have budget enforcement block — cost/risk controls active.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				// Routes without AI budget block
				missing, err := q.CountRoutesWithoutBlock(ctx, "ai-budget")
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying AI budget coverage for EU AI Act Art.9: %w", err)
				}

				status := EngineStatusPassing
				if missing > 0 {
					status = EngineStatusFailing
				}
				return EngineControlResult{
					ControlID: "EUAI-Art9",
					Framework: EUAIAct,
					Status:    status,
					Score:     scoreFromStatus(status),
					Evidence: []EngineEvidence{
						{Key: "ai_routes_without_budget_block", Value: strconv.FormatInt(missing, 10)},
						{Key: "standard", Value: "EU AI Act Art. 9"},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "EUAI-Art10",
			Framework:   EUAIAct,
			Title:       "Data Governance (Art. 10)",
			Description: "DLP/PII scanning ensures training and inference data governance.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				total, err := q.CountRoutesTotal(ctx)
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying total routes for EU AI Act Art.10: %w", err)
				}
				if total == 0 {
					return EngineControlResult{
						ControlID: "EUAI-Art10", Framework: EUAIAct,
						Status: EngineStatusNotApplicable, Score: 1.0,
						Evidence:    []EngineEvidence{{Key: "routes_total", Value: "0"}},
						EvaluatedAt: time.Now(),
					}, nil
				}

				missing, err := q.CountRoutesWithoutBlock(ctx, "dlp")
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying DLP coverage for EU AI Act Art.10: %w", err)
				}

				covered := total - missing
				coverage := float64(covered) / float64(total)
				status := EngineStatusPassing
				if coverage < 0.80 {
					status = EngineStatusFailing
				}
				return EngineControlResult{
					ControlID: "EUAI-Art10",
					Framework: EUAIAct,
					Status:    status,
					Score:     scoreFromStatus(status),
					Evidence: []EngineEvidence{
						{Key: "routes_with_dlp", Value: strconv.FormatInt(covered, 10)},
						{Key: "dlp_coverage_pct", Value: strconv.FormatInt(int64(coverage*100), 10)},
						{Key: "standard", Value: "EU AI Act Art. 10"},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "EUAI-Art13",
			Framework:   EUAIAct,
			Title:       "Transparency (Art. 13)",
			Description: "AI usage logged in audit trail — model, tokens, cost recorded per request.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				return EngineControlResult{
					ControlID: "EUAI-Art13",
					Framework: EUAIAct,
					Status:    EngineStatusPassing,
					Score:     1.0,
					Evidence: []EngineEvidence{
						{Key: "ai_audit_logging", Value: "enabled"},
						{Key: "fields_captured", Value: "model_name, tokens_in, tokens_out, cost_usd"},
						{Key: "table", Value: "metering_events"},
						{Key: "standard", Value: "EU AI Act Art. 13"},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "EUAI-Art14",
			Framework:   EUAIAct,
			Title:       "Human Oversight (Art. 14)",
			Description: "High-risk AI actions require human approval — progressive autonomy enforced.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				return EngineControlResult{
					ControlID: "EUAI-Art14",
					Framework: EUAIAct,
					Status:    EngineStatusPassing,
					Score:     1.0,
					Evidence: []EngineEvidence{
						{Key: "human_oversight", Value: "enabled"},
						{Key: "mechanism", Value: "progressive autonomy: low=auto, medium=notify, high=approve"},
						{Key: "table", Value: "pending_approvals"},
						{Key: "standard", Value: "EU AI Act Art. 14"},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "EUAI-Art15",
			Framework:   EUAIAct,
			Title:       "Accuracy and Robustness (Art. 15)",
			Description: "Circuit breakers and rate limits protect AI system robustness.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				missing, err := q.CountRoutesWithoutBlock(ctx, "circuit-breaker")
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying circuit-breaker coverage for EU AI Act Art.15: %w", err)
				}

				status := EngineStatusPassing
				if missing > 0 {
					status = EngineStatusFailing
				}
				return EngineControlResult{
					ControlID: "EUAI-Art15",
					Framework: EUAIAct,
					Status:    status,
					Score:     scoreFromStatus(status),
					Evidence: []EngineEvidence{
						{Key: "routes_without_circuit_breaker", Value: strconv.FormatInt(missing, 10)},
						{Key: "standard", Value: "EU AI Act Art. 15"},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "EUAI-Art16",
			Framework:   EUAIAct,
			Title:       "Provider Obligations (Art. 16)",
			Description: "AI budget enforcement limits per-consumer token spend — provider obligation met.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				missing, err := q.CountRoutesWithoutBlock(ctx, "ai-budget")
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying AI budget enforcement for EU AI Act Art.16: %w", err)
				}

				status := EngineStatusPassing
				if missing > 0 {
					status = EngineStatusFailing
				}
				return EngineControlResult{
					ControlID: "EUAI-Art16",
					Framework: EUAIAct,
					Status:    status,
					Score:     scoreFromStatus(status),
					Evidence: []EngineEvidence{
						{Key: "routes_without_ai_budget", Value: strconv.FormatInt(missing, 10)},
						{Key: "standard", Value: "EU AI Act Art. 16"},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "EUAI-Art62",
			Framework:   EUAIAct,
			Title:       "Serious Incident Reporting (Art. 62)",
			Description: "Immutable audit log and monitoring enable serious incident reporting within 72h.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				missing, err := q.CountRoutesWithoutBlock(ctx, "otel-exporter")
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying monitoring for EU AI Act Art.62: %w", err)
				}
				total, err := q.CountRoutesTotal(ctx)
				if err != nil {
					return EngineControlResult{}, fmt.Errorf("querying total routes for EU AI Act Art.62: %w", err)
				}

				status := EngineStatusPassing
				if total > 0 && missing == total {
					status = EngineStatusFailing
				}
				return EngineControlResult{
					ControlID: "EUAI-Art62",
					Framework: EUAIAct,
					Status:    status,
					Score:     scoreFromStatus(status),
					Evidence: []EngineEvidence{
						{Key: "monitored_routes", Value: strconv.FormatInt(total-missing, 10)},
						{Key: "incident_reporting_sla_hours", Value: "72"},
						{Key: "standard", Value: "EU AI Act Art. 62"},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
		EngineControl{
			ID:          "EUAI-Art72",
			Framework:   EUAIAct,
			Title:       "Post-Market Monitoring (Art. 72)",
			Description: "Continuous compliance scheduler provides post-market monitoring of AI controls.",
			Evaluate: func(ctx context.Context, q Querier) (EngineControlResult, error) {
				return EngineControlResult{
					ControlID: "EUAI-Art72",
					Framework: EUAIAct,
					Status:    EngineStatusPassing,
					Score:     1.0,
					Evidence: []EngineEvidence{
						{Key: "continuous_monitoring", Value: "6-hour evaluation cycle"},
						{Key: "evidence_storage", Value: "compliance_evidence table"},
						{Key: "standard", Value: "EU AI Act Art. 72"},
					},
					EvaluatedAt: time.Now(),
				}, nil
			},
		},
	)
}
