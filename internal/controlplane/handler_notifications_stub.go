package controlplane

import (
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// RegisterNotificationStubRoutes adds demo-quality stub endpoints for notifications,
// announcements, insights, audit, logs, traffic, billing, and SLOs.
// Data is deterministic (no random values) so the portal looks consistent across restarts.
// Replace with real implementations when backends are built.
func RegisterNotificationStubRoutes(r chi.Router) {
	now := time.Now().UTC()

	// ── Notifications ──────────────────────────────────────────────────
	r.Route("/notifications", func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, map[string]any{
				"data":     demoNotifications(now),
				"has_more": false,
			})
		})
		r.Get("/unread-count", func(w http.ResponseWriter, r *http.Request) {
			// Count unread from demoNotifications
			unread := 0
			for _, n := range demoNotifications(now) {
				if read, ok := n["is_read"].(bool); ok && !read {
					unread++
				}
			}
			WriteJSON(w, http.StatusOK, map[string]int{"count": unread})
		})
	})

	// ── Announcements ──────────────────────────────────────────────────
	r.Route("/announcements", func(r chi.Router) {
		r.Get("/active", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, demoAnnouncements(now))
		})
		r.Post("/{id}/dismiss", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	})

	// ── Insights ───────────────────────────────────────────────────────
	r.Route("/insights", func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			data := demoInsights(now)
			WriteJSON(w, http.StatusOK, map[string]any{
				"data":     data,
				"has_more": false,
			})
		})
		r.Get("/summary", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, map[string]any{
				"total": 5, "critical": 1, "warning": 2, "info": 2,
			})
		})
		r.Post("/{id}/dismiss", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	})

	// ── Traffic metrics ────────────────────────────────────────────────
	r.Route("/traffic", func(r chi.Router) {
		r.Get("/metrics", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, demoTrafficMetrics(now))
		})
		r.Get("/top-routes", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, demoTopRoutes())
		})
	})

	// ── Audit log ──────────────────────────────────────────────────────
	r.Get("/audit", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{
			"data":     demoAuditLog(now),
			"has_more": false,
		})
	})

	// ── Request logs ───────────────────────────────────────────────────
	r.Get("/logs", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{
			"data":     demoRequestLogs(now),
			"has_more": false,
		})
	})
	r.Get("/logs/{id}", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, demoRequestLogDetail(now, chi.URLParam(r, "id")))
	})

	// ── Billing usage ──────────────────────────────────────────────────
	r.Get("/billing/usage", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, demoBillingUsage())
	})

	// ── SLOs ───────────────────────────────────────────────────────────
	r.Get("/slos", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{
			"data":     demoSLOs(now),
			"has_more": false,
		})
	})

	// ── Graph stubs (unchanged) ────────────────────────────────────────
	r.Route("/graph", func(r chi.Router) {
		r.Get("/dependencies/{nodeId}", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, map[string]any{
				"nodes": []any{
					// Services (gateway instances)
					map[string]any{"id": "svc-gw", "type": "Service", "label": "Production Gateway", "metadata": map[string]any{"status": "healthy", "version": "1.4.0", "rps": 160}},
					map[string]any{"id": "svc-ai", "type": "Service", "label": "AI Gateway", "metadata": map[string]any{"status": "healthy", "version": "0.8.4", "rps": 45}},
					// Routes
					map[string]any{"id": "rt-users", "type": "Route", "label": "/api/v1/users", "metadata": map[string]any{"method": "GET", "rps": 340}},
					map[string]any{"id": "rt-orders", "type": "Route", "label": "/api/v1/orders", "metadata": map[string]any{"method": "POST", "rps": 580}},
					map[string]any{"id": "rt-products", "type": "Route", "label": "/api/v1/products", "metadata": map[string]any{"method": "GET", "rps": 220}},
					map[string]any{"id": "rt-payments", "type": "Route", "label": "/api/v1/payments", "metadata": map[string]any{"method": "POST", "rps": 120}},
					map[string]any{"id": "rt-search", "type": "Route", "label": "/api/v1/search", "metadata": map[string]any{"method": "GET", "rps": 95, "p99_ms": 2810}},
					map[string]any{"id": "rt-ai", "type": "Route", "label": "/api/v1/ai/completions", "metadata": map[string]any{"method": "POST", "rps": 45}},
					map[string]any{"id": "rt-graphql", "type": "Route", "label": "/graphql", "metadata": map[string]any{"method": "POST", "protocol": "graphql"}},
					map[string]any{"id": "rt-ws", "type": "Route", "label": "/ws/v1/events", "metadata": map[string]any{"protocol": "websocket"}},
					// Backends
					map[string]any{"id": "be-users", "type": "Backend", "label": "users-service", "metadata": map[string]any{"url": "http://users-svc:8080", "healthy": true}},
					map[string]any{"id": "be-orders", "type": "Backend", "label": "orders-service", "metadata": map[string]any{"url": "http://orders-svc:8080", "healthy": true}},
					map[string]any{"id": "be-payments", "type": "Backend", "label": "payments-service", "metadata": map[string]any{"url": "http://payments-svc:8443", "healthy": true}},
					map[string]any{"id": "be-search", "type": "Backend", "label": "search-service", "metadata": map[string]any{"url": "http://search-svc:9200", "healthy": false}},
					map[string]any{"id": "be-ai", "type": "Backend", "label": "ai-service", "metadata": map[string]any{"url": "http://ai-gateway:8080", "healthy": true}},
					map[string]any{"id": "be-graphql", "type": "Backend", "label": "graphql-federation", "metadata": map[string]any{"url": "http://graphql:4000", "healthy": true}},
					// Consumers
					map[string]any{"id": "cs-mobile", "type": "Consumer", "label": "mobile-app", "metadata": map[string]any{"plan": "enterprise", "rps": 280}},
					map[string]any{"id": "cs-web", "type": "Consumer", "label": "web-dashboard", "metadata": map[string]any{"plan": "enterprise", "rps": 190}},
					map[string]any{"id": "cs-partner", "type": "Consumer", "label": "partner-integration", "metadata": map[string]any{"plan": "pro", "rps": 85}},
					map[string]any{"id": "cs-pipeline", "type": "Consumer", "label": "data-pipeline", "metadata": map[string]any{"plan": "enterprise", "rps": 120}},
					// Plugins
					map[string]any{"id": "pl-auth", "type": "Plugin", "label": "auth-jwt", "metadata": map[string]any{"enabled": true, "priority": 1}},
					map[string]any{"id": "pl-rate", "type": "Plugin", "label": "rate-limit", "metadata": map[string]any{"enabled": true, "priority": 2}},
					map[string]any{"id": "pl-cors", "type": "Plugin", "label": "cors", "metadata": map[string]any{"enabled": true, "priority": 3}},
					map[string]any{"id": "pl-ai", "type": "Plugin", "label": "ai-proxy", "metadata": map[string]any{"enabled": true, "priority": 4}},
					map[string]any{"id": "pl-cb", "type": "Plugin", "label": "circuit-breaker", "metadata": map[string]any{"enabled": true, "priority": 5}},
					// Agents
					map[string]any{"id": "ag-deploy", "type": "Agent", "label": "deployment-bot", "metadata": map[string]any{"trust": "elevated", "status": "active"}},
					map[string]any{"id": "ag-monitor", "type": "Agent", "label": "monitoring-agent", "metadata": map[string]any{"trust": "basic", "status": "active"}},
				},
				"edges": []any{
					// Gateway → Routes
					map[string]any{"source": "svc-gw", "target": "rt-users", "relationship": "routes", "confidence": 1.0},
					map[string]any{"source": "svc-gw", "target": "rt-orders", "relationship": "routes", "confidence": 1.0},
					map[string]any{"source": "svc-gw", "target": "rt-products", "relationship": "routes", "confidence": 1.0},
					map[string]any{"source": "svc-gw", "target": "rt-payments", "relationship": "routes", "confidence": 1.0},
					map[string]any{"source": "svc-gw", "target": "rt-search", "relationship": "routes", "confidence": 1.0},
					map[string]any{"source": "svc-gw", "target": "rt-graphql", "relationship": "routes", "confidence": 1.0},
					map[string]any{"source": "svc-gw", "target": "rt-ws", "relationship": "routes", "confidence": 1.0},
					map[string]any{"source": "svc-ai", "target": "rt-ai", "relationship": "routes", "confidence": 1.0},
					// Routes → Backends
					map[string]any{"source": "rt-users", "target": "be-users", "relationship": "proxies_to", "confidence": 1.0},
					map[string]any{"source": "rt-orders", "target": "be-orders", "relationship": "proxies_to", "confidence": 1.0},
					map[string]any{"source": "rt-products", "target": "be-orders", "relationship": "proxies_to", "confidence": 1.0},
					map[string]any{"source": "rt-payments", "target": "be-payments", "relationship": "proxies_to", "confidence": 1.0},
					map[string]any{"source": "rt-search", "target": "be-search", "relationship": "proxies_to", "confidence": 0.85},
					map[string]any{"source": "rt-ai", "target": "be-ai", "relationship": "proxies_to", "confidence": 1.0},
					map[string]any{"source": "rt-graphql", "target": "be-graphql", "relationship": "proxies_to", "confidence": 1.0},
					// Consumers → Routes
					map[string]any{"source": "cs-mobile", "target": "rt-users", "relationship": "consumes", "confidence": 0.95},
					map[string]any{"source": "cs-mobile", "target": "rt-orders", "relationship": "consumes", "confidence": 0.92},
					map[string]any{"source": "cs-mobile", "target": "rt-payments", "relationship": "consumes", "confidence": 0.88},
					map[string]any{"source": "cs-web", "target": "rt-users", "relationship": "consumes", "confidence": 0.97},
					map[string]any{"source": "cs-web", "target": "rt-products", "relationship": "consumes", "confidence": 0.94},
					map[string]any{"source": "cs-web", "target": "rt-search", "relationship": "consumes", "confidence": 0.91},
					map[string]any{"source": "cs-partner", "target": "rt-orders", "relationship": "consumes", "confidence": 0.89},
					map[string]any{"source": "cs-pipeline", "target": "rt-ai", "relationship": "consumes", "confidence": 0.96},
					// Plugins → Routes (applied to)
					map[string]any{"source": "pl-auth", "target": "rt-users", "relationship": "applied_to", "confidence": 1.0},
					map[string]any{"source": "pl-auth", "target": "rt-orders", "relationship": "applied_to", "confidence": 1.0},
					map[string]any{"source": "pl-rate", "target": "rt-search", "relationship": "applied_to", "confidence": 1.0},
					map[string]any{"source": "pl-ai", "target": "rt-ai", "relationship": "applied_to", "confidence": 1.0},
					map[string]any{"source": "pl-cb", "target": "rt-payments", "relationship": "applied_to", "confidence": 1.0},
					// Agents → Routes
					map[string]any{"source": "ag-deploy", "target": "rt-orders", "relationship": "manages", "confidence": 0.92},
					map[string]any{"source": "ag-monitor", "target": "rt-search", "relationship": "monitors", "confidence": 0.98},
				},
			})
		})
		r.Get("/impact/{nodeId}", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, map[string]any{
				"impacted": []any{},
			})
		})
		r.Get("/drift", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, []any{})
		})
		r.Get("/shadow-apis", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, []any{})
		})
		r.Post("/query", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, map[string]any{
				"answer":  "I'm Apiloom Brain. The graph database is still building — ask me questions once APIs are flowing through the gateway.",
				"sources": []any{},
			})
		})
	})
}

