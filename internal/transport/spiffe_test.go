package transport_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/transport"
)

// generateSPIFFECert creates a self-signed x509.Certificate with the given SPIFFE URI SAN.
func generateSPIFFECert(t *testing.T, spiffeURIs ...string) *x509.Certificate {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	var uris []*url.URL
	for _, u := range spiffeURIs {
		parsed, err := url.Parse(u)
		require.NoError(t, err)
		uris = append(uris, parsed)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(200),
		Subject:      pkix.Name{CommonName: "SPIFFE Test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		URIs:         uris,
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	require.NoError(t, err)

	cert, err := x509.ParseCertificate(der)
	require.NoError(t, err)
	return cert
}

func TestSPIFFEParseSPIFFEID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		uri         string
		wantID      transport.SPIFFEIdentity
		wantErr     error
	}{
		{
			name: "valid SPIFFE URI",
			uri:  "spiffe://trust-domain.example/path/component",
			wantID: transport.SPIFFEIdentity{
				TrustDomain: "trust-domain.example",
				Path:        "/path/component",
			},
		},
		{
			name: "valid SPIFFE URI with nested path",
			uri:  "spiffe://example.com/ns/default/sa/gateway",
			wantID: transport.SPIFFEIdentity{
				TrustDomain: "example.com",
				Path:        "/ns/default/sa/gateway",
			},
		},
		{
			name:    "non-spiffe scheme returns ErrNotSPIFFE",
			uri:     "https://example.com/path",
			wantErr: transport.ErrNotSPIFFE,
		},
		{
			name:    "http scheme returns ErrNotSPIFFE",
			uri:     "http://example.com/path",
			wantErr: transport.ErrNotSPIFFE,
		},
		{
			name:    "empty trust domain returns ErrInvalidSPIFFEID",
			uri:     "spiffe:///path/component",
			wantErr: transport.ErrInvalidSPIFFEID,
		},
		{
			name:    "empty path returns ErrInvalidSPIFFEID",
			uri:     "spiffe://trust-domain.example",
			wantErr: transport.ErrInvalidSPIFFEID,
		},
		{
			name:    "empty path with trailing slash returns ErrInvalidSPIFFEID",
			uri:     "spiffe://trust-domain.example/",
			wantErr: transport.ErrInvalidSPIFFEID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			id, err := transport.ParseSPIFFEID(tt.uri)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantID.TrustDomain, id.TrustDomain)
			assert.Equal(t, tt.wantID.Path, id.Path)
		})
	}
}

func TestSPIFFEIdentityString(t *testing.T) {
	t.Parallel()

	id := transport.SPIFFEIdentity{
		TrustDomain: "example.com",
		Path:        "/ns/default/sa/gateway",
	}
	assert.Equal(t, "spiffe://example.com/ns/default/sa/gateway", id.String())
}

func TestSPIFFEValidateSPIFFEIdentity(t *testing.T) {
	t.Parallel()

	t.Run("cert with no URI SAN returns ErrNoSPIFFEIdentity", func(t *testing.T) {
		t.Parallel()
		cert := generateSPIFFECert(t) // no URIs
		_, err := transport.ValidateSPIFFEIdentity(cert, "example.com")
		require.ErrorIs(t, err, transport.ErrNoSPIFFEIdentity)
	})

	t.Run("cert with wrong trust domain returns ErrSPIFFETrustDomainMismatch", func(t *testing.T) {
		t.Parallel()
		cert := generateSPIFFECert(t, "spiffe://other-domain.example/path/svc")
		_, err := transport.ValidateSPIFFEIdentity(cert, "example.com")
		require.ErrorIs(t, err, transport.ErrSPIFFETrustDomainMismatch)
	})

	t.Run("cert with correct trust domain returns identity", func(t *testing.T) {
		t.Parallel()
		cert := generateSPIFFECert(t, "spiffe://example.com/ns/default/sa/gateway")
		id, err := transport.ValidateSPIFFEIdentity(cert, "example.com")
		require.NoError(t, err)
		assert.Equal(t, "example.com", id.TrustDomain)
		assert.Equal(t, "/ns/default/sa/gateway", id.Path)
	})

	t.Run("cert with multiple URI SANs uses first SPIFFE one", func(t *testing.T) {
		t.Parallel()
		cert := generateSPIFFECert(t,
			"https://other.example.com/not-spiffe",
			"spiffe://example.com/ns/default/sa/first",
			"spiffe://example.com/ns/default/sa/second",
		)
		id, err := transport.ValidateSPIFFEIdentity(cert, "example.com")
		require.NoError(t, err)
		assert.Equal(t, "/ns/default/sa/first", id.Path)
	})

	t.Run("cert with non-spiffe URI SANs only returns ErrNoSPIFFEIdentity", func(t *testing.T) {
		t.Parallel()
		cert := generateSPIFFECert(t, "https://example.com/not-spiffe")
		_, err := transport.ValidateSPIFFEIdentity(cert, "example.com")
		require.ErrorIs(t, err, transport.ErrNoSPIFFEIdentity)
	})
}
