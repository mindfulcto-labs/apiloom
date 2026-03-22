// Package identity provides SSO authentication via OIDC and SAML providers.
package identity

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

// OIDCConfig holds configuration for an OIDC relying party.
type OIDCConfig struct {
	IssuerURL    string `json:"issuer_url"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	RedirectURL  string `json:"redirect_url"`
}

// oidcEndpoints holds discovered OIDC provider endpoints.
type oidcEndpoints struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	JWKSURI               string `json:"jwks_uri"`
}

// OIDCClient is an OIDC relying party that validates ID tokens.
type OIDCClient struct {
	cfg        OIDCConfig
	endpoints  oidcEndpoints
	jwksCache  jwk.Cache
	httpClient *http.Client
}

const (
	maxDiscoveryBody = 256 * 1024
	discoveryTimeout = 10 * time.Second
)

// NewOIDCClient creates an OIDCClient by performing OIDC discovery.
func NewOIDCClient(cfg OIDCConfig) (*OIDCClient, error) {
	if cfg.IssuerURL == "" {
		return nil, fmt.Errorf("creating OIDC client: issuer URL is required")
	}

	httpClient := &http.Client{Timeout: discoveryTimeout}

	wellKnown := strings.TrimRight(cfg.IssuerURL, "/") + "/.well-known/openid-configuration"

	ctx, cancel := context.WithTimeout(context.Background(), discoveryTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, wellKnown, nil)
	if err != nil {
		return nil, fmt.Errorf("creating discovery request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching OIDC discovery: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OIDC discovery returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxDiscoveryBody))
	if err != nil {
		return nil, fmt.Errorf("reading OIDC discovery: %w", err)
	}

	var endpoints oidcEndpoints
	if err := json.Unmarshal(body, &endpoints); err != nil {
		return nil, fmt.Errorf("parsing OIDC discovery: %w", err)
	}

	// Set up JWKS cache with auto-refresh.
	cache := jwk.NewCache(context.Background())
	if err := cache.Register(endpoints.JWKSURI, jwk.WithMinRefreshInterval(5*time.Minute)); err != nil {
		return nil, fmt.Errorf("registering JWKS cache: %w", err)
	}

	// Prime the cache.
	if _, err := cache.Refresh(ctx, endpoints.JWKSURI); err != nil {
		return nil, fmt.Errorf("priming JWKS cache: %w", err)
	}

	return &OIDCClient{
		cfg:        cfg,
		endpoints:  endpoints,
		jwksCache:  *cache,
		httpClient: httpClient,
	}, nil
}

// AuthURL generates the OIDC authorization redirect URL.
func (c *OIDCClient) AuthURL(state, nonce string) string {
	params := url.Values{
		"client_id":     {c.cfg.ClientID},
		"redirect_uri":  {c.cfg.RedirectURL},
		"response_type": {"code"},
		"scope":         {"openid email profile groups"},
		"state":         {state},
		"nonce":         {nonce},
	}
	return c.endpoints.AuthorizationEndpoint + "?" + params.Encode()
}

// TokenSet holds the tokens returned from a code exchange.
type TokenSet struct {
	AccessToken  string `json:"access_token"`
	IDToken      string `json:"id_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// Exchange trades an authorization code for tokens.
func (c *OIDCClient) Exchange(ctx context.Context, code string) (*TokenSet, error) {
	data := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {c.cfg.RedirectURL},
		"client_id":     {c.cfg.ClientID},
		"client_secret": {c.cfg.ClientSecret},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoints.TokenEndpoint,
		strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("creating token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("exchanging code: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token endpoint returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxDiscoveryBody))
	if err != nil {
		return nil, fmt.Errorf("reading token response: %w", err)
	}

	var ts TokenSet
	if err := json.Unmarshal(body, &ts); err != nil {
		return nil, fmt.Errorf("parsing token response: %w", err)
	}
	return &ts, nil
}

// ValidateIDToken validates a raw ID token string and extracts user info.
// It checks signature (via JWKS), issuer, audience, expiration, and nonce.
func (c *OIDCClient) ValidateIDToken(ctx context.Context, rawToken, nonce string) (*UserInfo, error) {
	keySet, err := c.jwksCache.Get(ctx, c.endpoints.JWKSURI)
	if err != nil {
		return nil, fmt.Errorf("fetching JWKS: %w", err)
	}

	token, err := jwt.Parse([]byte(rawToken),
		jwt.WithKeySet(keySet),
		jwt.WithValidate(true),
		jwt.WithIssuer(c.endpoints.Issuer),
		jwt.WithAudience(c.cfg.ClientID),
	)
	if err != nil {
		return nil, fmt.Errorf("validating ID token: %w", err)
	}

	// Validate nonce.
	nonceClaim, ok := token.Get("nonce")
	if !ok || nonceClaim != nonce {
		return nil, fmt.Errorf("validating ID token: nonce mismatch")
	}

	info := &UserInfo{
		Subject: token.Subject(),
	}

	if email, ok := token.Get("email"); ok {
		info.Email, _ = email.(string)
	}
	if name, ok := token.Get("name"); ok {
		info.Name, _ = name.(string)
	}
	if groups, ok := token.Get("groups"); ok {
		if gs, ok := groups.([]interface{}); ok {
			for _, g := range gs {
				if s, ok := g.(string); ok {
					info.Groups = append(info.Groups, s)
				}
			}
		}
	}

	return info, nil
}
