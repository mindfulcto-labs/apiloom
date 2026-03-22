package controlplane

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/importer"
)

const maxImportFileBytes = 10 << 20 // 10MB

// ImportApplyRequest is the JSON body for the import apply endpoint.
type ImportApplyRequest struct {
	Routes   []importer.RouteSpec   `json:"routes"`
	Backends []importer.BackendSpec `json:"backends"`
	Prefix   string                 `json:"prefix,omitempty"`
}

// ImportApplyResponse summarizes the result of an import apply operation.
type ImportApplyResponse struct {
	Created int `json:"created"`
	Skipped int `json:"skipped"`
}

// ImportHandler handles import preview and apply operations for multiple formats.
type ImportHandler struct {
	routeConfigStore   RouteConfigStore
	backendConfigStore BackendConfigStore
}

// NewImportHandler creates an ImportHandler with the given stores.
func NewImportHandler(routeStore RouteConfigStore, backendStore BackendConfigStore) *ImportHandler {
	return &ImportHandler{
		routeConfigStore:   routeStore,
		backendConfigStore: backendStore,
	}
}

// HandlePreview accepts a multipart file upload, parses it using the parser
// selected by the "format" query parameter (openapi, postman, or kong),
// and returns the parsed routes and backends as a preview.
func (h *ImportHandler) HandlePreview(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(maxImportFileBytes); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid multipart form: "+err.Error())
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "file field is required")
		return
	}
	defer file.Close()

	// Write to temp file because the parsers expect a file path.
	tmp, err := os.CreateTemp("", "import-*.yaml")
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to create temp file")
		return
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	if _, err := io.Copy(tmp, io.LimitReader(file, maxImportFileBytes)); err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to write temp file")
		return
	}
	if err := tmp.Close(); err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to close temp file")
		return
	}

	result, parseErr := parseByFormat(tmp.Name(), r.URL.Query().Get("format"))
	if parseErr != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", parseErr.Error())
		return
	}

	// Apply prefix if set.
	prefix := r.URL.Query().Get("prefix")
	if prefix != "" {
		for i := range result.Routes {
			result.Routes[i].Name = prefix + result.Routes[i].Name
		}
	}

	WriteJSON(w, http.StatusOK, result)
}

// HandleApply accepts a JSON body with selected routes and backends and creates
// them via the existing config stores.
func (h *ImportHandler) HandleApply(w http.ResponseWriter, r *http.Request) {
	var req ImportApplyRequest
	if err := decodeBody(r, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid JSON body: "+err.Error())
		return
	}

	if len(req.Routes) == 0 && len(req.Backends) == 0 {
		WriteProblem(w, http.StatusBadRequest, "validation", "at least one route or backend is required")
		return
	}

	var created, skipped int

	// Create backends first (routes may reference them).
	for _, b := range req.Backends {
		name := b.Name
		if req.Prefix != "" {
			name = req.Prefix + name
		}
		bc := &domain.BackendConfig{
			Name:     name,
			Config:   b.Config,
			Metadata: b.Metadata,
		}
		_, err := h.backendConfigStore.SaveBackend(r.Context(), bc)
		if err != nil {
			if errors.Is(err, domain.ErrAlreadyExists) {
				skipped++
				continue
			}
			pe := ProblemFromError(err)
			WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
			return
		}
		created++
	}

	// Create routes.
	for _, rt := range req.Routes {
		name := rt.Name
		if req.Prefix != "" {
			name = req.Prefix + name
		}
		rc := &domain.RouteConfig{
			Name:     name,
			Config:   rt.Config,
			Metadata: rt.Metadata,
		}
		_, err := h.routeConfigStore.SaveRoute(r.Context(), rc)
		if err != nil {
			if errors.Is(err, domain.ErrAlreadyExists) {
				skipped++
				continue
			}
			pe := ProblemFromError(err)
			WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
			return
		}
		created++
	}

	WriteJSON(w, http.StatusOK, ImportApplyResponse{
		Created: created,
		Skipped: skipped,
	})
}

// parseByFormat selects the parser based on the format string.
// Supported formats: "openapi" (default), "postman", "kong".
func parseByFormat(filePath, format string) (*importer.ImportResult, error) {
	if format == "" {
		format = "openapi"
	}

	switch format {
	case "openapi":
		return importer.ParseOpenAPI(filePath)
	case "postman":
		return importer.ParsePostman(filePath)
	case "kong":
		return importer.ParseKong(filePath)
	default:
		return nil, fmt.Errorf("unsupported format: %s; use openapi, postman, or kong", format)
	}
}