// ──────────────────────────────────────────────────────────────────────
// Demo data generators — deterministic, no random values.
// ──────────────────────────────────────────────────────────────────────

func ts(t time.Time) string { return t.Format(time.RFC3339) }

func demoNotifications(now time.Time) []map[string]any {
	orgID := "a1b2c3d4-0000-4000-8000-000000000001"
	return []map[string]any{
		{
			"id": "ntf-00000000-0001", "org_id": orgID,
			"category": "security", "title": "API key expiring in 3 days",
			"message":  "The key ending in ...7f2a for consumer 'mobile-app' expires on " + now.Add(72*time.Hour).Format("Jan 2") + ". Rotate it to avoid service interruption.",
			"severity": "warning", "is_read": false,
			"created_at": ts(now.Add(-2 * time.Hour)),
		},
		{
			"id": "ntf-00000000-0002", "org_id": orgID,
			"category": "usage", "title": "Rate limit threshold reached",
			"message":  "Consumer 'partner-integration' hit 90% of its rate limit on /api/v1/orders in the last hour (4,500 of 5,000 req/min).",
			"severity": "warning", "is_read": false,
			"created_at": ts(now.Add(-4 * time.Hour)),
		},
		{
			"id": "ntf-00000000-0003", "org_id": orgID,
			"category": "system", "title": "New security patch available",
			"message":  "Apiloom Gateway v1.4.2 includes a fix for CVE-2026-1847 (JWT audience bypass). Update your data plane at your earliest convenience.",
			"severity": "critical", "is_read": false,
			"created_at": ts(now.Add(-6 * time.Hour)),
		},
		{
			"id": "ntf-00000000-0004", "org_id": orgID,
			"category": "billing", "title": "Monthly billing cycle completed",
			"message":  "Your March 2026 invoice is ready: 2.4M requests, 1.1M AI tokens, $347.82 total. View details in Billing.",
			"severity": "info", "is_read": true,
			"created_at": ts(now.Add(-26 * time.Hour)),
		},
		{
			"id": "ntf-00000000-0005", "org_id": orgID,
			"category": "security", "title": "Unusual traffic pattern detected",
			"message":  "A 340% spike in 401 responses from IP 203.0.113.42 targeting /api/v1/auth/token over the last 15 minutes. Automatic rate limiting has been applied.",
			"severity": "critical", "is_read": false,
			"created_at": ts(now.Add(-45 * time.Minute)),
		},
		{
			"id": "ntf-00000000-0006", "org_id": orgID,
			"category": "system", "title": "Scheduled maintenance window",
			"message":  "Control plane maintenance is scheduled for " + now.Add(48*time.Hour).Format("Jan 2, 3:04 PM") + " UTC (approx. 5 minutes). Data plane traffic will not be affected.",
			"severity": "info", "is_read": true,
			"created_at": ts(now.Add(-48 * time.Hour)),
		},
		{
			"id": "ntf-00000000-0007", "org_id": orgID,
			"category": "usage", "title": "AI token budget 85% consumed",
			"message":  "Your organization has used 850,000 of 1,000,000 allocated AI tokens this billing period. Consider upgrading your plan or adjusting per-consumer budgets.",
			"severity": "warning", "is_read": false,
			"created_at": ts(now.Add(-8 * time.Hour)),
		},
	}
}

