// Package security provides OWASP API Security, DLP, and secret scanning capabilities.
package security

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// Finding represents a single OWASP check result.
type Finding struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Detail   string `json:"detail"`
	Action   string `json:"action"` // "block" or "warn"
}

// CheckConfig defines per-route OWASP check configuration.
type CheckConfig struct {
	InjectionEnabled      bool
	MassAssignmentEnabled bool
	AllowedFields         []string
	ExcessiveDataEnabled  bool
	MaxResponseBytes      int64
	BrokenAuthEnabled     bool
	RequiredAuthHeaders   []string
	SSRFEnabled           bool
}

// Checker performs OWASP API Security Top 10 checks on HTTP requests.
type Checker struct {
	sqlPatterns   []*regexp.Regexp
	nosqlPatterns []*regexp.Regexp
	ldapPatterns  []*regexp.Regexp
	privateNets   []*net.IPNet
	metadataHosts []string
}

// NewChecker creates a Checker with compiled patterns.
func NewChecker() *Checker {
	c := &Checker{
		metadataHosts: []string{
			"169.254.169.254",
			"metadata.google.internal",
		},
	}

	c.sqlPatterns = compilePatterns([]string{
		`(?i)'\s*(OR|AND)\s+'[^']*'\s*=\s*'`,
		`(?i);\s*(DROP|ALTER|DELETE|INSERT|UPDATE)\s+`,
		`(?i)UNION\s+(ALL\s+)?SELECT`,
		`(?i)'\s*--`,
	})

	c.nosqlPatterns = compilePatterns([]string{
		`\{\s*\$[a-z]+\s*:`,
		`\{\s*\$[a-z]+\s*,`,
	})

	c.ldapPatterns = compilePatterns([]string{
		`\*\)\(`,
		`\)\(\|`,
		`\)\(\&`,
	})

	c.privateNets = parsePrivateNets([]string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"169.254.0.0/16",
		"127.0.0.0/8",
		"fc00::/7",
	})

	return c
}

// Check runs all enabled OWASP checks against the request.
func (c *Checker) Check(req *http.Request, cfg CheckConfig) []Finding {
	var findings []Finding

	if cfg.InjectionEnabled {
		findings = append(findings, c.checkInjection(req)...)
	}
	if cfg.MassAssignmentEnabled && len(cfg.AllowedFields) > 0 {
		findings = append(findings, c.checkMassAssignment(req, cfg.AllowedFields)...)
	}
	if cfg.BrokenAuthEnabled {
		findings = append(findings, c.checkBrokenAuth(req, cfg.RequiredAuthHeaders)...)
	}
	if cfg.SSRFEnabled {
		findings = append(findings, c.checkSSRF(req)...)
	}

	return findings
}

// checkInjection scans query parameters for SQL, NoSQL, and LDAP injection patterns.
func (c *Checker) checkInjection(req *http.Request) []Finding {
	var findings []Finding

	for key, vals := range req.URL.Query() {
		for _, val := range vals {
			decoded, err := url.QueryUnescape(val)
			if err != nil {
				decoded = val
			}

			if c.matchesAny(decoded, c.sqlPatterns) ||
				c.matchesAny(decoded, c.nosqlPatterns) ||
				c.matchesAny(decoded, c.ldapPatterns) {
				findings = append(findings, Finding{
					Rule:     "injection",
					Severity: "critical",
					Detail:   "potential injection in query parameter: " + key,
					Action:   "block",
				})
			}
		}
	}

	return findings
}

// checkMassAssignment detects fields in the JSON body not on the allowlist.
func (c *Checker) checkMassAssignment(req *http.Request, allowed []string) []Finding {
	if req.Body == nil {
		return nil
	}

	ct := req.Header.Get("Content-Type")
	if !strings.Contains(ct, "application/json") {
		return nil
	}

	body, err := io.ReadAll(io.LimitReader(req.Body, 1<<20)) // 1MB limit
	if err != nil || len(body) == 0 {
		return nil
	}

	var obj map[string]json.RawMessage
	if err := json.Unmarshal(body, &obj); err != nil {
		return nil
	}

	allowSet := make(map[string]struct{}, len(allowed))
	for _, f := range allowed {
		allowSet[f] = struct{}{}
	}

	var disallowed []string
	for k := range obj {
		if _, ok := allowSet[k]; !ok {
			disallowed = append(disallowed, k)
		}
	}

	if len(disallowed) > 0 {
		return []Finding{{
			Rule:     "mass-assignment",
			Severity: "high",
			Detail:   "disallowed fields in request body: " + strings.Join(disallowed, ", "),
			Action:   "block",
		}}
	}

	return nil
}

// checkBrokenAuth verifies required auth headers are present.
func (c *Checker) checkBrokenAuth(req *http.Request, requiredHeaders []string) []Finding {
	for _, h := range requiredHeaders {
		if req.Header.Get(h) == "" {
			return []Finding{{
				Rule:     "broken-auth",
				Severity: "critical",
				Detail:   "missing required auth header: " + h,
				Action:   "block",
			}}
		}
	}
	return nil
}

// checkSSRF scans URL-typed query params for private IP targets.
func (c *Checker) checkSSRF(req *http.Request) []Finding {
	for _, vals := range req.URL.Query() {
		for _, val := range vals {
			parsed, err := url.Parse(val)
			if err != nil || parsed.Host == "" {
				continue
			}

			host := parsed.Hostname()

			// Check metadata endpoints.
			for _, mh := range c.metadataHosts {
				if host == mh {
					return []Finding{{
						Rule:     "ssrf",
						Severity: "critical",
						Detail:   "request targets cloud metadata endpoint: " + host,
						Action:   "block",
					}}
				}
			}

			// Check private IPs.
			ip := net.ParseIP(host)
			if ip == nil {
				continue
			}
			for _, pn := range c.privateNets {
				if pn.Contains(ip) {
					return []Finding{{
						Rule:     "ssrf",
						Severity: "critical",
						Detail:   "request targets private IP range: " + host,
						Action:   "block",
					}}
				}
			}
		}
	}
	return nil
}

func (c *Checker) matchesAny(input string, patterns []*regexp.Regexp) bool {
	for _, p := range patterns {
		if p.MatchString(input) {
			return true
		}
	}
	return false
}

func compilePatterns(raw []string) []*regexp.Regexp {
	patterns := make([]*regexp.Regexp, 0, len(raw))
	for _, r := range raw {
		patterns = append(patterns, regexp.MustCompile(r))
	}
	return patterns
}

func parsePrivateNets(cidrs []string) []*net.IPNet {
	nets := make([]*net.IPNet, 0, len(cidrs))
	for _, cidr := range cidrs {
		_, n, err := net.ParseCIDR(cidr)
		if err == nil {
			nets = append(nets, n)
		}
	}
	return nets
}
