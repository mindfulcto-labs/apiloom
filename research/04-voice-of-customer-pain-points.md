# FlexGateway: Voice-of-Customer Pain Points

*Generated: 2026-03-20*
*Source: Reddit, Hacker News, G2, Gartner, PeerSpot, GitHub Discussions, dev.to*

---

## Pain Point Summary by Platform

| Platform | Top Pain | Severity |
|----------|----------|----------|
| **Kong** | Open-source bait-and-switch; features removed & paywalled | Critical |
| **Apigee** | Absurd cost ($100K+/yr); resource-hungry; Google lock-in | Critical |
| **MuleSoft** | Worst DX in category; $80-250K/yr; proprietary everything | Critical |
| **AWS API GW** | Cost at scale; 29s timeout legacy; vendor lock-in; monolithic | High |
| **Azure APIM** | Hours to provision; slow first requests; ARM template hell | High |
| **Tyk** | Performance ceiling (4K rps); Redis hard dependency; docs gaps | Medium |
| **Gravitee** | Upgrade corruption; breaking changes in patches; small community | Medium |
| **KrakenD** | No management UI; no dev portal; no OpenTelemetry native | Medium-Low |

---

## 1. PRICING / COST

### Kong
- Enterprise starts **mid-five figures annually**, scales to six figures
- **$34.25 per 1M requests** (self-hosted) vs AWS at $1/M
- **$105/month per service** — "prohibitively expensive for microservices"
- Kong costs ~$3,622.50/month vs API7 Cloud ~$570/month for identical 10M workloads
- Per-service pricing **actively discourages microservices adoption**

### Apigee
- SaaS: ~**$100,000/year**; on-prem setup: **$40,000-$60,000**
- Minimum install: **10 VMs with 60 cores and 120 GB RAM**
- One bank replaced Apigee and got **5x throughput on 25% of the hardware**
- P99 latency: **~200ms** (Java message processor). Replacement: **~10ms**

### MuleSoft
- **$80,000-$250,000/year**
- HN: "expensive clunky and really a Java shell"
- "Classic case of over-promise and underdeliver"

### AWS API Gateway
- REST APIs: $3.50/M requests. User running 225M req/month on $20/month VPS: "would cost $750+"
- "Often the most expensive piece of AWS serverless infrastructure"
- Full execution logs **double your costs**

### Azure APIM
- Provisioning takes **hours**. Terraform: **3+ hours** exceeding timeout
- Premium: steep pricing with severe Basic/Dev limitations

---

## 2. COMPLEXITY / SETUP

### Kong
- Requires managing **PostgreSQL or Cassandra** + complex infra updates
- Custom plugins need Lua files on **every node in the cluster**
- "Documentation leads you around through various links... you get lost in the weeds"

### Apigee
- "Apigee Hybrid is very complex to set up"
- "Managing Apache Cassandra" is the hardest part
- **Proprietary config formats** resist automation and GitOps

### Tyk
- Requires **Redis AND MongoDB** plus 3 application processes
- "Redis and MongoDB both use lots of RAM, resource contention on CPU"
- If Redis fails, **"Gateway will go down — hard dependency"**

### Azure APIM
- Provisioning: **30-40 minutes minimum**, sometimes hours
- To disable public access: **three-step process** for a single setting

### AWS API Gateway
- **VTL mapping templates** and custom Lambda authorizers add "significant overhead"
- Acts as a **"centralized monolithic entry point"**

---

## 3. DOCUMENTATION

- **Kong:** "So confusing, no clear comparison OSS vs Paid." Recent redesign: navigation became **"a nightmare"**
- **Tyk:** "Gaps in docs." "Log output very terse, difficult to troubleshoot"
- **MuleSoft:** Documentation **"inadequate"**. "Miserable backward compatibility"
- **AWS:** "Documentation missing for many essential components." "Web console super buggy"
- **Gravitee:** "Search for troubleshooting isn't easy"

---

## 4. PERFORMANCE

- **Tyk:** Max **4,000 requests/second**. "Less suitable for high-traffic environments"
- **Apigee:** Java-based, P99 latency **~200ms**. "Lengthy deployment times"
- **AWS API GW:** 29s timeout (now extendable). Lambda cold starts: **3+ seconds**. WebSocket messages **"delayed, out of order, or missing"**
- **Azure APIM:** First request of day: **30+ seconds**. SNAT port exhaustion: **4-minute wait**

---

## 5. VENDOR LOCK-IN

