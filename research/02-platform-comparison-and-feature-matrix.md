# FlexGateway: Complete Platform Comparison & Feature Matrix

*Generated: 2026-03-20*
*Platforms analyzed: Gravitee, Kong, Tyk, KrakenD, APISIX, Apigee, AWS API GW, Azure APIM, MuleSoft, Zuplo, Postman + K8s-native gateways + adjacent tools*

---

## Platform Summaries

### 1. Gravitee
- **Type:** Java-based, open core. Apache 2.0 (CE)
- **DB:** MongoDB + Elasticsearch
- **CE includes:** Gateway, Console, Developer Portal, 50+ policies, basic analytics
- **Paid:** Event-native (async APIs, MQTT, Kafka), AI Agent Management, monetization, 24/7 support
- **AI:** LLM Proxy, Agent Gateway (A2A), token tracking/rate limiting, MCP support, Agent Catalog
- **K8s:** Operator with CRDs, partial Gateway API conformance
- **Pricing:** From $1,250/mo (Comet) to $2,500/mo (Planet), Enterprise custom
- **Weaknesses:** Event features paywalled, Java = heavy memory, smaller community than Kong

### 2. Kong
- **Type:** OpenResty (NGINX+Lua), open core. Apache 2.0 (OSS)
- **DB:** PostgreSQL, Cassandra, MySQL, or DB-less
- **OSS includes:** Core proxy, basic auth, rate limiting, transforms, logging. NO GUI, portal, analytics
- **Paid:** Kong Manager GUI, Developer Portal, OIDC/RBAC, analytics, AI Gateway
- **AI:** Industry-leading — AI Proxy (20+ providers), Semantic Caching, Prompt Guard, MCP Gateway
- **K8s:** Kong Ingress Controller (mature), Gateway API support, Helm
- **Pricing:** Plus ~$105/mo per service + $30/M requests. Enterprise $50K+/yr
- **Weaknesses:** Expensive at scale, OSS has massive feature gap vs Enterprise, config propagation 5-10s delay

### 3. Tyk
- **Type:** Go-based, open core. MPL 2.0 (OSS)
- **DB:** Redis (required), MongoDB/PostgreSQL for Dashboard
- **OSS includes:** Full gateway ("batteries-included, no feature lockout"), all auth, rate limiting, GraphQL native
- **Paid:** Dashboard UI, Developer Portal (full CMS), analytics, monetization, multi-region
- **AI:** Limited — basic LLM proxy via plugins
- **K8s:** Tyk Operator with CRDs, Gateway API in progress, Helm
- **Pricing:** Core usage-based, Professional flat-rate, Enterprise custom. 48hr trial only
- **Weaknesses:** Redis dependency critical, smallest ecosystem, 48hr trial, AI story weak

### 4. KrakenD
- **Type:** Go, stateless, declarative. Apache 2.0 (CE)
- **DB:** NONE — single config file
- **CE includes:** Aggregation, transforms, JWT/OIDC/mTLS, basic rate limiting, circuit breaker, OTel, GraphQL, Kafka/NATS/SQS, basic AI Gateway, MCP Gateway
- **Paid:** Wildcard routes, URL rewrite, API keys, stateful rate limiting, gRPC server/client, WebSockets, SSE, full AI integrations, monetization
- **AI:** CE has basic AI gateway. EE has full LLM routing, budget control, governance, prompt templates
- **K8s:** Helm charts. NO operator, NO CRDs, NO Gateway API
- **Performance:** 70,000+ RPS, <50MB RAM — fastest gateway
- **Weaknesses:** No portal, no dashboard, no analytics, critical features paywalled (API keys, wildcards)