func demoAnnouncements(now time.Time) []map[string]any {
	return []map[string]any{
		{
			"id": "ann-00000000-0001", "type": "info",
			"title":   "Apiloom v1.4 is live",
			"message": "New in this release: SLO monitoring, graph-based dependency maps, and SCIM 2.0 provisioning. Check the changelog for full details.",
			"action_url": "/changelog",
			"created_at": ts(now.Add(-3 * 24 * time.Hour)),
		},
		{
			"id": "ann-00000000-0002", "type": "warning",
			"title":   "Deprecation notice: Legacy key format",
			"message": "API keys using the old 'fg_' prefix will stop working on April 30, 2026. Rotate any remaining legacy keys to the new 'al_' format.",
			"action_url": "/settings/api-keys",
			"created_at": ts(now.Add(-7 * 24 * time.Hour)),
		},
		{
			"id": "ann-00000000-0003", "type": "success",
			"title":   "SOC 2 Type I certification achieved",
			"message": "Apiloom has completed SOC 2 Type I certification. Request the report from your account manager or download it from the compliance dashboard.",
			"action_url": "/compliance",
			"created_at": ts(now.Add(-10 * 24 * time.Hour)),
		},
	}
}

func demoInsights(now time.Time) []map[string]any {
	orgID := "a1b2c3d4-0000-4000-8000-000000000001"
	return []map[string]any{
		{
			"id": "ins-00000000-0001", "org_id": orgID,
			"type": "performance", "severity": "critical",
			"title":          "High P99 latency on /api/v1/search",
			"description":    "P99 latency has exceeded 2,800ms over the last 3 hours, compared to the 7-day average of 420ms. The upstream search-service is responding slowly.",
			"recommendation": "Check search-service health and consider enabling response caching for this route.",
			"action_url":     "/routes/rt-00000004",
			"created_at":     ts(now.Add(-1 * time.Hour)),
		},
		{
			"id": "ins-00000000-0002", "org_id": orgID,
			"type": "security", "severity": "warning",
			"title":          "3 API keys expiring within 7 days",
			"description":    "Keys for consumers mobile-app, web-dashboard, and partner-integration are approaching their expiry dates.",
			"recommendation": "Rotate these keys now to prevent authentication failures during peak traffic.",
			"action_url":     "/consumers",
			"created_at":     ts(now.Add(-3 * time.Hour)),
		},
		{
			"id": "ins-00000000-0003", "org_id": orgID,
			"type": "cost", "severity": "warning",
			"title":          "AI token budget 85% consumed with 9 days remaining",
			"description":    "At the current burn rate of ~28,000 tokens/day, your organization will exhaust its 1M token allocation 3 days before the billing cycle resets.",
			"recommendation": "Set per-consumer token caps or upgrade to the next tier to avoid service interruption.",
			"action_url":     "/billing",
			"created_at":     ts(now.Add(-5 * time.Hour)),
		},
		{
			"id": "ins-00000000-0004", "org_id": orgID,
			"type": "reliability", "severity": "info",
			"title":          "Circuit breaker triggered on payments-service",
			"description":    "The payments-service backend tripped its circuit breaker twice in the last 24 hours (error rate exceeded 50% threshold). It recovered automatically within 30 seconds each time.",
			"recommendation": "Review payments-service logs and consider increasing the error threshold or adding a fallback response.",
			"action_url":     "/routes/rt-00000005",
			"created_at":     ts(now.Add(-12 * time.Hour)),
		},
		{
			"id": "ins-00000000-0005", "org_id": orgID,
			"type": "performance", "severity": "info",
			"title":          "Unused route detected: /api/v1/legacy/sync",
			"description":    "This route has received 0 requests in the last 30 days. It proxies to legacy-sync-service which is still consuming resources.",
			"recommendation": "Consider deprecating this route and decommissioning the backend to reduce infrastructure cost.",
			"action_url":     "/routes/rt-00000009",
			"created_at":     ts(now.Add(-24 * time.Hour)),
		},
	}
}

