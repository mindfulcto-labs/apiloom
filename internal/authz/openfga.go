package authz

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// ErrInvalidOpenFGAConfig indicates that an OpenFGAConfig is missing required fields.
var ErrInvalidOpenFGAConfig = errors.New("invalid OpenFGA config")

// OpenFGAConfig holds connection parameters for the OpenFGA authorization service.
type OpenFGAConfig struct {
	APIURL  string // e.g., "https://openfga.example.com"
	StoreID string // OpenFGA store ID
	APIKey  string // bearer token for OpenFGA API auth
	ModelID string // optional: authorization model ID
}

// OpenFGAAuthorizer calls the OpenFGA Check API for per-request authorization.
// Fail-closed: any HTTP non-200 or network error returns error (never fail-open).
type OpenFGAAuthorizer struct {
	cfg    OpenFGAConfig
	client *http.Client
}

// NewOpenFGAAuthorizer validates the config and creates an OpenFGAAuthorizer.
// Returns ErrInvalidOpenFGAConfig if APIURL, StoreID, or APIKey are empty.
func NewOpenFGAAuthorizer(cfg OpenFGAConfig) (*OpenFGAAuthorizer, error) {
	if cfg.APIURL == "" || cfg.StoreID == "" || cfg.APIKey == "" {
		return nil, fmt.Errorf("creating OpenFGA authorizer: %w", ErrInvalidOpenFGAConfig)
	}
	return &OpenFGAAuthorizer{
		cfg: cfg,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}, nil
}

// checkRequestBody is the OpenFGA Check API request payload.
type checkRequestBody struct {
	TupleKey struct {
		User     string `json:"user"`
		Relation string `json:"relation"`
		Object   string `json:"object"`
	} `json:"tuple_key"`
	AuthorizationModelID string `json:"authorization_model_id,omitempty"`
}

// checkResponseBody is the OpenFGA Check API response.
type checkResponseBody struct {
	Allowed bool `json:"allowed"`
}

// Check calls POST {APIURL}/stores/{StoreID}/check with a 10s context timeout.
// Returns AuthzResult{Allowed: true/false} based on the OpenFGA response.
// Returns error (fail-closed) on any non-200 response or network failure.
func (a *OpenFGAAuthorizer) Check(ctx context.Context, req AuthzRequest) (AuthzResult, error) {
	// Per concurrency.md: every external call MUST have a context timeout.
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	body := checkRequestBody{}
	body.TupleKey.User = "user:" + req.UserID
	body.TupleKey.Relation = "writer"
	body.TupleKey.Object = "org:" + req.OrgID.String()
	if a.cfg.ModelID != "" {
		body.AuthorizationModelID = a.cfg.ModelID
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return AuthzResult{}, fmt.Errorf("marshaling OpenFGA check request: %w", err)
	}

	url := fmt.Sprintf("%s/stores/%s/check", a.cfg.APIURL, a.cfg.StoreID)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return AuthzResult{}, fmt.Errorf("creating OpenFGA check request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+a.cfg.APIKey)

	resp, err := a.client.Do(httpReq)
	if err != nil {
		return AuthzResult{}, fmt.Errorf("calling OpenFGA check: %w", err)
	}
	defer resp.Body.Close()
	// Drain body for connection reuse (per concurrency.md).
	defer io.Copy(io.Discard, resp.Body) //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		return AuthzResult{}, fmt.Errorf("OpenFGA check returned non-200 status %d", resp.StatusCode)
	}

	var result checkResponseBody
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return AuthzResult{}, fmt.Errorf("decoding OpenFGA check response: %w", err)
	}

	if result.Allowed {
		return AuthzResult{Allowed: true, Relation: "writer", Reason: "OpenFGA: allowed"}, nil
	}
	return AuthzResult{Allowed: false, Reason: "OpenFGA: denied"}, nil
}

// Ensure OpenFGAAuthorizer implements Authorizer.
var _ Authorizer = (*OpenFGAAuthorizer)(nil)

// Ensure StubAuthorizer implements Authorizer.
var _ Authorizer = (*StubAuthorizer)(nil)

// orgIDContextKey is unused here but placed for future context key type reference.
// The real OrgFromContext is in internal/config.
type orgIDContextKey = uuid.UUID
