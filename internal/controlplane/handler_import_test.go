package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/importer"
)

// --- Mock stores for import handler tests ---

type mockImportRouteConfigStore struct {
	saveRouteFunc func(ctx context.Context, rc *domain.RouteConfig) (*domain.RouteConfig, error)
}

func (m *mockImportRouteConfigStore) SaveRoute(ctx context.Context, rc *domain.RouteConfig) (*domain.RouteConfig, error) {
	if m.saveRouteFunc != nil {
		return m.saveRouteFunc(ctx, rc)
	}
	return nil, fmt.Errorf("not implemented")
}

func (m *mockImportRouteConfigStore) LoadRoute(_ context.Context, _ uuid.UUID) (*domain.RouteConfig, error) {
	return nil, fmt.Errorf("not implemented")
}

func (m *mockImportRouteConfigStore) DeleteRoute(_ context.Context, _ uuid.UUID) error {
	return fmt.Errorf("not implemented")
}

type mockImportBackendConfigStore struct {
	saveBackendFunc func(ctx context.Context, bc *domain.BackendConfig) (*domain.BackendConfig, error)
}

func (m *mockImportBackendConfigStore) SaveBackend(ctx context.Context, bc *domain.BackendConfig) (*domain.BackendConfig, error) {
	if m.saveBackendFunc != nil {
		return m.saveBackendFunc(ctx, bc)
	}
	return nil, fmt.Errorf("not implemented")
}

func (m *mockImportBackendConfigStore) LoadBackend(_ context.Context, _ uuid.UUID) (*domain.BackendConfig, error) {
	return nil, fmt.Errorf("not implemented")
}

func (m *mockImportBackendConfigStore) DeleteBackend(_ context.Context, _ uuid.UUID) error {
	return fmt.Errorf("not implemented")
}

// --- Helper to build multipart request ---

func buildMultipartRequest(t *testing.T, target, fieldName, fileName string, content []byte) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile(fieldName, fileName)
	require.NoError(t, err)
	_, err = part.Write(content)
	require.NoError(t, err)
	require.NoError(t, w.Close())

	req := httptest.NewRequest(http.MethodPost, target, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

// --- Preview endpoint tests ---

func TestImportHandler_Preview(t *testing.T) {
	t.Parallel()

	petstoreSpec, err := os.ReadFile(filepath.Join("..", "..", "testdata", "petstore.yaml"))
	require.NoError(t, err)

	swagger2Spec := []byte(`swagger: "2.0"
info:
  title: Old API
  version: "1.0"
paths:
  /old:
    get:
      responses:
        "200":
          description: ok`)

	invalidSpec := []byte(`not: valid: openapi: spec: [broken`)

	tests := []struct {
		name       string
		fieldName  string
		fileName   string
		content    []byte
		prefix     string
		wantStatus int
		checkBody  func(t *testing.T, body []byte)
	}{
		{
			name:       "valid OpenAPI spec returns preview",
			fieldName:  "file",
			fileName:   "petstore.yaml",
			content:    petstoreSpec,
			wantStatus: http.StatusOK,
			checkBody: func(t *testing.T, body []byte) {
				var result importer.ImportResult
				require.NoError(t, json.Unmarshal(body, &result))
				assert.Equal(t, 3, len(result.Routes), "expected 3 routes from petstore")
				assert.Equal(t, 1, len(result.Backends), "expected 1 backend from petstore")
				// Check that route names are derived from operationId
				names := make(map[string]bool)
				for _, r := range result.Routes {
					names[r.Name] = true
				}
				assert.True(t, names["listPets"], "expected listPets route")
				assert.True(t, names["createPet"], "expected createPet route")
				assert.True(t, names["showPetById"], "expected showPetById route")
			},
		},
		{
			name:       "valid spec with prefix",
			fieldName:  "file",
			fileName:   "petstore.yaml",
			content:    petstoreSpec,
			prefix:     "svc-",
			wantStatus: http.StatusOK,
			checkBody: func(t *testing.T, body []byte) {
				var result importer.ImportResult
				require.NoError(t, json.Unmarshal(body, &result))
				for _, r := range result.Routes {
					assert.Contains(t, r.Name, "svc-", "route name should have prefix")
				}
			},
		},
		{
			name:       "Swagger 2.x returns 400",
			fieldName:  "file",
			fileName:   "swagger.yaml",
			content:    swagger2Spec,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid spec returns 400",
			fieldName:  "file",
			fileName:   "bad.yaml",
			content:    invalidSpec,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing file field returns 400",
			fieldName:  "wrong_field",
			fileName:   "petstore.yaml",
			content:    petstoreSpec,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := NewImportHandler(nil, nil)
			r := chi.NewRouter()
			r.Post("/preview", h.HandlePreview)

			target := "/preview"
			if tt.prefix != "" {
				target += "?prefix=" + tt.prefix
			}
			req := buildMultipartRequest(t, target, tt.fieldName, tt.fileName, tt.content)
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			if tt.checkBody != nil {
				tt.checkBody(t, w.Body.Bytes())
			}
		})
	}
}

