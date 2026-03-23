package controlplane

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/obs"
)

// validWidgetTypes allowlist for widget type validation.
var validWidgetTypes = map[string]bool{
	"metric_card": true,
	"line_chart":  true,
	"bar_chart":   true,
	"heatmap":     true,
	"alert_list":  true,
	"ai_cost":     true,
}

// -- Handler ----------------------------------------------------------

// ObsDashboardsHandler serves the dashboard CRUD endpoints.
type ObsDashboardsHandler struct {
	store obs.DashboardStore
}

// NewObsDashboardsHandler creates a new dashboards handler.
func NewObsDashboardsHandler(store obs.DashboardStore) *ObsDashboardsHandler {
	return &ObsDashboardsHandler{store: store}
}

// RegisterObsDashboardsRoutes registers dashboard routes.
// NOTE: /default must be registered before /{id} to avoid routing conflict.
func RegisterObsDashboardsRoutes(mux *http.ServeMux, h *ObsDashboardsHandler) {
	mux.HandleFunc("GET /api/v1/obs/dashboards", h.handleList)
	mux.HandleFunc("POST /api/v1/obs/dashboards", h.handleCreate)
	mux.HandleFunc("GET /api/v1/obs/dashboards/default", h.handleGetDefault)
	mux.HandleFunc("GET /api/v1/obs/dashboards/{id}", h.handleGet)
	mux.HandleFunc("PATCH /api/v1/obs/dashboards/{id}", h.handlePatch)
	mux.HandleFunc("DELETE /api/v1/obs/dashboards/{id}", h.handleDelete)
}

func (h *ObsDashboardsHandler) handleList(w http.ResponseWriter, r *http.Request) {
	orgID := orgIDFromRequest(r)

	dashboards, err := h.store.List(r.Context(), orgID)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to list dashboards")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": dashboards})
}

func (h *ObsDashboardsHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 256*1024))
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-body", "failed to read request body")
		return
	}

	var req struct {
		Name      string             `json:"name"`
		IsDefault bool               `json:"is_default"`
		Widgets   []obs.WidgetConfig `json:"widgets"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-json", "invalid JSON body")
		return
	}
	if req.Name == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "name is required")
		return
	}
	if len(req.Name) > 100 {
		WriteProblem(w, http.StatusBadRequest, "validation", "name must be 100 characters or fewer")
		return
	}
	if req.Widgets == nil {
		req.Widgets = []obs.WidgetConfig{}
	}
	for _, wg := range req.Widgets {
		if !validWidgetTypes[wg.Type] {
			WriteProblem(w, http.StatusBadRequest, "validation", "invalid widget type: "+wg.Type)
			return
		}
	}

	orgID := orgIDFromRequest(r)
	created, err := h.store.Create(r.Context(), obs.Dashboard{
		OrgID:     orgID,
		Name:      req.Name,
		IsDefault: req.IsDefault,
		Widgets:   req.Widgets,
	})
	if err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			WriteProblem(w, http.StatusConflict, "conflict", "a dashboard with this name already exists")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to create dashboard")
		return
	}

	w.Header().Set("Location", "/api/v1/obs/dashboards/"+created.ID.String())
	WriteJSON(w, http.StatusCreated, created)
}

func (h *ObsDashboardsHandler) handleGetDefault(w http.ResponseWriter, r *http.Request) {
	orgID := orgIDFromRequest(r)

	d, err := h.store.GetDefault(r.Context(), orgID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "no default dashboard set")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to get default dashboard")
		return
	}

	WriteJSON(w, http.StatusOK, d)
}

func (h *ObsDashboardsHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-id", "id must be a valid UUID")
		return
	}

	d, err := h.store.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "dashboard not found")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to get dashboard")
		return
	}

	WriteJSON(w, http.StatusOK, d)
}

func (h *ObsDashboardsHandler) handlePatch(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-id", "id must be a valid UUID")
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 256*1024))
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-body", "failed to read request body")
		return
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-json", "invalid JSON body")
		return
	}

	var updates obs.DashboardUpdate

	if v, ok := raw["name"]; ok {
		var name string
		if err := json.Unmarshal(v, &name); err != nil {
			WriteProblem(w, http.StatusBadRequest, "validation", "invalid name")
			return
		}
		updates.Name = &name
	}
	if v, ok := raw["is_default"]; ok {
		var isDefault bool
		if err := json.Unmarshal(v, &isDefault); err != nil {
			WriteProblem(w, http.StatusBadRequest, "validation", "invalid is_default")
			return
		}
		updates.IsDefault = &isDefault
	}
	if v, ok := raw["widgets"]; ok {
		var widgets []obs.WidgetConfig
		if err := json.Unmarshal(v, &widgets); err != nil {
			WriteProblem(w, http.StatusBadRequest, "validation", "invalid widgets")
			return
		}
		if widgets == nil {
			widgets = []obs.WidgetConfig{}
		}
		updates.Widgets = widgets
	}

	updated, err := h.store.Update(r.Context(), id, updates)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "dashboard not found")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to update dashboard")
		return
	}

	WriteJSON(w, http.StatusOK, updated)
}

func (h *ObsDashboardsHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-id", "id must be a valid UUID")
		return
	}

	if err := h.store.Delete(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "dashboard not found")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to delete dashboard")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
