package identity

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"encoding/xml"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testSAMLMetadataServer creates a fake IdP metadata server.
func testSAMLMetadataServer(t *testing.T, cert *x509.Certificate) *httptest.Server {
	t.Helper()

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})
	certB64 := base64.StdEncoding.EncodeToString(cert.Raw)

	_ = certPEM // we use certB64 in the XML

	metadata := `<?xml version="1.0"?>
<EntityDescriptor xmlns="urn:oasis:names:tc:SAML:2.0:metadata"
    entityID="https://idp.example.com">
  <IDPSSODescriptor protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol">
    <KeyDescriptor use="signing">
      <KeyInfo xmlns="http://www.w3.org/2000/09/xmldsig#">
        <X509Data>
          <X509Certificate>` + certB64 + `</X509Certificate>
        </X509Data>
      </KeyInfo>
    </KeyDescriptor>
    <SingleSignOnService
        Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect"
        Location="https://idp.example.com/sso"/>
  </IDPSSODescriptor>
</EntityDescriptor>`

	mux := http.NewServeMux()
	mux.HandleFunc("/metadata", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.Write([]byte(metadata))
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// testSAMLCert generates a self-signed cert for SAML testing.
func testSAMLCert(t *testing.T) (*rsa.PrivateKey, *x509.Certificate) {
	t.Helper()

	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test-idp"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}

	certBytes, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &privKey.PublicKey, privKey)
	require.NoError(t, err)

	cert, err := x509.ParseCertificate(certBytes)
	require.NoError(t, err)

	return privKey, cert
}

func TestNewSAMLProvider(t *testing.T) {
	_, cert := testSAMLCert(t)
	srv := testSAMLMetadataServer(t, cert)

	tests := []struct {
		name    string
		cfg     SAMLConfig
		wantErr bool
	}{
		{
			name: "valid config fetches metadata",
			cfg: SAMLConfig{
				IDPMetadataURL: srv.URL + "/metadata",
				SPEntityID:     "https://sp.example.com",
				ACSURL:         "https://sp.example.com/acs",
			},
			wantErr: false,
		},
		{
			name: "invalid metadata URL fails",
			cfg: SAMLConfig{
				IDPMetadataURL: "http://127.0.0.1:1/metadata",
				SPEntityID:     "https://sp.example.com",
				ACSURL:         "https://sp.example.com/acs",
			},
			wantErr: true,
		},
		{
			name: "empty metadata URL fails",
			cfg: SAMLConfig{
				IDPMetadataURL: "",
				SPEntityID:     "https://sp.example.com",
				ACSURL:         "https://sp.example.com/acs",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewSAMLProvider(tt.cfg)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, provider)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, provider)
			}
		})
	}
}

func TestSAMLProvider_AuthnRequestURL(t *testing.T) {
	_, cert := testSAMLCert(t)
	srv := testSAMLMetadataServer(t, cert)

	provider, err := NewSAMLProvider(SAMLConfig{
		IDPMetadataURL: srv.URL + "/metadata",
		SPEntityID:     "https://sp.example.com",
		ACSURL:         "https://sp.example.com/acs",
	})
	require.NoError(t, err)

	authnURL, err := provider.AuthnRequestURL("relay-state-123")
	require.NoError(t, err)
	assert.Contains(t, authnURL, "https://idp.example.com/sso")
	assert.Contains(t, authnURL, "SAMLRequest=")
	assert.Contains(t, authnURL, "RelayState=relay-state-123")
}

