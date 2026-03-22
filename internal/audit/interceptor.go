package audit

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/config"
)

const maxInterceptBodyBytes = 1 << 20 // 1MB

// MutationLogger is the interface used by MutationInterceptor to append audit entries.
// It is satisfied by *ImmutableLogger and by mock implementations in tests.
type MutationLogger interface {
	Append(ctx context.Context, entry ImmutableAuditEntry) (*ImmutableAuditEntry, error)
}

// NewMutationInterceptor returns chi middleware that audits all successful
// control plane mutations (POST, PUT, PATCH, DELETE). Read-only methods (GET, HEAD,
// OPTIONS) are passed through without audit. On 4xx or 5xx responses the audit
// entry is NOT appended — audit only records committed mutations.
//
// Append errors are logged at Warn level but never fail the HTTP response.
func NewMutationInterceptor(logger MutationLogger, diff *DiffComputer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only intercept mutation methods.
			switch r.Method {
			case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
				// Fall through to audit logic.
			default:
				next.ServeHTTP(w, r)
				return
			}

			// Buffer the request body so handlers can still read it.
			var reqBody []byte
			if r.Body != nil {
				limited := io.LimitReader(r.Body, maxInterceptBodyBytes)
				var err error
				reqBody, err = io.ReadAll(limited)
				if err != nil {
					// Body read error — pass through without capturing.
					slog.WarnContext(r.Context(), "mutation interceptor: failed to read request body", "error", err)
				}
				r.Body = io.NopCloser(bytes.NewReader(reqBody))
			}

			// Wrap the response writer to capture status code and body.
			cap := &responseCapture{
				ResponseWriter: w,
				buf:            &bytes.Buffer{},
				statusCode:     http.StatusOK,
			}

			next.ServeHTTP(cap, r)

			// Flush captured response to the real writer.
			cap.flush()

			// Only audit 2xx responses.
			if cap.statusCode < 200 || cap.statusCode >= 300 {
				return
			}

			appendAuditEntry(r.Context(), logger, diff, r, reqBody, cap.buf.Bytes())
		})
	}
}

// appendAuditEntry builds and appends the immutable audit entry.
func appendAuditEntry(
	ctx context.Context,
	logger MutationLogger,
	diff *DiffComputer,
	r *http.Request,
	reqBody []byte,
	respBody []byte,
) {
	resourceType := extractResourceType(r.URL.Path)
	operation := methodToOperation(r.Method)
	action := resourceType + "." + operation

	// Determine before/after based on method.
	// For DELETE: request body is empty, response body is the deleted resource.
	// For POST/PUT/PATCH: request body is "before" intent, response body is "after" state.
	var beforeJSON, afterJSON []byte
	switch r.Method {
	case http.MethodDelete:
		beforeJSON = respBody
		afterJSON = []byte(`{}`)
	default:
		if len(reqBody) == 0 {
			reqBody = []byte(`{}`)
		}
		beforeJSON = reqBody
		afterJSON = respBody
	}

	// Compute diff — if body is empty/non-JSON, use empty objects.
	if len(beforeJSON) == 0 {
		beforeJSON = []byte(`{}`)
	}
	if len(afterJSON) == 0 {
		afterJSON = []byte(`{}`)
	}

	diffResult, err := diff.ComputeDiff(beforeJSON, afterJSON)
	if err != nil {
		slog.WarnContext(ctx, "mutation interceptor: failed to compute diff",
			"action", action, "error", err)
		// Fall back to empty diff.
		diffResult = DiffResult{
			Before:  json.RawMessage(beforeJSON),
			After:   json.RawMessage(afterJSON),
			Changes: nil,
		}
	}

	details, err := json.Marshal(map[string]interface{}{
		"before":  diffResult.Before,
		"after":   diffResult.After,
		"changes": diffResult.Changes,
	})
	if err != nil {
		slog.WarnContext(ctx, "mutation interceptor: failed to marshal details", "error", err)
		details = json.RawMessage(`{}`)
	}

	// Extract actor info from context.
	actorType, actorID := extractActor(ctx)

	// Extract org ID from context.
	orgID, _ := config.OrgFromContext(ctx)

	// Extract resource ID from chi URL params.
	resourceID := chi.URLParamFromCtx(ctx, "id")

	// Extract IP from RemoteAddr.
	ip := extractIP(r.RemoteAddr)

	entry := ImmutableAuditEntry{
		OrgID:        orgID,
		ActorType:    actorType,
		ActorID:      actorID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Details:      json.RawMessage(details),
		IP:           ip,
	}

	if _, err := logger.Append(ctx, entry); err != nil {
		slog.WarnContext(ctx, "mutation interceptor: failed to append audit entry",
			"action", action, "error", err)
	}
}

