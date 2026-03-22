package transport

import (
	"crypto/x509"
	"errors"
	"fmt"
	"net/url"
)

// Sentinel errors for SPIFFE ID validation.
var (
	// ErrNotSPIFFE is returned when a URI's scheme is not "spiffe".
	ErrNotSPIFFE = errors.New("URI SAN is not a SPIFFE ID")

	// ErrInvalidSPIFFEID is returned when a SPIFFE URI is missing trust domain or path.
	ErrInvalidSPIFFEID = errors.New("invalid SPIFFE ID format")

	// ErrNoSPIFFEIdentity is returned when a certificate has no SPIFFE URI SAN.
	ErrNoSPIFFEIdentity = errors.New("certificate has no SPIFFE URI SAN")

	// ErrSPIFFETrustDomainMismatch is returned when the SPIFFE trust domain does not match.
	ErrSPIFFETrustDomainMismatch = errors.New("SPIFFE trust domain mismatch")
)

// SPIFFEIdentity represents a parsed SPIFFE ID (spiffe://<trust-domain>/<path>).
type SPIFFEIdentity struct {
	TrustDomain string
	Path        string
}

// String returns the canonical SPIFFE URI.
func (id SPIFFEIdentity) String() string {
	return "spiffe://" + id.TrustDomain + id.Path
}

// ParseSPIFFEID parses a SPIFFE URI string into a SPIFFEIdentity.
// Returns ErrNotSPIFFE if the scheme is not "spiffe" (case-sensitive per SPIFFE spec).
// Returns ErrInvalidSPIFFEID if trust domain or path is empty.
func ParseSPIFFEID(uri string) (SPIFFEIdentity, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return SPIFFEIdentity{}, fmt.Errorf("parsing SPIFFE URI: %w", ErrInvalidSPIFFEID)
	}

	// Scheme must be exactly "spiffe" (case-sensitive per SPIFFE spec section 2).
	if u.Scheme != "spiffe" {
		return SPIFFEIdentity{}, fmt.Errorf("URI scheme %q is not spiffe: %w", u.Scheme, ErrNotSPIFFE)
	}

	trustDomain := u.Host
	if trustDomain == "" {
		return SPIFFEIdentity{}, fmt.Errorf("SPIFFE URI has empty trust domain: %w", ErrInvalidSPIFFEID)
	}

	path := u.Path
	if path == "" || path == "/" {
		return SPIFFEIdentity{}, fmt.Errorf("SPIFFE URI has empty path: %w", ErrInvalidSPIFFEID)
	}

	return SPIFFEIdentity{
		TrustDomain: trustDomain,
		Path:        path,
	}, nil
}

// ValidateSPIFFEIdentity checks that the peer certificate carries a SPIFFE URI SAN
// whose trust domain matches expectedTrustDomain.
// It iterates cert.URIs and uses the first "spiffe://" URI found.
// Returns ErrNoSPIFFEIdentity if no SPIFFE URI SAN is present.
// Returns ErrSPIFFETrustDomainMismatch if the trust domain does not match.
func ValidateSPIFFEIdentity(cert *x509.Certificate, expectedTrustDomain string) (SPIFFEIdentity, error) {
	for _, u := range cert.URIs {
		id, err := ParseSPIFFEID(u.String())
		if errors.Is(err, ErrNotSPIFFE) {
			// Not a SPIFFE URI — skip and try next.
			continue
		}
		if err != nil {
			// Malformed SPIFFE URI — skip.
			continue
		}

		// Found first valid SPIFFE URI SAN.
		if id.TrustDomain != expectedTrustDomain {
			return SPIFFEIdentity{}, fmt.Errorf(
				"cert SPIFFE trust domain %q does not match expected %q: %w",
				id.TrustDomain, expectedTrustDomain, ErrSPIFFETrustDomainMismatch,
			)
		}
		return id, nil
	}

	return SPIFFEIdentity{}, fmt.Errorf(
		"certificate has no SPIFFE URI SAN: %w", ErrNoSPIFFEIdentity,
	)
}