func TestSAMLProvider_ValidateResponse(t *testing.T) {
	_, cert := testSAMLCert(t)
	srv := testSAMLMetadataServer(t, cert)

	provider, err := NewSAMLProvider(SAMLConfig{
		IDPMetadataURL: srv.URL + "/metadata",
		SPEntityID:     "https://sp.example.com",
		ACSURL:         "https://sp.example.com/acs",
	})
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("rejects malformed XML", func(t *testing.T) {
		encoded := base64.StdEncoding.EncodeToString([]byte("not-xml"))
		_, err := provider.ValidateResponse(ctx, encoded)
		assert.Error(t, err)
	})

	t.Run("rejects expired assertion", func(t *testing.T) {
		resp := buildTestSAMLResponse(t, "https://idp.example.com", "https://sp.example.com",
			time.Now().Add(-2*time.Hour), time.Now().Add(-1*time.Hour),
			"user-456", "user@example.com", "Test User")
		encoded := base64.StdEncoding.EncodeToString(resp)

		_, err := provider.ValidateResponse(ctx, encoded)
		assert.Error(t, err)
	})

	t.Run("rejects wrong audience", func(t *testing.T) {
		resp := buildTestSAMLResponse(t, "https://idp.example.com", "https://wrong-sp.example.com",
			time.Now().Add(-time.Minute), time.Now().Add(time.Hour),
			"user-456", "user@example.com", "Test User")
		encoded := base64.StdEncoding.EncodeToString(resp)

		_, err := provider.ValidateResponse(ctx, encoded)
		assert.Error(t, err)
	})

	t.Run("accepts valid unsigned assertion for conditions check", func(t *testing.T) {
		resp := buildTestSAMLResponse(t, "https://idp.example.com", "https://sp.example.com",
			time.Now().Add(-time.Minute), time.Now().Add(time.Hour),
			"user-456", "user@example.com", "Test User")
		encoded := base64.StdEncoding.EncodeToString(resp)

		info, err := provider.ValidateResponse(ctx, encoded)
		require.NoError(t, err)
		assert.Equal(t, "user-456", info.Subject)
		assert.Equal(t, "user@example.com", info.Email)
		assert.Equal(t, "Test User", info.Name)
	})
}

// buildTestSAMLResponse creates a minimal SAML Response XML for testing.
func buildTestSAMLResponse(t *testing.T, issuer, audience string, notBefore, notAfter time.Time,
	subject, email, name string) []byte {
	t.Helper()

	type Attribute struct {
		XMLName xml.Name `xml:"urn:oasis:names:tc:SAML:2.0:assertion Attribute"`
		Name    string   `xml:"Name,attr"`
		Values  []string `xml:"AttributeValue"`
	}

	type Conditions struct {
		XMLName            xml.Name `xml:"urn:oasis:names:tc:SAML:2.0:assertion Conditions"`
		NotBefore          string   `xml:"NotBefore,attr"`
		NotOnOrAfter       string   `xml:"NotOnOrAfter,attr"`
		AudienceRestriction struct {
			Audience string `xml:"urn:oasis:names:tc:SAML:2.0:assertion Audience"`
		} `xml:"urn:oasis:names:tc:SAML:2.0:assertion AudienceRestriction"`
	}

	type NameID struct {
		XMLName xml.Name `xml:"urn:oasis:names:tc:SAML:2.0:assertion NameID"`
		Value   string   `xml:",chardata"`
	}

	type SubjectElem struct {
		XMLName xml.Name `xml:"urn:oasis:names:tc:SAML:2.0:assertion Subject"`
		NameID  NameID
	}

	type Assertion struct {
		XMLName    xml.Name    `xml:"urn:oasis:names:tc:SAML:2.0:assertion Assertion"`
		Issuer     string      `xml:"urn:oasis:names:tc:SAML:2.0:assertion Issuer"`
		Subject    SubjectElem
		Conditions Conditions
		Attributes []Attribute `xml:"urn:oasis:names:tc:SAML:2.0:assertion AttributeStatement>Attribute"`
	}

	type Response struct {
		XMLName   xml.Name  `xml:"urn:oasis:names:tc:SAML:2.0:protocol Response"`
		Assertion Assertion
	}

	resp := Response{
		Assertion: Assertion{
			Issuer: issuer,
			Subject: SubjectElem{
				NameID: NameID{Value: subject},
			},
			Conditions: Conditions{
				NotBefore:    notBefore.UTC().Format(time.RFC3339),
				NotOnOrAfter: notAfter.UTC().Format(time.RFC3339),
			},
			Attributes: []Attribute{
				{Name: "email", Values: []string{email}},
				{Name: "name", Values: []string{name}},
			},
		},
	}
	resp.Assertion.Conditions.AudienceRestriction.Audience = audience

	data, err := xml.Marshal(resp)
	require.NoError(t, err)
	return data
}