// --- Apply endpoint tests ---

func TestImportHandler_Apply(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC().Truncate(time.Millisecond)

	tests := []struct {
		name         string
		body         ImportApplyRequest
		routeStore   *mockImportRouteConfigStore
		backendStore *mockImportBackendConfigStore
		wantStatus   int
		checkBody    func(t *testing.T, body []byte)
	}{
		{
			name: "creates routes and backends successfully",
			body: ImportApplyRequest{
				Routes: []importer.RouteSpec{
					{Name: "list-pets", Config: json.RawMessage(`{"endpoint":"/pets","method":"GET"}`)},
					{Name: "create-pet", Config: json.RawMessage(`{"endpoint":"/pets","method":"POST"}`)},
				},
				Backends: []importer.BackendSpec{
					{Name: "petstore-api", Config: json.RawMessage(`{"url":"http://petstore.example.com"}`)},
				},
			},
			routeStore: &mockImportRouteConfigStore{
				saveRouteFunc: func(_ context.Context, rc *domain.RouteConfig) (*domain.RouteConfig, error) {
					return &domain.RouteConfig{
						ID: uuid.New(), Name: rc.Name, Version: 1,
						Config: rc.Config, IsActive: true,
						CreatedAt: now, UpdatedAt: now,
					}, nil
				},
			},
			backendStore: &mockImportBackendConfigStore{
				saveBackendFunc: func(_ context.Context, bc *domain.BackendConfig) (*domain.BackendConfig, error) {
					return &domain.BackendConfig{
						ID: uuid.New(), Name: bc.Name,
						Config: bc.Config,
						CreatedAt: now, UpdatedAt: now,
					}, nil
				},
			},
			wantStatus: http.StatusOK,
			checkBody: func(t *testing.T, body []byte) {
				var resp ImportApplyResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				assert.Equal(t, 3, resp.Created, "expected 3 created (2 routes + 1 backend)")
				assert.Equal(t, 0, resp.Skipped, "expected 0 skipped")
			},
		},
		{
			name: "409 conflicts counted as skipped",
			body: ImportApplyRequest{
				Routes: []importer.RouteSpec{
					{Name: "existing-route", Config: json.RawMessage(`{"endpoint":"/api","method":"GET"}`)},
				},
				Backends: []importer.BackendSpec{},
			},
			routeStore: &mockImportRouteConfigStore{
				saveRouteFunc: func(_ context.Context, _ *domain.RouteConfig) (*domain.RouteConfig, error) {
					return nil, fmt.Errorf("route already exists: %w", domain.ErrAlreadyExists)
				},
			},
			backendStore: &mockImportBackendConfigStore{},
			wantStatus:   http.StatusOK,
			checkBody: func(t *testing.T, body []byte) {
				var resp ImportApplyResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				assert.Equal(t, 0, resp.Created)
				assert.Equal(t, 1, resp.Skipped)
			},
		},
		{
			name: "apply with prefix prepends to names",
			body: ImportApplyRequest{
				Routes: []importer.RouteSpec{
					{Name: "list-pets", Config: json.RawMessage(`{"endpoint":"/pets","method":"GET"}`)},
				},
				Backends: []importer.BackendSpec{},
				Prefix:   "svc-",
			},
			routeStore: &mockImportRouteConfigStore{
				saveRouteFunc: func(_ context.Context, rc *domain.RouteConfig) (*domain.RouteConfig, error) {
					// Verify prefix is applied
					if rc.Name != "svc-list-pets" {
						return nil, fmt.Errorf("expected name svc-list-pets, got %s", rc.Name)
					}
					return &domain.RouteConfig{
						ID: uuid.New(), Name: rc.Name, Version: 1,
						Config: rc.Config, IsActive: true,
						CreatedAt: now, UpdatedAt: now,
					}, nil
				},
			},
			backendStore: &mockImportBackendConfigStore{},
			wantStatus:   http.StatusOK,
			checkBody: func(t *testing.T, body []byte) {
				var resp ImportApplyResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				assert.Equal(t, 1, resp.Created)
			},
		},
		{
			name:         "empty body returns 400",
			body:         ImportApplyRequest{},
			routeStore:   &mockImportRouteConfigStore{},
			backendStore: &mockImportBackendConfigStore{},
			wantStatus:   http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := NewImportHandler(tt.routeStore, tt.backendStore)
			r := chi.NewRouter()
			r.Post("/apply", h.HandleApply)

			bodyBytes, err := json.Marshal(tt.body)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/apply", bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			if tt.checkBody != nil {
				tt.checkBody(t, w.Body.Bytes())
			}
		})
	}
}
