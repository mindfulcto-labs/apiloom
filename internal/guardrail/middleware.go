package guardrail

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"
)

// EngineChecker is the minimal interface the middleware requires from the guardrail engine.
type EngineChecker interface {
	Check(ctx context.Context, route RouteConfig) ([]Violation, error)
}

// NewMiddleware returns a chi-compatible middleware that enforces guardrails
// on POST, PUT, and PATCH requests. GET, DELETE, and OPTIONS bypass the check.
//
// orgIDFromCtx extracts the organization ID from the request context.
// routeConfigFromBody parses the request body into a RouteConfig.
// The body is buffered so the downstream handler can still read it.
func NewMiddleware(
	engine EngineChecker,
	orgIDFromCtx func(*http.Request) uuid.UUID,
	routeConfigFromBody func(*http.Request) (RouteConfig, error),
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only check write methods.
			switch r.Method {
			case http.MethodPost, http.MethodPut, http.MethodPatch:
				// fall through to guardrail check
			default:
				next.ServeHTTP(w, r)
				return
			}

			// Buffer the body so it can be read twice.
			body, err := io.ReadAll(io.LimitReader(r.Body, 10<<20))
			if err != nil {
				writeProblemJSON(w, http.StatusBadRequest, "request-read-error", "failed to read request body")
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))

			// Parse route config from buffered body.
			routeConfig, err := routeConfigFromBody(r)
			if err != nil {
				writeProblemJSON(w, http.StatusBadRequest, "parse-error", fmt.Sprintf("invalid request body: %s", err.Error()))
				return
			}
			routeConfig.OrgID = orgIDFromCtx(r)

			// Reset body for downstream handler.
			r.Body = io.NopCloser(bytes.NewReader(body))

			// Evaluate guardrails — fail-closed on error.
			violations, err := engine.Check(r.Context(), routeConfig)
			if err != nil {
				writeProblemJSON(w, http.StatusInternalServerError, "guardrail-check-error", "guardrail check failed")
				return
			}

			if len(violations) > 0 {
				writeViolationsJSON(w, violations)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// problem is an RFC 7807 Problem Details response body.
type problem struct {
	Type       string      `json:"type"`
	Title      string      `json:"title"`
	Status     int         `json:"status"`
	Detail     string      `json:"detail"`
	Violations []violation `json:"violations,omitempty"`
}

// violation is a single guardrail breach entry in the problem body.
type violation struct {
	GuardrailName string   `json:"guardrail_name"`
	RuleType      RuleType `json:"rule_type"`
	RuleValue     string   `json:"rule_value"`
	Detail        string   `json:"detail"`
}

func writeProblemJSON(w http.ResponseWriter, status int, errType, detail string) {
	p := problem{
		Type:   fmt.Sprintf("https://apiloom.io/errors/%s", errType),
		Title:  http.StatusText(status),
		Status: status,
		Detail: detail,
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(p)
}

func writeViolationsJSON(w http.ResponseWriter, violations []Violation) {
	vs := make([]violation, len(violations))
	for i, v := range violations {
		vs[i] = violation{
			GuardrailName: v.GuardrailName,
			RuleType:      v.RuleType,
			RuleValue:     v.RuleValue,
			Detail:        v.Detail,
		}
	}
	p := problem{
		Type:       "https://apiloom.io/errors/guardrail-violation",
		Title:      "Guardrail Violation",
		Status:     http.StatusBadRequest,
		Detail:     fmt.Sprintf("Route configuration violates %d guardrail(s)", len(violations)),
		Violations: vs,
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(p)
}