func demoTrafficMetrics(now time.Time) map[string]any {
	// 24 hourly data points showing a realistic daily traffic pattern.
	// Shape: low overnight, morning ramp, midday peak, evening decline.
	hourlyShape := []float64{
		120, 95, 70, 55, 60, 85, // 00:00-05:00 (low)
		180, 350, 620, 780, 850, 910, // 06:00-11:00 (ramp-up)
		870, 830, 890, 920, 860, 740, // 12:00-17:00 (peak + plateau)
		580, 420, 310, 250, 200, 160, // 18:00-23:00 (decline)
	}

	timeSeries := make([]map[string]any, 24)
	for i := 0; i < 24; i++ {
		rps := hourlyShape[i]
		errRate := 0.02 + 0.01*math.Sin(float64(i)*0.5) // 1-3% error rate wobble
		p50 := 12.0 + 3.0*math.Sin(float64(i)*0.3)
		p99 := 85.0 + 40.0*math.Sin(float64(i)*0.4)
		timeSeries[i] = map[string]any{
			"timestamp":  ts(now.Add(time.Duration(i-23) * time.Hour)),
			"requests":   int(rps * 3600), // requests in that hour
			"errors":     int(rps * 3600 * errRate),
			"latency_p50": math.Round(p50*10) / 10,
			"latency_p99": math.Round(p99*10) / 10,
		}
	}

	return map[string]any{
		"rps":                 160,
		"p50_ms":              14.2,
		"p99_ms":              92.5,
		"error_rate":          0.023,
		"active_connections":  847,
		"requests_per_second": 160,
		"time_series":         timeSeries,
	}
}

