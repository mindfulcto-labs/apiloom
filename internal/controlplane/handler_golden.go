package controlplane

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/golden"
)

// GoldenApplier is the minimal applier interface used by the handler.
type GoldenApplier interface {
	Apply(ctx context.Context, req golden.ApplyRequest) (*golden.ApplyResult, error)
}

// GoldenHandler provides HTTP handlers for golden path template operations.
type GoldenHandler struct {
	store   golden.Store
	applier GoldenApplier
}

// RegisterGoldenRoutes mounts golden path endpoints on the router.
func RegisterGoldenRoutes(r chi.Router, store golden.Store, applier GoldenApplier) {
	h := &GoldenHandler{store: store, applier: applier}
	r.Get("/golden-paths", h.listTemplates)
	r.Post("/golden-paths/{slug}/apply", h.applyTemplate)
}

// listTemplates handles GET /golden-paths
// Returns all available templates (org-specific + system built-ins).
func (h *GoldenHandler) listTemplates(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org", err.Error())
		return
	}

	templates, err := h.store.List(r.Context(), orgID)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to list golden path templates")
		return
	}

	if templates == nil {
		templates = []golden.Template{}
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": templates})
}

// applyTemplate handles POST /golden-paths/{slug}/apply
// Creates a fully configured route from the specified template.
func (h *GoldenHandler) applyTemplate(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org", err.Error())
		return
	}

	var body struct {
		RouteName  string         `json:"route_name"`
		Endpoint   string         `json:"endpoint"`
		BackendURL string         `json:"backend_url"`
		Overrides  map[string]any `json:"overrides,omitempty"`
	}
	if err := decodeBody(r, &body); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid request body")
		return
	}

	req := golden.ApplyRequest{
		OrgID:        orgID,
		TemplateSlug: slug,
		RouteName:    body.RouteName,
		Endpoint:     body.Endpoint,
		BackendURL:   body.BackendURL,
		Overrides:    body.Overrides,
	}

	result, err := h.applier.Apply(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			WriteProblem(w, http.StatusNotFound, "not-found", "golden path template not found")
		case errors.Is(err, domain.ErrInvalidConfig):
			WriteProblem(w, http.StatusBadRequest, "invalid-config", err.Error())
		default:
			WriteProblem(w, http.StatusInternalServerError, "internal", "failed to apply golden path template")
		}
		return
	}

	WriteJSON(w, http.StatusCreated, result)
}

// nopGoldenRouteCreator is a no-op RouteCreator used when no pool is available.
type nopGoldenRouteCreator struct{}

func (n *nopGoldenRouteCreator) CreateRoute(_ context.Context, _, _, _ string, _ uuid.UUID, _ map[string]any) (uuid.UUID, error) {
	return uuid.New(), nil
}

func (n *nopGoldenRouteCreator) AttachBlock(_ context.Context, _ uuid.UUID, _ string, _ map[string]any) error {
	return nil
}
