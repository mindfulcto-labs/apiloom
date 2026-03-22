package identity

import (
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// IPAllowlist holds parsed CIDR ranges for IP allowlisting.
type IPAllowlist struct {
	CIDRs []net.IPNet
}

// ParseAllowlist validates and parses CIDR notation strings into an IPAllowlist.
// Returns an error if any CIDR is invalid or contains a private IP range.
func ParseAllowlist(cidrs []string) (*IPAllowlist, error) {
	if len(cidrs) == 0 {
		return &IPAllowlist{}, nil
	}

	parsed := make([]net.IPNet, 0, len(cidrs))
	for _, cidr := range cidrs {
		cidr = strings.TrimSpace(cidr)
		_, ipNet, err := net.ParseCIDR(cidr)
		if err != nil {
			return nil, fmt.Errorf("invalid CIDR %q: %w", cidr, err)
		}

		if isPrivateRange(ipNet.IP) {
			return nil, fmt.Errorf("private IP range not allowed in allowlist: %s", cidr)
		}

		parsed = append(parsed, *ipNet)
	}

	return &IPAllowlist{CIDRs: parsed}, nil
}

// Contains checks if the given IP is within any of the allowed CIDRs.
func (a *IPAllowlist) Contains(ip net.IP) bool {
	for i := range a.CIDRs {
		if a.CIDRs[i].Contains(ip) {
			return true
		}
	}
	return false
}

// IsEmpty returns true if no CIDRs are configured (all IPs allowed).
func (a *IPAllowlist) IsEmpty() bool {
	return len(a.CIDRs) == 0
}

// AllowlistProvider returns the IP allowlist for an organization.
type AllowlistProvider interface {
	GetAllowlist(orgID uuid.UUID) *IPAllowlist
}

// IPAllowlistMiddleware creates HTTP middleware that checks the client IP
// against the org's configured IP allowlist. An empty allowlist permits all IPs.
// The org ID must already be in the request context (via OrgContextMiddleware).
func IPAllowlistMiddleware(provider AllowlistProvider, orgFromCtx func(r *http.Request) (uuid.UUID, bool)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			orgID, ok := orgFromCtx(r)
			if !ok {
				// No org context: pass through (middleware ordering issue, not our concern).
				next.ServeHTTP(w, r)
				return
			}

			allowlist := provider.GetAllowlist(orgID)
			if allowlist == nil || allowlist.IsEmpty() {
				// No allowlist configured: all IPs allowed (opt-in feature).
				next.ServeHTTP(w, r)
				return
			}

			clientIP := extractClientIP(r)
			if clientIP == nil {
				http.Error(w, `{"error":"IP not in allowlist"}`, http.StatusForbidden)
				return
			}

			if !allowlist.Contains(clientIP) {
				http.Error(w, `{"error":"IP not in allowlist"}`, http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// extractClientIP extracts the client IP from the request.
// It uses RemoteAddr which should already be set to the real IP by chi's RealIP middleware.
func extractClientIP(r *http.Request) net.IP {
	// chi middleware.RealIP already processes X-Forwarded-For from trusted proxies.
	// We just parse the resulting RemoteAddr.
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		// RemoteAddr might be just an IP without port.
		host = r.RemoteAddr
	}
	return net.ParseIP(host)
}

// isPrivateRange checks if an IP is in a private/reserved range.
func isPrivateRange(ip net.IP) bool {
	privateRanges := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"169.254.0.0/16",
		"127.0.0.0/8",
		"fd00::/8",
		"fe80::/10",
		"::1/128",
	}
	for _, cidr := range privateRanges {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		if network.Contains(ip) {
			return true
		}
	}
	return false
}