func demoTopRoutes() []map[string]any {
	return []map[string]any{
		{"route_id": "rt-00000001", "route_name": "GET /api/v1/users", "request_count": 482310, "avg_latency_ms": 12.4, "error_count": 1205, "p99_latency_ms": 78.0},
		{"route_id": "rt-00000002", "route_name": "POST /api/v1/orders", "request_count": 341892, "avg_latency_ms": 28.7, "error_count": 4102, "p99_latency_ms": 145.0},
		{"route_id": "rt-00000003", "route_name": "GET /api/v1/products", "request_count": 298450, "avg_latency_ms": 8.9, "error_count": 590, "p99_latency_ms": 45.0},
		{"route_id": "rt-00000004", "route_name": "GET /api/v1/search", "request_count": 187230, "avg_latency_ms": 142.3, "error_count": 9340, "p99_latency_ms": 2810.0},
		{"route_id": "rt-00000005", "route_name": "POST /api/v1/payments", "request_count": 156780, "avg_latency_ms": 65.4, "error_count": 7839, "p99_latency_ms": 320.0},
		{"route_id": "rt-00000006", "route_name": "POST /api/v1/ai/completions", "request_count": 94520, "avg_latency_ms": 380.2, "error_count": 2835, "p99_latency_ms": 1450.0},
		{"route_id": "rt-00000007", "route_name": "GET /api/v1/inventory", "request_count": 78340, "avg_latency_ms": 15.1, "error_count": 391, "p99_latency_ms": 62.0},
		{"route_id": "rt-00000008", "route_name": "PUT /api/v1/users/{id}", "request_count": 45210, "avg_latency_ms": 22.8, "error_count": 678, "p99_latency_ms": 110.0},
		{"route_id": "rt-00000009", "route_name": "GET /api/v1/legacy/sync", "request_count": 0, "avg_latency_ms": 0.0, "error_count": 0, "p99_latency_ms": 0.0},
		{"route_id": "rt-00000010", "route_name": "DELETE /api/v1/sessions", "request_count": 12890, "avg_latency_ms": 6.3, "error_count": 64, "p99_latency_ms": 28.0},
	}
}

func demoAuditLog(now time.Time) []map[string]any {
	entries := []struct {
		hoursAgo     int
		actor, email string
		action       string
		resType      string
		resName      string
		details      string
		ip           string
	}{
		{1, "Alice Admin", "admin@acme.corp", "rotated", "api_key", "mobile-app-prod-key", "Key rotated. New expiry: 2026-06-22", "10.0.1.12"},
		{2, "system", "system@apiloom", "enabled", "plugin", "rate-limit-sliding-window", "Enabled on route /api/v1/orders", "10.0.1.1"},
		{3, "Dave Developer", "dev@acme.corp", "created", "route", "GET /api/v1/recommendations", "Backend: recommendations-service:8080", "192.168.1.45"},
		{5, "Alice Admin", "admin@acme.corp", "updated", "consumer", "partner-integration", "Rate limit increased from 1000 to 5000 req/min", "10.0.1.12"},
		{6, "system", "system@apiloom", "disabled", "plugin", "cors-permissive", "Auto-disabled: AllowAllOrigins is not permitted in production", "10.0.1.1"},
		{8, "Dave Developer", "dev@acme.corp", "created", "webhook", "order-events-webhook", "URL: https://hooks.acme.corp/orders, events: order.created, order.updated", "192.168.1.45"},
		{10, "Alice Admin", "admin@acme.corp", "updated", "environment", "staging", "Promoted config version 47 from dev to staging", "10.0.1.12"},
		{14, "system", "system@apiloom", "created", "ai_model", "gpt-4o-mini", "Added as available model with 100k token budget", "10.0.1.1"},
		{18, "Dave Developer", "dev@acme.corp", "deleted", "route", "GET /api/v1/legacy/health", "Deprecated route removed after 90 days of zero traffic", "192.168.1.45"},
		{22, "Alice Admin", "admin@acme.corp", "enabled", "plugin", "jwt-auth", "Enabled globally on production environment", "10.0.1.12"},
		{26, "system", "system@apiloom", "rotated", "api_key", "web-dashboard-key", "Automatic rotation triggered by 90-day policy", "10.0.1.1"},
		{30, "Dave Developer", "dev@acme.corp", "created", "route", "POST /api/v1/ai/completions", "AI proxy route with token budget enforcement", "192.168.1.45"},
		{36, "Alice Admin", "admin@acme.corp", "updated", "consumer", "mobile-app", "Added to 'premium' consumer group", "10.0.1.12"},
		{42, "system", "system@apiloom", "enabled", "plugin", "circuit-breaker", "Enabled on payments-service backend (threshold: 50%, timeout: 30s)", "10.0.1.1"},
		{48, "Dave Developer", "dev@acme.corp", "updated", "route", "POST /api/v1/orders", "Added request body validation schema", "192.168.1.45"},
		{54, "Alice Admin", "admin@acme.corp", "created", "consumer", "analytics-pipeline", "Internal consumer for analytics data ingestion", "10.0.1.12"},
		{60, "system", "system@apiloom", "updated", "environment", "production", "Config version 46 applied (hot reload, 0 downtime)", "10.0.1.1"},
		{72, "Dave Developer", "dev@acme.corp", "created", "api_key", "analytics-pipeline-key", "Scoped to /api/v1/events/* routes only", "192.168.1.45"},
		{80, "Alice Admin", "admin@acme.corp", "deleted", "consumer", "test-consumer-tmp", "Removed temporary test consumer from production", "10.0.1.12"},
		{96, "system", "system@apiloom", "enabled", "plugin", "dlp-pii-masking", "PII masking enabled on all AI proxy routes", "10.0.1.1"},
		{108, "Dave Developer", "dev@acme.corp", "updated", "route", "GET /api/v1/search", "Increased timeout to 10s, enabled response caching (TTL: 60s)", "192.168.1.45"},
		{120, "Alice Admin", "admin@acme.corp", "created", "environment", "load-test", "Ephemeral environment for Black Friday load testing", "10.0.1.12"},
		{132, "system", "system@apiloom", "disabled", "plugin", "debug-logging", "Auto-disabled after 24h (was enabled for incident investigation)", "10.0.1.1"},
		{144, "Dave Developer", "dev@acme.corp", "created", "route", "GET /api/v1/inventory", "Backend: inventory-service:8080, method: GET", "192.168.1.45"},
		{156, "Alice Admin", "admin@acme.corp", "updated", "api_key", "partner-integration-key", "Extended expiry to 2026-09-01 per partner agreement", "10.0.1.12"},
		{168, "system", "system@apiloom", "updated", "plugin", "rate-limit-sliding-window", "Global default updated from 1000 to 2000 req/min", "10.0.1.1"},
	}

	result := make([]map[string]any, len(entries))
	for i, e := range entries {
		result[i] = map[string]any{
			"id":            fmt.Sprintf("aud-%08d", i+1),
			"timestamp":     ts(now.Add(-time.Duration(e.hoursAgo) * time.Hour)),
			"actor_name":    e.actor,
			"actor_email":   e.email,
			"action":        e.action,
			"resource_type": e.resType,
			"resource_name": e.resName,
			"details":       e.details,
			"ip":            e.ip,
		}
	}
	return result
}

