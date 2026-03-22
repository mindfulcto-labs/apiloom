package controlplane

import (
	"net/http"
	"strings"

	"github.com/flexgateway/flexgateway/internal/authz"
	"github.com/flexgateway/flexgateway/internal/config"
)

// mutationMethods is the set of HTTP methods that require authorization.
var mutationMethods = map[string]bool{
	http.MethodPost:   true,
	http.MethodPut:    true,
	http.MethodPatch:  true,
	http.MethodDelete: true,
}

// resourceFromPath extracts a singular resource name from a URL path.
// "/api/v1/routes/abc-123" -> "route"
// "/api/v1/consumers"      -> "consumer"
// Falls back to "resource" for unknown paths.
func resourceFromPath(path string) string {
	// Strip /api/v1/ prefix and get first segment.
	path = strings.TrimPrefix(path, "/api/v1/")
	parts := strings.SplitN(path, "/", 2)
	if len(parts) == 0 || parts[0] == "" {
		return "resource"
	}
	segment := parts[0]

	// Singularize known resource segments.
	switch segment {
	case "routes":
		return "route"
	case "backends":
		return "backend"
	case "consumers":
		return "consumer"
	case "agents":
		return "agent"
	case "plugins":
		return "plugin"
	case "webhooks":
		return "webhook"
	case "environments":
		return "environment"
	case "config":
		return "config"
	case "billing":
		return "billing"
	case "partners":
		return "partner"
	case "marketplace":
		return "listing"
	case "import":
		return "import"
	case "sso":
		return "sso"
	case "compliance":
		return "compliance"
	case "audit":
		return "audit"
	default:
		return "resource"
	}
}

// PerRequestAuthzMiddleware enforces Authorizer.Check on all mutation requests
// (POST, PUT, PATCH, DELETE). GET, HEAD, and OPTIONS pass through without authz.
//
// UserID is extracted from the X-User-ID header (transitional; replaced by JWT in a future phase).
// OrgID is extracted from context via config.OrgFromContext (set by OrgContextMiddleware).
//
// Fail-closed: authorizer errors return HTTP 500, not fail-open 200.
// Denied requests return RFC 7807 HTTP 403.
// Authorized requests store the AuthzResult in the request context via authz.ContextWithGrant.
func PerRequestAuthzMiddleware(authorizer authz.Authorizer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only enforce authz on mutation methods.
			if !mutationMethods[r.Method] {
				next.ServeHTTP(w, r)
				return
			}

			// Extract OrgID from context (set by OrgContextMiddleware).
			orgID, err := config.OrgFromContext(r.Context())
			if err != nil {
				WriteProblem(w, http.StatusBadRequest, "missing-org-context",
					"organization context is required for mutations")
				return
			}

			// Extract UserID from X-User-ID header (transitional).
			userID := r.Header.Get("X-User-ID")
			if userID == "" {
				WriteProblem(w, http.StatusForbidden, "forbidden",
					"X-User-ID header is required for mutation requests")
				return
			}

			resource := resourceFromPath(r.URL.Path)
			action := methodToAction(r.Method)

			result, err := authorizer.Check(r.Context(), authz.AuthzRequest{
				UserID:   userID,
				OrgID:    orgID,
				Resource: resource,
				Action:   action,
			})
			if err != nil {
				// Fail-closed: authorizer errors block the request (never fail-open).
				WriteProblem(w, http.StatusInternalServerError, "authz-error",
					"authorization check failed")
				return
			}

			if !result.Allowed {
				WriteProblem(w, http.StatusForbidden, "forbidden",
					"you do not have permission to perform this action")
				return
			}

			// Store the grant result in context for handlers to inspect.
			ctx := authz.ContextWithGrant(r.Context(), result)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// methodToAction maps an HTTP method to an authz action string.
func methodToAction(method string) string {
	switch method {
	case http.MethodPost:
		return "write"
	case http.MethodPut, http.MethodPatch:
		return "write"
	case http.MethodDelete:
		return "delete"
	default:
		return "read"
	}
}
