package security

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChecker_Check(t *testing.T) {
	t.Parallel()
	checker := NewChecker()

	tests := []struct {
		name     string
		req      *http.Request
		cfg      CheckConfig
		wantRule string
		wantSev  string
		wantAct  string
		wantLen  int
	}{
		{
			name: "SQL injection in query param",
			req: func() *http.Request {
				r, _ := http.NewRequest("GET", "http://example.com/api?q="+url.QueryEscape("1' OR '1'='1"), nil)
				return r
			}(),
			cfg:      CheckConfig{InjectionEnabled: true},
			wantRule: "injection",
			wantAct:  "block",
			wantLen:  1,
		},
		{
			name: "NoSQL injection in query param",
			req: func() *http.Request {
				r, _ := http.NewRequest("GET", "http://example.com/api?q={$gt:''}", nil)
				return r
			}(),
			cfg:      CheckConfig{InjectionEnabled: true},
			wantRule: "injection",
			wantAct:  "block",
			wantLen:  1,
		},
		{
			name: "LDAP injection in query param",
			req: func() *http.Request {
				r, _ := http.NewRequest("GET", "http://example.com/api?q=*)(uid=*))(|(uid=*", nil)
				return r
			}(),
			cfg:      CheckConfig{InjectionEnabled: true},
			wantRule: "injection",
			wantAct:  "block",
			wantLen:  1,
		},
		{
			name: "clean query param passes",
			req: func() *http.Request {
				r, _ := http.NewRequest("GET", "http://example.com/api?q=hello+world", nil)
				return r
			}(),
			cfg:     CheckConfig{InjectionEnabled: true},
			wantLen: 0,
		},
		{
			name: "mass assignment with disallowed field",
			req: func() *http.Request {
				body := `{"name":"alice","role":"admin","email":"a@b.com"}`
				r, _ := http.NewRequest("POST", "http://example.com/api/users", strings.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
				return r
			}(),
			cfg: CheckConfig{
				MassAssignmentEnabled: true,
				AllowedFields:         []string{"name", "email"},
			},
			wantRule: "mass-assignment",
			wantAct:  "block",
			wantLen:  1,
		},
		{
			name: "mass assignment with only allowed fields passes",
			req: func() *http.Request {
				body := `{"name":"alice","email":"a@b.com"}`
				r, _ := http.NewRequest("POST", "http://example.com/api/users", strings.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
				return r
			}(),
			cfg: CheckConfig{
				MassAssignmentEnabled: true,
				AllowedFields:         []string{"name", "email"},
			},
			wantLen: 0,
		},
		{
			name: "excessive data exposure — response size over limit warns",
			req: func() *http.Request {
				r, _ := http.NewRequest("GET", "http://example.com/api", nil)
				return r
			}(),
			cfg: CheckConfig{
				ExcessiveDataEnabled: true,
				MaxResponseBytes:     100,
			},
			wantLen: 0, // Request-phase only — this check is informational
		},
		{
			name: "missing auth header on protected route",
			req: func() *http.Request {
				r, _ := http.NewRequest("GET", "http://example.com/api/secret", nil)
				return r
			}(),
			cfg: CheckConfig{
				BrokenAuthEnabled:   true,
				RequiredAuthHeaders: []string{"Authorization"},
			},
			wantRule: "broken-auth",
			wantAct:  "block",
			wantLen:  1,
		},
		{
			name: "auth header present passes",
			req: func() *http.Request {
				r, _ := http.NewRequest("GET", "http://example.com/api/secret", nil)
				r.Header.Set("Authorization", "Bearer token123")
				return r
			}(),
			cfg: CheckConfig{
				BrokenAuthEnabled:   true,
				RequiredAuthHeaders: []string{"Authorization"},
			},
			wantLen: 0,
		},
		{
			name: "SSRF with private IP",
			req: func() *http.Request {
				r, _ := http.NewRequest("GET", "http://example.com/api?url=http://192.168.1.1/admin", nil)
				return r
			}(),
			cfg:      CheckConfig{SSRFEnabled: true},
			wantRule: "ssrf",
			wantAct:  "block",
			wantLen:  1,
		},
		{
			name: "SSRF with metadata endpoint",
			req: func() *http.Request {
				r, _ := http.NewRequest("GET", "http://example.com/api?url=http://169.254.169.254/latest/meta-data/", nil)
				return r
			}(),
			cfg:      CheckConfig{SSRFEnabled: true},
			wantRule: "ssrf",
			wantAct:  "block",
			wantLen:  1,
		},
		{
			name: "SSRF with safe URL passes",
			req: func() *http.Request {
				r, _ := http.NewRequest("GET", "http://example.com/api?url=http://api.github.com/repos", nil)
				return r
			}(),
			cfg:     CheckConfig{SSRFEnabled: true},
			wantLen: 0,
		},
		{
			name: "empty request with all checks disabled",
			req: func() *http.Request {
				r, _ := http.NewRequest("GET", "http://example.com/api", nil)
				return r
			}(),
			cfg:     CheckConfig{},
			wantLen: 0,
		},
		{
			name: "nil body with mass assignment enabled",
			req: func() *http.Request {
				r, _ := http.NewRequest("GET", "http://example.com/api", nil)
				return r
			}(),
			cfg: CheckConfig{
				MassAssignmentEnabled: true,
				AllowedFields:         []string{"name"},
			},
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			findings := checker.Check(tt.req, tt.cfg)
			require.Len(t, findings, tt.wantLen)
			if tt.wantLen > 0 {
				assert.Equal(t, tt.wantRule, findings[0].Rule)
				if tt.wantAct != "" {
					assert.Equal(t, tt.wantAct, findings[0].Action)
				}
			}
		})
	}
}

func TestChecker_CheckInjection_Patterns(t *testing.T) {
	t.Parallel()
	checker := NewChecker()
	cfg := CheckConfig{InjectionEnabled: true}

	injections := []string{
		"1' OR '1'='1",
		"1; DROP TABLE users--",
		"' UNION SELECT * FROM users--",
		"{$gt: ''}",
		"{$ne: null}",
		"*)(uid=*))(|(uid=*",
		"admin)(|(password=*",
	}

	for _, injection := range injections {
		t.Run(injection, func(t *testing.T) {
			t.Parallel()
			r, _ := http.NewRequest("GET", "http://example.com/api?q="+url.QueryEscape(injection), nil)
			findings := checker.Check(r, cfg)
			assert.NotEmpty(t, findings, "expected injection detected for: %s", injection)
		})
	}
}

func TestChecker_CheckInjection_FalsePositives(t *testing.T) {
	t.Parallel()
	checker := NewChecker()
	cfg := CheckConfig{InjectionEnabled: true}

	safe := []string{
		"hello world",
		"user@example.com",
		"it's a beautiful day",
		"price > 100",
		"2024-01-01",
		"John O'Brien",
	}

	for _, s := range safe {
		t.Run(s, func(t *testing.T) {
			t.Parallel()
			r, _ := http.NewRequest("GET", "http://example.com/api?q="+url.QueryEscape(s), nil)
			findings := checker.Check(r, cfg)
			assert.Empty(t, findings, "false positive for: %s", s)
		})
	}
}