### 5. Apache APISIX
- **Type:** NGINX+Lua (OpenResty), Apache 2.0. **Everything free**
- **DB:** etcd
- **Free includes:** EVERYTHING — ~100 plugins, admin API + dashboard, all auth, service discovery, AI gateway, canary release
- **Commercial:** API7.ai sells support/managed service on top (does NOT restrict OSS features)
- **AI:** Strong and free — LLM Proxy (OpenAI, Claude, Gemini, Mistral), multi-LLM load balancing, token rate limiting, prompt guard
- **K8s:** APISIX Ingress Controller, CRDs, Gateway API support
- **Performance:** 18K QPS single-core, <0.2ms latency
- **Weaknesses:** etcd complexity, younger community, no developer portal, China-centric origins, no monetization

### 6. Google Apigee
- **Type:** Enterprise SaaS, proprietary. Acquired for $625M
- **Features:** Full lifecycle, developer portal (Drupal), native monetization, API Hub, Advanced API Security
- **AI:** Gemini Code Assist integration
- **Weaknesses:** GCP lock-in, expensive, legacy architecture, complex pricing, Drupal portal aging

### 7. AWS API Gateway
- **Type:** Fully managed serverless. AWS-only
- **Pricing:** REST $3.50/M, HTTP $1.00/M
- **Weaknesses:** No portal, no monetization, no analytics dashboard, 29s timeout, 10MB limit, 10K RPS throttle, AWS lock-in

### 8. Azure API Management
- **Type:** Managed PaaS + self-hosted gateway option
- **Features:** Developer portal (React), versioning, caching, GraphQL/WebSocket/gRPC, self-hosted gateway
- **Pricing:** $50/mo (Dev) to $2,700/mo (Premium)
- **Weaknesses:** Expensive, XML policies, scaling issues, cold starts on consumption tier

### 9. MuleSoft (Salesforce)
- **Type:** Enterprise integration + API management. Acquired for $6.5B
- **Features:** Full lifecycle, Anypoint Exchange, DataWeave, Flex Gateway (Envoy-based), 350+ connectors
- **Weaknesses:** Most expensive ($50K-$500K+/yr), steep learning curve, JVM overhead, Salesforce lock-in

### 10. Zuplo
- **Type:** Edge-deployed (Cloudflare Workers), TypeScript-native, GitOps-first
- **Features:** Auto-generated portal, Stripe monetization, per-branch environments
- **Pricing:** Free (100K/mo) to $25/mo to Enterprise $1,000+
- **Weaknesses:** New, TypeScript-only, limited protocols, Cloudflare dependency

---

## Internal vs External API Management Matrix

### Internal (Platform Engineering)

| Capability | Gravitee | Kong | Tyk | KrakenD | APISIX | Apigee | AWS | Azure | MuleSoft | Zuplo |
|---|---|---|---|---|---|---|---|---|---|---|
| Service mesh | No | Limited | No | No | No | No | No | No | Yes | No |
| Internal portal | CE | EE | Paid | No | No | Yes | No | Yes | Yes | Yes |
| mTLS | Yes | Yes | Yes | CE | Yes | Yes | No | Yes | Yes | Yes |
| Governance/linting | EE | EE | Paid | EE | Plugin | Yes | No | Yes | Yes | Limited |
| Service discovery | No | Yes | Limited | CE | Yes | No | AWS | Azure | Yes | No |
| Canary/traffic split | Limited | Yes | Limited | No | Yes | Limited | Canary | No | Yes | No |
| Contract testing | No | No | No | No | No | No | No | No | Yes | No |

### External (API as Product)

| Capability | Gravitee | Kong | Tyk | KrakenD | APISIX | Apigee | AWS | Azure | MuleSoft | Zuplo |
|---|---|---|---|---|---|---|---|---|---|---|
| Public portal | CE | EE | Paid | No | No | Yes | No | Yes | Yes | Yes |
| API key mgmt | Yes | Yes | Yes | EE | Yes | Yes | Yes | Yes | Yes | Yes |
| Monetization | EE | No | Paid | EE | No | Yes | No | Limited | Limited | Yes |
| Marketplace | EE | Limited | Paid | No | No | Yes | No | No | Yes | No |
| Consumer analytics | CE | EE | Paid | No | Plugin | Yes | CW | Yes | Yes | EE |
| Sandbox envs | No | No | Yes | No | No | Yes | Stage | Yes | Yes | Yes |
| SDK generation | No | No | No | No | No | No | Basic | No | No | No |