// extractResourceType extracts the resource type from the URL path.
// For /api/v1/routes/{id} -> "route" (strips trailing 's' for plural).
func extractResourceType(path string) string {
	// Remove leading slash and split.
	parts := strings.Split(strings.Trim(path, "/"), "/")
	// Find the segment after "v1" (or "api/v1").
	for i, part := range parts {
		if part == "v1" && i+1 < len(parts) {
			resource := parts[i+1]
			// Singularize by stripping trailing 's' for common cases.
			return singularize(resource)
		}
	}
	// Fallback: use the last non-UUID path segment.
	for i := len(parts) - 1; i >= 0; i-- {
		if !isUUIDLike(parts[i]) && parts[i] != "" {
			return singularize(parts[i])
		}
	}
	return "unknown"
}

// singularize converts common plural resource names to singular.
func singularize(name string) string {
	// Handle irregular plurals first.
	switch name {
	case "backends":
		return "backend"
	case "routes":
		return "route"
	case "consumers":
		return "consumer"
	case "plugins":
		return "plugin"
	case "agents":
		return "agent"
	case "webhooks":
		return "webhook"
	case "environments":
		return "environment"
	case "versions":
		return "version"
	}
	// Generic: strip trailing 's'.
	if strings.HasSuffix(name, "s") && len(name) > 1 {
		return name[:len(name)-1]
	}
	return name
}

// isUUIDLike returns true if the string looks like a UUID.
func isUUIDLike(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}

// methodToOperation maps HTTP methods to past-tense operation names.
func methodToOperation(method string) string {
	switch method {
	case http.MethodPost:
		return "created"
	case http.MethodDelete:
		return "deleted"
	default: // PUT, PATCH
		return "updated"
	}
}

// extractActor returns the actor type and ID from the request context.
// Uses "system" as default actor ID when no identity is present.
func extractActor(ctx context.Context) (ActorType, string) {
	// Check for agent claim in context (set by agent auth middleware).
	if agentID, ok := ctx.Value(agentClaimKey{}).(string); ok && agentID != "" {
		return ActorAgent, agentID
	}
	// Check for user sub claim (set by JWT auth middleware).
	if userID, ok := ctx.Value(userSubKey{}).(string); ok && userID != "" {
		return ActorUser, userID
	}
	return ActorUser, "system"
}

// agentClaimKey is the context key for agent identity.
type agentClaimKey struct{}

// userSubKey is the context key for JWT sub claim.
type userSubKey struct{}

// extractIP strips the port from an addr string like "1.2.3.4:5678".
func extractIP(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}

// responseCapture wraps an http.ResponseWriter to capture status code and body.
type responseCapture struct {
	http.ResponseWriter
	buf        *bytes.Buffer
	statusCode int
	written    bool
}

func (rc *responseCapture) WriteHeader(code int) {
	rc.statusCode = code
	rc.written = true
}

func (rc *responseCapture) Write(b []byte) (int, error) {
	if !rc.written {
		rc.statusCode = http.StatusOK
		rc.written = true
	}
	return rc.buf.Write(b)
}

// flush writes the captured response to the underlying ResponseWriter.
func (rc *responseCapture) flush() {
	rc.ResponseWriter.WriteHeader(rc.statusCode)
	if rc.buf.Len() > 0 {
		_, _ = rc.ResponseWriter.Write(rc.buf.Bytes())
	}
}