func demoRequestLogs(now time.Time) []map[string]any {
	type logEntry struct {
		minAgo   int
		method   string
		path     string
		status   int
		latency  float64
		route    string
		consumer string
		reqSize  int
		resSize  int
		ip       string
		ua       string
	}

	entries := []logEntry{
		{1, "GET", "/api/v1/users", 200, 11.2, "get-users", "web-dashboard", 0, 4520, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{1, "POST", "/api/v1/orders", 201, 34.8, "create-order", "mobile-app", 1280, 890, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{1, "GET", "/api/v1/products", 200, 7.4, "get-products", "web-dashboard", 0, 12400, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{2, "POST", "/api/v1/ai/completions", 200, 482.1, "ai-completions", "web-dashboard", 3200, 8900, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{2, "GET", "/api/v1/users/u-001", 200, 9.8, "get-user-by-id", "mobile-app", 0, 1240, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{3, "GET", "/api/v1/search?q=wireless+headphones", 200, 2840.3, "search", "web-dashboard", 0, 34200, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{3, "POST", "/api/v1/payments", 200, 72.5, "create-payment", "mobile-app", 980, 420, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{4, "GET", "/api/v1/orders", 200, 15.3, "list-orders", "partner-integration", 0, 28700, "192.168.1.100", "PartnerSDK/2.0"},
		{4, "DELETE", "/api/v1/sessions/s-expired", 204, 5.1, "delete-session", "web-dashboard", 0, 0, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{5, "POST", "/api/v1/orders", 400, 3.2, "create-order", "partner-integration", 450, 320, "192.168.1.100", "PartnerSDK/2.0"},
		{5, "GET", "/api/v1/users", 200, 10.8, "get-users", "mobile-app", 0, 4480, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{6, "GET", "/api/v1/inventory", 200, 14.7, "get-inventory", "web-dashboard", 0, 19800, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{7, "POST", "/api/v1/ai/completions", 200, 1250.6, "ai-completions", "mobile-app", 5400, 22100, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{8, "GET", "/api/v1/products/p-042", 404, 2.1, "get-product-by-id", "partner-integration", 0, 180, "192.168.1.100", "PartnerSDK/2.0"},
		{8, "PUT", "/api/v1/users/u-007", 200, 18.4, "update-user", "web-dashboard", 2100, 1240, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{9, "GET", "/api/v1/orders", 429, 1.4, "list-orders", "partner-integration", 0, 120, "192.168.1.100", "PartnerSDK/2.0"},
		{10, "GET", "/api/v1/search?q=laptop+stand", 200, 320.7, "search", "mobile-app", 0, 18400, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{11, "POST", "/api/v1/payments", 502, 5002.0, "create-payment", "mobile-app", 980, 220, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{12, "GET", "/api/v1/users", 200, 12.0, "get-users", "partner-integration", 0, 4510, "192.168.1.100", "PartnerSDK/2.0"},
		{13, "GET", "/api/v1/products", 200, 8.1, "get-products", "mobile-app", 0, 12380, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{14, "POST", "/api/v1/orders", 201, 31.2, "create-order", "web-dashboard", 1340, 910, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{15, "GET", "/api/v1/users/u-999", 404, 2.8, "get-user-by-id", "mobile-app", 0, 180, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{16, "POST", "/api/v1/ai/completions", 200, 410.3, "ai-completions", "partner-integration", 2800, 7600, "192.168.1.100", "PartnerSDK/2.0"},
		{18, "GET", "/api/v1/orders", 200, 16.1, "list-orders", "web-dashboard", 0, 28500, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{20, "GET", "/api/v1/inventory", 500, 45.2, "get-inventory", "mobile-app", 0, 280, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{22, "PUT", "/api/v1/users/u-003", 200, 19.7, "update-user", "web-dashboard", 1800, 1240, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{25, "POST", "/api/v1/payments", 200, 58.3, "create-payment", "web-dashboard", 1020, 430, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{28, "GET", "/api/v1/products", 200, 9.2, "get-products", "partner-integration", 0, 12420, "192.168.1.100", "PartnerSDK/2.0"},
		{30, "GET", "/api/v1/search?q=ergonomic+keyboard", 200, 290.4, "search", "web-dashboard", 0, 15600, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{32, "DELETE", "/api/v1/sessions/s-old", 204, 4.8, "delete-session", "mobile-app", 0, 0, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{35, "GET", "/api/v1/users", 401, 1.2, "get-users", "unknown", 0, 140, "203.0.113.42", "curl/7.88.1"},
		{36, "POST", "/api/v1/orders", 201, 29.4, "create-order", "mobile-app", 1190, 870, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{38, "GET", "/api/v1/users", 200, 11.5, "get-users", "web-dashboard", 0, 4490, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{40, "POST", "/api/v1/ai/completions", 200, 390.8, "ai-completions", "web-dashboard", 2600, 6800, "10.0.1.50", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},
		{42, "GET", "/api/v1/products", 500, 52.7, "get-products", "mobile-app", 0, 280, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{45, "GET", "/api/v1/orders", 200, 14.9, "list-orders", "partner-integration", 0, 28600, "192.168.1.100", "PartnerSDK/2.0"},
		{48, "PUT", "/api/v1/users/u-012", 200, 21.3, "update-user", "mobile-app", 2200, 1240, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{50, "GET", "/api/v1/inventory", 200, 13.9, "get-inventory", "partner-integration", 0, 19700, "192.168.1.100", "PartnerSDK/2.0"},
		{52, "POST", "/api/v1/payments", 200, 61.7, "create-payment", "partner-integration", 990, 440, "192.168.1.100", "PartnerSDK/2.0"},
		{55, "GET", "/api/v1/search?q=usb-c+hub", 200, 310.5, "search", "mobile-app", 0, 21300, "10.0.1.71", "Apiloom-iOS/3.2.1"},
		{58, "GET", "/api/v1/users", 200, 10.4, "get-users", "mobile-app", 0, 4500, "10.0.1.71", "Apiloom-iOS/3.2.1"},
	}

	result := make([]map[string]any, len(entries))
	for i, e := range entries {
		result[i] = map[string]any{
			"id":            fmt.Sprintf("log-%08d", i+1),
			"timestamp":     ts(now.Add(-time.Duration(e.minAgo) * time.Minute)),
			"method":        e.method,
			"path":          e.path,
			"status":        e.status,
			"latency_ms":    e.latency,
			"route_name":    e.route,
			"consumer_name": e.consumer,
			"request_size":  e.reqSize,
			"response_size": e.resSize,
			"request_id":    fmt.Sprintf("req-%08d-%04d", i+1, e.minAgo),
			"ip":            e.ip,
			"user_agent":    e.ua,
		}
	}
	return result
}

func demoRequestLogDetail(now time.Time, id string) map[string]any {
	return map[string]any{
		"id":            id,
		"timestamp":     ts(now.Add(-4 * time.Minute)),
		"method":        "POST",
		"path":          "/api/v1/orders",
		"status":        201,
		"latency_ms":    34.8,
		"route_name":    "create-order",
		"consumer_name": "mobile-app",
		"request_size":  1280,
		"response_size": 890,
		"request_id":    "req-00000002-0001",
		"ip":            "10.0.1.71",
		"user_agent":    "Apiloom-iOS/3.2.1",
		"request_headers": map[string]string{
			"Content-Type":    "application/json",
			"Accept":          "application/json",
			"X-Request-ID":    "req-00000002-0001",
			"X-Consumer-ID":   "cs-mobile-app",
			"Authorization":   "Bearer [REDACTED]",
			"X-Forwarded-For": "10.0.1.71",
			"User-Agent":      "Apiloom-iOS/3.2.1",
		},
		"response_headers": map[string]string{
			"Content-Type":           "application/json",
			"X-Request-ID":           "req-00000002-0001",
			"X-RateLimit-Limit":      "5000",
			"X-RateLimit-Remaining":  "4247",
			"X-RateLimit-Reset":      ts(now.Add(42 * time.Minute)),
			"X-Gateway-Latency-Ms":   "34.8",
			"X-Upstream-Latency-Ms":  "31.2",
		},
		"request_body": map[string]any{
			"product_id": "p-00042",
			"quantity":   2,
			"currency":   "USD",
			"shipping":   map[string]any{"method": "express", "address_id": "addr-0012"},
		},
		"response_body": map[string]any{
			"id":         "ord-20260322-0847",
			"status":     "confirmed",
			"total_usd":  79.98,
			"created_at": ts(now.Add(-4 * time.Minute)),
		},
		"blocks_executed": []map[string]any{
			{"name": "jwt-auth", "duration_ms": 0.8, "result": "pass"},
			{"name": "rate-limit-sliding-window", "duration_ms": 0.3, "result": "pass"},
			{"name": "request-body-validation", "duration_ms": 1.2, "result": "pass"},
			{"name": "transform-request", "duration_ms": 0.4, "result": "pass"},
		},
	}
}

func demoBillingUsage() map[string]any {
	return map[string]any{
		"current_period": map[string]any{
			"start":       "2026-03-01T00:00:00Z",
			"end":         "2026-03-31T23:59:59Z",
			"requests":    2_413_870,
			"tokens":      851_240,
			"cost_usd":    347.82,
			"request_cap": 5_000_000,
			"token_cap":   1_000_000,
		},
		"daily_breakdown": []map[string]any{
			{"date": "2026-03-21", "requests": 124500, "tokens": 42800, "cost_usd": 17.42},
			{"date": "2026-03-20", "requests": 118200, "tokens": 39100, "cost_usd": 16.28},
			{"date": "2026-03-19", "requests": 131800, "tokens": 45600, "cost_usd": 18.91},
			{"date": "2026-03-18", "requests": 109400, "tokens": 37200, "cost_usd": 15.12},
			{"date": "2026-03-17", "requests": 98700, "tokens": 33500, "cost_usd": 13.64},
			{"date": "2026-03-16", "requests": 72300, "tokens": 24100, "cost_usd": 9.87},
			{"date": "2026-03-15", "requests": 68100, "tokens": 22800, "cost_usd": 9.31},
		},
	}
}

func demoSLOs(now time.Time) []map[string]any {
	return []map[string]any{
		{
			"id": "slo-00000001", "name": "API Availability (All Routes)",
			"target_metric": "availability", "target_value": 99.95, "window": "30d",
			"node_id": "gw-1", "node_type": "gateway",
			"current_value": 99.97, "burn_rate": 0.6,
			"error_budget_total": 21.6, "error_budget_remaining": 15.2, "error_budget_percent": 70.4,
			"breached": false, "last_evaluated": ts(now.Add(-5 * time.Minute)),
		},
		{
			"id": "slo-00000002", "name": "Orders API P99 Latency",
			"target_metric": "latency_p99_ms", "target_value": 200.0, "window": "7d",
			"node_id": "rt-00000002", "node_type": "route",
			"current_value": 145.0, "burn_rate": 0.3,
			"error_budget_total": 10080.0, "error_budget_remaining": 8420.0, "error_budget_percent": 83.5,
			"breached": false, "last_evaluated": ts(now.Add(-5 * time.Minute)),
		},
		{
			"id": "slo-00000003", "name": "Search API P99 Latency",
			"target_metric": "latency_p99_ms", "target_value": 500.0, "window": "7d",
			"node_id": "rt-00000004", "node_type": "route",
			"current_value": 2810.0, "burn_rate": 14.2,
			"error_budget_total": 10080.0, "error_budget_remaining": -4200.0, "error_budget_percent": -41.7,
			"breached": true, "last_evaluated": ts(now.Add(-5 * time.Minute)),
		},
		{
			"id": "slo-00000004", "name": "Payments Error Rate",
			"target_metric": "error_rate", "target_value": 0.01, "window": "7d",
			"node_id": "rt-00000005", "node_type": "route",
			"current_value": 0.05, "burn_rate": 5.0,
			"error_budget_total": 1568.0, "error_budget_remaining": 210.0, "error_budget_percent": 13.4,
			"breached": false, "last_evaluated": ts(now.Add(-5 * time.Minute)),
		},
		{
			"id": "slo-00000005", "name": "AI Completions Availability",
			"target_metric": "availability", "target_value": 99.9, "window": "30d",
			"node_id": "rt-00000006", "node_type": "route",
			"current_value": 99.92, "burn_rate": 0.8,
			"error_budget_total": 43.2, "error_budget_remaining": 32.1, "error_budget_percent": 74.3,
			"breached": false, "last_evaluated": ts(now.Add(-5 * time.Minute)),
		},
	}
}