### Full Lifecycle

| Phase | Gravitee | Kong | Tyk | KrakenD | APISIX | Apigee | AWS | Azure | MuleSoft | Zuplo |
|---|---|---|---|---|---|---|---|---|---|---|
| Design | Limited | No | Import | No | No | Yes | No | Import | Yes | Yes |
| Mock | No | No | No | CE | No | No | No | Yes | Yes | No |
| Test | No | Insomnia | No | EE | No | No | No | No | Yes | No |
| Deploy (canary) | Limited | Yes | Limited | No | Yes | Limited | Stages | Limited | Yes | Git |
| Monitor | CE | EE | Paid | External | Plugin | Yes | CW | Yes | Yes | EE |
| Monetize | EE | No | Paid | EE | No | Yes | No | Limited | Limited | Yes |
| Deprecate/Retire | Manual | Manual | Yes | No | Manual | Yes | No | Yes | Yes | Manual |

---

## K8s-Native Gateways

| Gateway | Base | Gateway API | CRDs | Operator | Focus |
|---|---|---|---|---|---|
| Envoy Gateway | Envoy | Full | Yes | Yes | Pure infrastructure |
| Istio | Envoy | Full | Yes | Yes | Service mesh + gateway |
| Traefik | Custom Go | Yes | Yes | No | Auto-discovery, Let's Encrypt |
| Emissary | Envoy | Yes | Yes | No | API gateway (less active) |
| Gloo Edge | Envoy | Yes | Yes | Yes | Multi-platform, GraphQL federation |

---

## Postman (API Lifecycle, Not Gateway)

- 30M+ users, dominant API development platform
- Design, test, document, collaborate, monitor
- Postbot AI (test gen, docs, collection gen)
- Acquired Fern (Jan 2026) for SDK gen
- Public API Network = de facto marketplace
- Does NOT do: gateway, rate limiting, hosting, monetization
- Pricing: Free (1 user) → $9/user → $19/user → $49/user

---

## Adjacent Tools

| Category | Tool | Focus |
|---|---|---|
| API Design | SwaggerHub (SmartBear+Stoplight) | Visual design, governance, linting |
| API Docs | ReadMe, Bump.sh, Scalar | Developer portal, docs |
| SDK Gen | Speakeasy, Fern (Postman), Stainless | Auto-generate client SDKs |
| API Client | Hoppscotch, Bruno, Insomnia | OSS Postman alternatives |

---

## Strategic Gaps for FlexGateway

1. **No platform does everything well.** Apigee/MuleSoft comprehensive but expensive/complex. Kong/Tyk strong gateway, weak lifecycle. KrakenD/APISIX fast but gateway-only.

2. **Developer portal + monetization is still painful.** Only Apigee and Zuplo have decent built-in monetization.

3. **AI gateway is the new battleground.** Kong leads, APISIX is strong (and free), Gravitee catching up. None unified AI agent mgmt with traditional API mgmt.

4. **K8s Gateway API is the future.** Support still fragmented.

5. **Stateless + high performance is underserved for full APIM.** KrakenD proves 70K+ RPS possible, but no portal/analytics/monetization.

6. **OSS scope varies wildly.** APISIX gives everything free. Kong/KrakenD lock critical features.

7. **API lifecycle tooling fragmented.** Design (Stoplight) → Test (Postman) → Gateway (Kong) → Portal (ReadMe) → Monetize (Stripe) → SDK (Speakeasy) = 6+ vendors.

8. **Pricing universally criticized.** Per-request (Kong, Apigee) gets expensive. Fixed tiers (Azure) have sticker shock.
