package vault

import (
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/luraproject/lura/v2/proxy"
)

// InjectionType controls how a credential is attached to an upstream request.
type InjectionType string

const (
	// InjectionTypeBearer sets the header to "Bearer {secret}".
	InjectionTypeBearer InjectionType = "bearer"

	// InjectionTypeBasic sets the header to "Basic {base64(secret)}".
	InjectionTypeBasic InjectionType = "basic"

	// InjectionTypeRaw sets the header to the verbatim secret value.
	InjectionTypeRaw InjectionType = "raw"

	// InjectionTypeQuery appends the secret as a URL query parameter.
	// The paramName argument is used as the query key.
	InjectionTypeQuery InjectionType = "query"
)

// CredentialBroker retrieves encrypted secrets from the vault and injects them
// into upstream proxy requests. The decrypted value is zeroed after injection —
// callers and request logs never receive the raw secret.
type CredentialBroker struct {
	store *SecretService
}

// NewCredentialBroker constructs a CredentialBroker backed by the given SecretService.
func NewCredentialBroker(store *SecretService) *CredentialBroker {
	return &CredentialBroker{store: store}
}

// InjectCredentials retrieves the named secret for orgID and injects it into req
// according to injType:
//   - InjectionTypeBearer: req.Headers[headerOrParamName] = "Bearer {secret}"
//   - InjectionTypeBasic:  req.Headers[headerOrParamName] = "Basic {base64(secret)}"
//   - InjectionTypeRaw:    req.Headers[headerOrParamName] = string(secret)
//   - InjectionTypeQuery:  req.URL query param headerOrParamName = string(secret)
//
// The decrypted byte slice is zeroed before InjectCredentials returns.
// Returns domain.ErrNotFound if the secret does not exist.
func (b *CredentialBroker) InjectCredentials(
	ctx context.Context,
	orgID uuid.UUID,
	req *proxy.Request,
	secretName string,
	headerOrParamName string,
	injType InjectionType,
) error {
	plaintext, err := b.store.Get(ctx, orgID, secretName)
	if err != nil {
		// Error wrapping already done by SecretService; propagate as-is so
		// callers can check domain.ErrNotFound with errors.Is.
		return err
	}
	// Zero the plaintext as soon as we have finished building the header value.
	// Best-effort: Go GC may move memory, but this follows standard security practice.
	defer ZeroBytes(plaintext)

	// Log only safe metadata — never the secret value.
	slog.InfoContext(ctx, "vault: credential injected",
		slog.String("secret_name", secretName),
		slog.String("header_or_param", headerOrParamName),
		slog.String("injection_type", string(injType)),
		slog.String("org_id", orgID.String()),
	)

	switch injType {
	case InjectionTypeBearer:
		setHeader(req, headerOrParamName, "Bearer "+string(plaintext))

	case InjectionTypeBasic:
		encoded := base64.StdEncoding.EncodeToString(plaintext)
		setHeader(req, headerOrParamName, "Basic "+encoded)

	case InjectionTypeRaw:
		setHeader(req, headerOrParamName, string(plaintext))

	case InjectionTypeQuery:
		if req.URL == nil {
			return fmt.Errorf("vault: cannot inject query param — request URL is nil")
		}
		q := req.URL.Query()
		q.Set(headerOrParamName, string(plaintext))
		req.URL.RawQuery = q.Encode()

	default:
		return fmt.Errorf("vault: unknown injection type %q", injType)
	}

	return nil
}

// ListSecretNames returns the names of all secrets for the given org. No values are returned.
func (b *CredentialBroker) ListSecretNames(ctx context.Context, orgID uuid.UUID) ([]string, error) {
	return b.store.ListSecretNames(ctx, orgID)
}

// setHeader sets a single-value header on the proxy.Request.
// Overwrites any existing values for the header name.
func setHeader(req *proxy.Request, name, value string) {
	if req.Headers == nil {
		req.Headers = make(map[string][]string)
	}
	req.Headers[name] = []string{value}
}
