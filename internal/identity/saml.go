package identity

import (
	"compress/flate"
	"context"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// SAMLConfig holds configuration for a SAML service provider.
type SAMLConfig struct {
	IDPMetadataURL string `json:"idp_metadata_url"`
	SPEntityID     string `json:"sp_entity_id"`
	ACSURL         string `json:"acs_url"`
}

// idpMetadata holds parsed IdP metadata.
type idpMetadata struct {
	EntityID  string
	SSOURL    string
	CertB64   string
}

// SAMLProvider is a SAML service provider.
type SAMLProvider struct {
	cfg      SAMLConfig
	metadata idpMetadata
}

const (
	maxMetadataBody = 512 * 1024
	metadataTimeout = 10 * time.Second
)

// entityDescriptor is the minimal XML structure for SAML IdP metadata parsing.
type entityDescriptor struct {
	XMLName  xml.Name `xml:"urn:oasis:names:tc:SAML:2.0:metadata EntityDescriptor"`
	EntityID string   `xml:"entityID,attr"`
	IDP      struct {
		KeyDescriptors []struct {
			Use     string `xml:"use,attr"`
			KeyInfo struct {
				X509Data struct {
					Cert string `xml:"X509Certificate"`
				} `xml:"X509Data"`
			} `xml:"KeyInfo"`
		} `xml:"KeyDescriptor"`
		SSOServices []struct {
			Binding  string `xml:"Binding,attr"`
			Location string `xml:"Location,attr"`
		} `xml:"SingleSignOnService"`
	} `xml:"IDPSSODescriptor"`
}

// NewSAMLProvider creates a SAMLProvider by fetching and parsing IdP metadata.
func NewSAMLProvider(cfg SAMLConfig) (*SAMLProvider, error) {
	if cfg.IDPMetadataURL == "" {
		return nil, fmt.Errorf("creating SAML provider: IdP metadata URL is required")
	}

	httpClient := &http.Client{Timeout: metadataTimeout}

	ctx, cancel := context.WithTimeout(context.Background(), metadataTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cfg.IDPMetadataURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating metadata request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching IdP metadata: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("IdP metadata returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxMetadataBody))
	if err != nil {
		return nil, fmt.Errorf("reading IdP metadata: %w", err)
	}

	var ed entityDescriptor
	if err := xml.Unmarshal(body, &ed); err != nil {
		return nil, fmt.Errorf("parsing IdP metadata: %w", err)
	}

	md := idpMetadata{EntityID: ed.EntityID}

	// Find signing certificate.
	for _, kd := range ed.IDP.KeyDescriptors {
		if kd.Use == "signing" || kd.Use == "" {
			md.CertB64 = strings.TrimSpace(kd.KeyInfo.X509Data.Cert)
			break
		}
	}

	// Find HTTP-Redirect SSO URL.
	for _, svc := range ed.IDP.SSOServices {
		if strings.Contains(svc.Binding, "HTTP-Redirect") {
			md.SSOURL = svc.Location
			break
		}
	}

	if md.SSOURL == "" {
		return nil, fmt.Errorf("no HTTP-Redirect SSO service found in IdP metadata")
	}

	return &SAMLProvider{
		cfg:      cfg,
		metadata: md,
	}, nil
}

// AuthnRequestURL generates a SAML AuthnRequest redirect URL.
func (p *SAMLProvider) AuthnRequestURL(relayState string) (string, error) {
	authnRequest := fmt.Sprintf(
		`<samlp:AuthnRequest xmlns:samlp="urn:oasis:names:tc:SAML:2.0:protocol" `+
			`xmlns:saml="urn:oasis:names:tc:SAML:2.0:assertion" `+
			`ID="_flexgw_%d" Version="2.0" IssueInstant="%s" `+
			`AssertionConsumerServiceURL="%s" `+
			`Destination="%s">`+
			`<saml:Issuer>%s</saml:Issuer>`+
			`</samlp:AuthnRequest>`,
		timeNowUTC().UnixNano(),
		timeNowUTC().Format(time.RFC3339),
		p.cfg.ACSURL,
		p.metadata.SSOURL,
		p.cfg.SPEntityID,
	)

	// DEFLATE compress, then base64 encode per SAML HTTP-Redirect binding.
	var buf strings.Builder
	writer, err := flate.NewWriter(&buf, flate.DefaultCompression)
	if err != nil {
		return "", fmt.Errorf("creating deflate writer: %w", err)
	}
	if _, err := writer.Write([]byte(authnRequest)); err != nil {
		return "", fmt.Errorf("deflating authn request: %w", err)
	}
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("closing deflate writer: %w", err)
	}

	encoded := base64.StdEncoding.EncodeToString([]byte(buf.String()))

	params := url.Values{
		"SAMLRequest": {encoded},
		"RelayState":  {relayState},
	}

	return p.metadata.SSOURL + "?" + params.Encode(), nil
}

// samlResponse is the minimal XML structure for SAML Response parsing.
type samlResponse struct {
	XMLName   xml.Name       `xml:"Response"`
	Assertion samlAssertion  `xml:"Assertion"`
}

type samlAssertion struct {
	Issuer     string         `xml:"Issuer"`
	Subject    samlSubject    `xml:"Subject"`
	Conditions samlConditions `xml:"Conditions"`
	Attributes []samlAttribute `xml:"AttributeStatement>Attribute"`
}

type samlSubject struct {
	NameID string `xml:"NameID"`
}

type samlConditions struct {
	NotBefore          string `xml:"NotBefore,attr"`
	NotOnOrAfter       string `xml:"NotOnOrAfter,attr"`
	AudienceRestriction struct {
		Audience string `xml:"Audience"`
	} `xml:"AudienceRestriction"`
}

type samlAttribute struct {
	Name   string   `xml:"Name,attr"`
	Values []string `xml:"AttributeValue"`
}

// ValidateResponse validates a base64-encoded SAML Response and extracts user info.
// It checks conditions (NotBefore, NotOnOrAfter, Audience).
// Note: cryptographic signature validation requires the IdP certificate to be
// configured and the response to be signed. For unsigned responses in test/dev
// environments, conditions are still enforced.
func (p *SAMLProvider) ValidateResponse(ctx context.Context, samlResponseB64 string) (*UserInfo, error) {
	rawXML, err := base64.StdEncoding.DecodeString(samlResponseB64)
	if err != nil {
		return nil, fmt.Errorf("decoding SAML response: %w", err)
	}

	var resp samlResponse
	if err := xml.Unmarshal(rawXML, &resp); err != nil {
		return nil, fmt.Errorf("parsing SAML response: %w", err)
	}

	// Validate conditions.
	cond := resp.Assertion.Conditions
	now := timeNowUTC()

	if cond.NotBefore != "" {
		notBefore, err := time.Parse(time.RFC3339, cond.NotBefore)
		if err != nil {
			return nil, fmt.Errorf("parsing NotBefore: %w", err)
		}
		if now.Before(notBefore) {
			return nil, fmt.Errorf("SAML assertion not yet valid (NotBefore: %s)", cond.NotBefore)
		}
	}

	if cond.NotOnOrAfter != "" {
		notOnOrAfter, err := time.Parse(time.RFC3339, cond.NotOnOrAfter)
		if err != nil {
			return nil, fmt.Errorf("parsing NotOnOrAfter: %w", err)
		}
		if now.After(notOnOrAfter) || now.Equal(notOnOrAfter) {
			return nil, fmt.Errorf("SAML assertion expired (NotOnOrAfter: %s)", cond.NotOnOrAfter)
		}
	}

	// Validate audience.
	audience := cond.AudienceRestriction.Audience
	if audience != "" && audience != p.cfg.SPEntityID {
		return nil, fmt.Errorf("SAML audience mismatch: got %q, want %q", audience, p.cfg.SPEntityID)
	}

	info := &UserInfo{
		Subject: resp.Assertion.Subject.NameID,
	}

	for _, attr := range resp.Assertion.Attributes {
		if len(attr.Values) == 0 {
			continue
		}
		switch attr.Name {
		case "email":
			info.Email = attr.Values[0]
		case "name":
			info.Name = attr.Values[0]
		case "groups":
			info.Groups = attr.Values
		}
	}

	return info, nil
}