- **Apigee:** GCP dependency. **No automated migration** from Edge to X. KVM values encrypted/unrecoverable. Portal must be manually recreated
- **AWS:** October 2025 outage demonstrated **"single point of failure"** risk
- **MuleSoft:** RAML instead of OpenAPI. Proprietary DataWeave. "Heavy reliance on expensive consultants"
- **Kong:** Charges **differently per geography** — two regions = pay twice

---

## 6. OPEN SOURCE BAIT-AND-SWITCH (Kong Primary Offender)

- SSO, GUI, analytics, OIDC, RBAC, secrets — all **paywalled**
- **Vitals deprecated and removed** in v3.5.0 — users forced to Konnect (paid SaaS)
- **Developer Portal removed** — must "contact Kong Support"
- GitHub user: **"becoming unclear, more unfriendly for OSS"**
- "One unmet security need pushes teams into expensive contracts"
- AI Rate Limiting (token-based) is **premium-only**

### Industry Trust Crisis
- **HashiCorp:** BSL license change → 40+ companies formed OpenTofu
- **Redis:** License change → Valkey fork (AWS, Google, Oracle)
- Community consensus: **Choose foundation-governed projects (Apache, CNCF)** to avoid rug-pulls

---

## 7. DEVELOPER EXPERIENCE

### MuleSoft (Worst DX)
- "Anypoint Studio IDE is horrible. Worst IDE experience. Obscene resources. Constant freezes."
- XML-based DSL + DataWeave with **no transferable skills**
- "Other languages treated as second-class citizens"

### Kong
- "Error messages often not sufficiently explicit"
- Requires Lua expertise; Go/JS/Python PDKs are wrappers, not native

### API Gateways Generally
- Observability requires **new infrastructure** (Prometheus, Grafana services)
- Recreating production observability in dev is **"an order of magnitude more complex"**
- Insufficient debugging: "request replays needed but most don't support it"

---

## 8. AI / MODERN FEATURES — The $1.6M Weekend Problem

- AI APIs exposed via MCP: **costs spiraled to $1.6M over a weekend** — agents behave unpredictably
- Traditional gateways lack: LLM guardrails, jailbreak detection, semantic caching, cost containment, behavioral governance
- AI capabilities are **"extensions, not core design"** — lacking deep observability for LLM workloads
- **31% of organizations use multiple API gateways** (fragmentation, no single tool covers all needs)

---

## 9. WHAT PEOPLE BUILD INSTEAD

- **Custom NGINX** — 225M req/month on $20/month VPS
- **Envoy-based custom gateways** — "not really as hard as it looks"
- **ALB replacing API Gateway** at scale due to cost
- **Backstage-based developer portal** (Traveloka) because native portals were inadequate
- **Edge workers** (Cloudflare Workers) as lighter-weight alternatives
- Kong users: "use so little of the features that we consider building our own"

---

## 10. THE "I JUST WANT X" SENTIMENT

| What Users Want | Current Reality |
|---|---|
| Transparent pricing | Sales calls, per-geography charges, surprise bills |
| No database dependency | Kong needs Postgres, Tyk needs Redis+Mongo, Gravitee needs Mongo+ES |
| Basic security without $50K+ | OIDC, RBAC, SSO are enterprise-paywalled |
| Deploy in minutes | Azure APIM: 30-40 minutes to provision |
| Good error messages | Kong: opaque. AWS: buggy console |
| One tool, not three | Gateway + portal + analytics = separate products |
| GitOps-native config | Proprietary UIs and formats |
| AI workloads natively | Token-based limiting, cost controls, multi-provider routing all missing |

---

## FlexGateway Positioning Against Pain Points

Every pain point above maps to a FlexGateway design decision:

| Pain Point | FlexGateway Answer |
|---|---|
| Expensive pricing | Apache 2.0, free core, transparent pricing |
| OSS bait-and-switch | CNCF governance, no feature gating of core |
| Complex setup | One binary + config, K8s-native, minutes not hours |
| Database dependency | Stateless data plane, DB is a swappable block |
| Vendor lock-in | Cloud/DB/framework agnostic, no lock-in anywhere |
| Bad DX | Go-native plugins, clear errors, GitOps-first |
| No AI support | AI-native from day one, token budgets, agent mesh |
| Fragmented tools | Complete OS — design through retire |
| Security paywalled | Auth, RBAC, mTLS in free core |
| Performance at scale | Netflix-grade, stateless, Go, millions of RPS |
