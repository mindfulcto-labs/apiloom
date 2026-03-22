package identity

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// timeNowUTC is a package-level function variable for testing time control.
var timeNowUTC = func() time.Time { return time.Now().UTC() }

// ProviderType identifies the SSO provider protocol.
type ProviderType string

const (
	ProviderOIDC ProviderType = "oidc"
	ProviderSAML ProviderType = "saml"
)

// UserInfo contains unified user identity from either OIDC or SAML.
type UserInfo struct {
	Subject string    `json:"sub"`
	Email   string    `json:"email"`
	Name    string    `json:"name"`
	Groups  []string  `json:"groups"`
	OrgID   uuid.UUID `json:"org_id"`
}

// SSOConfig holds per-org SSO configuration.
type SSOConfig struct {
	Provider   ProviderType `json:"provider"`
	OIDCConfig *OIDCConfig  `json:"oidc_config,omitempty"`
	SAMLConfig *SAMLConfig  `json:"saml_config,omitempty"`
}

// orgProvider holds initialized provider clients for an org.
type orgProvider struct {
	providerType ProviderType
	oidcClient   *OIDCClient
	samlProvider *SAMLProvider
}

// SSOManager orchestrates SSO authentication across multiple orgs.
type SSOManager struct {
	providers map[uuid.UUID]*orgProvider
}

// NewSSOManager creates an SSOManager with pre-initialized providers per org.
func NewSSOManager(configs map[uuid.UUID]SSOConfig) (*SSOManager, error) {
	mgr := &SSOManager{
		providers: make(map[uuid.UUID]*orgProvider, len(configs)),
	}

	for orgID, cfg := range configs {
		op := &orgProvider{providerType: cfg.Provider}

		switch cfg.Provider {
		case ProviderOIDC:
			if cfg.OIDCConfig == nil {
				return nil, fmt.Errorf("org %s: OIDC provider requires oidc_config", orgID)
			}
			client, err := NewOIDCClient(*cfg.OIDCConfig)
			if err != nil {
				return nil, fmt.Errorf("org %s: initializing OIDC client: %w", orgID, err)
			}
			op.oidcClient = client

		case ProviderSAML:
			if cfg.SAMLConfig == nil {
				return nil, fmt.Errorf("org %s: SAML provider requires saml_config", orgID)
			}
			provider, err := NewSAMLProvider(*cfg.SAMLConfig)
			if err != nil {
				return nil, fmt.Errorf("org %s: initializing SAML provider: %w", orgID, err)
			}
			op.samlProvider = provider

		default:
			return nil, fmt.Errorf("org %s: unsupported provider type %q", orgID, cfg.Provider)
		}

		mgr.providers[orgID] = op
	}

	return mgr, nil
}

// Authenticate returns the IdP redirect URL for the given org.
// For OIDC, state and nonce are used. For SAML, state is used as RelayState.
func (m *SSOManager) Authenticate(_ context.Context, orgID uuid.UUID, state, nonce string) (string, error) {
	op, ok := m.providers[orgID]
	if !ok {
		return "", fmt.Errorf("no SSO configuration for org %s", orgID)
	}

	switch op.providerType {
	case ProviderOIDC:
		return op.oidcClient.AuthURL(state, nonce), nil

	case ProviderSAML:
		return op.samlProvider.AuthnRequestURL(state)

	default:
		return "", fmt.Errorf("unsupported provider type %q", op.providerType)
	}
}

// HandleCallback processes the IdP callback and returns user info.
// params must contain "id_token" and "nonce" for OIDC, or "SAMLResponse" for SAML.
func (m *SSOManager) HandleCallback(ctx context.Context, orgID uuid.UUID, params map[string]string) (*UserInfo, error) {
	op, ok := m.providers[orgID]
	if !ok {
		return nil, fmt.Errorf("no SSO configuration for org %s", orgID)
	}

	var info *UserInfo
	var err error

	switch op.providerType {
	case ProviderOIDC:
		idToken := params["id_token"]
		nonce := params["nonce"]
		if idToken == "" {
			return nil, fmt.Errorf("OIDC callback missing id_token parameter")
		}
		info, err = op.oidcClient.ValidateIDToken(ctx, idToken, nonce)

	case ProviderSAML:
		samlResp := params["SAMLResponse"]
		if samlResp == "" {
			return nil, fmt.Errorf("SAML callback missing SAMLResponse parameter")
		}
		info, err = op.samlProvider.ValidateResponse(ctx, samlResp)

	default:
		return nil, fmt.Errorf("unsupported provider type %q", op.providerType)
	}

	if err != nil {
		return nil, fmt.Errorf("handling callback: %w", err)
	}

	info.OrgID = orgID
	return info, nil
}
