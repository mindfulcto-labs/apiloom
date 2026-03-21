# Deep Social Platform Research: Real User Pain Points in API Management

**Research Date:** March 20, 2026
**Scope:** Twitter/X, Stack Overflow, LinkedIn, Dev.to/Medium/Hashnode, GitHub Issues, G2/TrustRadius/Gartner Peer Insights, YouTube, Discord/Slack/CNCF, Quora, Industry Analyst Reports
**Methodology:** Exhaustive keyword search across 10+ social/professional platforms beyond Reddit and HN, focused on unfiltered user complaints, migration stories, and feature gaps.

---

## Table of Contents

1. [Cost & Pricing Hell](#1-cost--pricing-hell)
2. [Complexity & Setup Nightmares](#2-complexity--setup-nightmares)
3. [Performance & Scalability Walls](#3-performance--scalability-walls)
4. [Vendor Lock-in Traps](#4-vendor-lock-in-traps)
5. [Feature Gating / OSS Betrayal](#5-feature-gating--oss-betrayal)
6. [Documentation & Support Failures](#6-documentation--support-failures)
7. [Developer Experience Disasters](#7-developer-experience-disasters)
8. [AI/Modern Protocol Gaps](#8-aimodern-protocol-gaps)
9. [Security & Compliance Gaps](#9-security--compliance-gaps)
10. [Reliability & Upgrade Horror](#10-reliability--upgrade-horror)
11. [Multi-tenancy & Isolation Failures](#11-multi-tenancy--isolation-failures)
12. [Governance & Lifecycle Gaps](#12-governance--lifecycle-gaps)
13. [Migration Stories](#13-migration-stories)
14. [DIY Gateway Stories](#14-diy-gateway-stories)
15. [Wish Lists & Future Predictions](#15-wish-lists--future-predictions)
16. [AI/Agent-Specific Pain Points](#16-aiagent-specific-pain-points)

---

## 1. Cost & Pricing Hell

### MuleSoft: The $188K-$610K Year-One Shock

**Source:** Integrate.io, DigitalAPI.ai, PeerSpot
**Platform:** Review sites, industry analysis

- A typical mid-market enterprise spends $188,000-$270,000 in year one on MuleSoft. Growth enterprises with 20-50 integrations reach $381,000-$610,000 in total year-one cost.
- Users rate MuleSoft pricing "an eight out of ten" on the costliness scale (PeerSpot).
- MuleSoft's pricing model is described as "very complicated" -- capacity-based subscription pricing without published public list prices, requiring direct sales negotiation.
- Contract traps: Multi-year commitments with escalation clauses, pressure to expand vCore counts during renewal, limited ability to scale down even when usage decreases. Some organizations pay for 12 vCores when they actively use 4 because the contract structure makes it cheaper to overpay than to renegotiate mid-term.
- **Exact user quote (PeerSpot):** "It was a nightmare for us to take down everything and change our infrastructure" -- referring to moving from CloudHub to Runtime Fabric.

**What they wished existed:** Transparent pricing, ability to scale down, no vendor lock-in on infrastructure choices.

### Kong: The Multi-Dimensional Billing Maze

**Source:** TrueFoundry, Gartner, G2, API7.ai
**Platform:** Blog analysis, analyst reports, review sites

- Kong Konnect (SaaS): ~$105/month per "Gateway Service" + ~$34.25 per 1 million API requests + ~$720/month base network infrastructure for dedicated instances.
- Kong Enterprise (self-hosted): Annual contracts frequently exceed $50,000 for mid-sized deployments.
- Pricing model spans multiple dimensions: Gateway Services, API Requests, Paid Plugins, Premium Plugins, API Analytics, and Zones -- making cost estimation nearly impossible.
- **Gartner 2025 MQ caution:** "Customers have expressed concerns about the relatively high cost of Kong's solution, as well as confusion about what counts as a service in its service-based pricing model. Customers have also mentioned that Kong charges separately for some features, such as plugins, portals and analytics."
- For AI teams: A single "Agent" workflow might trigger a chain of 20+ internal API calls, making request-based pricing economically devastating. Token-based usage (the actual unit of AI cost) is invisible to Kong's billing model.
- **Kong bundles expensive capabilities for SOAP, gRPC, and XML processing that AI teams never use** -- you pay for the "Universal" gateway even when you use a fraction.

**What they wished existed:** Token-based pricing for AI workloads, usage-based billing that aligns with actual value, transparent pricing without per-plugin charges.

### Apigee: Call-Volume Cost Escalation

**Source:** Solo.io, API7.ai, Gartner Peer Insights
**Platform:** Competitor analysis, review sites

- Apigee is "typically the most expensive due to its call-volume pricing model, and costs can escalate quickly, particularly with add-on features."
- Basic installations require at least 10 virtual machines with 60 cores and 120 GB of RAM. A large financial institution that replaced Apigee with Gloo used one quarter of that hardware to get five times more throughput.
- **Gartner Peer Insights complaint:** "The biggest issue is that it is expensive -- while the base API management pricing is not bad, specifically with the Advanced API Security if you have multiple environments with high traffic loads your costs can quickly exceed your initial expectations."

**What they wished existed:** Efficient resource usage, pricing that doesn't punish growth, infrastructure that runs on less hardware.

### AWS API Gateway: Sticker Shock at Scale

**Source:** PeerSpot, Medium, various blogs
**Platform:** Review sites, developer blogs

- Multiple users report AWS API Gateway being surprisingly expensive at scale: one developer found Lambda/API Gateway architecture resulted in "15% slower performance and eight times the cost" compared to Linux-based servers (Medium).
- PeerSpot reviewers: "At scale, it is expensive, and latency sometimes occurs."
- Lacks built-in developer portal -- you pay separately for that.

**What they wished existed:** Predictable pricing at scale, built-in developer portal, not needing 3+ AWS services to do basic API management.

### Azure API Management: $48 to $2,800 Monthly Range

**Source:** Review analysis, PeerSpot, Microsoft docs
**Platform:** Review sites

- Azure APIM costs ~$48/month for basic, up to $2,800/month for enterprise. Costs increase further as traffic grows.
- Less flexible for non-Azure environments.
- Market mindshare dropped from 19.3% to 15.0% in one year (PeerSpot, January 2026).

**What they wished existed:** Multi-cloud friendly pricing, not penalizing non-Azure workloads.

### The $82,314 Gemini API Key Theft (February 2026)

**Source:** The Register, Tom's Hardware, TechSpot, Boing Boing
**Platform:** Major tech news outlets

- A three-person Mexico-based startup's stolen Google Gemini API key racked up $82,314.44 in unauthorized charges in 48 hours. Normal monthly spend: $180. That's a 46,000% increase.
- The developer said he is "facing bankruptcy."
- Google declined to answer questions about whether it would force the developer to pay.
- Truffle Security researchers found 2,863 live Google API keys that now authenticate to Gemini, exposing thousands of organizations.
- **Developer outcry:** "Cloud providers should implement stronger safeguards against extreme billing anomalies" -- calling for automatic halt or verification once usage reaches abnormal thresholds.

**What they wished existed:** Spending caps, anomaly detection, billing circuit breakers, cost guardrails for AI API consumption.

---

## 2. Complexity & Setup Nightmares

### AWS API Gateway: Documentation Desert

**Source:** Medium (Upstate Interactive), PeerSpot
**Platform:** Developer blogs, review sites

- Described as "nightmare'ish" due to terrible documentation, lack of a robust feature set, and limited extensibility.
- "Documentation was poor at best and incomplete on average."
- Using AWS API Gateway requires "learning two template languages and integrating with at least one to three other AWS products like CloudTrail, Lambda, and CloudWatch."
- PeerSpot: "Users find it difficult to configure, requiring extensive knowledge of the Amazon ecosystem."

### Apigee: Not Cloud-Native

**Source:** Solo.io
**Platform:** Competitor analysis blog

- Designed for "static virtual machines and physical servers" -- struggles with ephemeral Kubernetes pods that frequently restart and change.
- Proprietary configuration formats and "clunky UIs force more silos."
- GitOps integration is difficult due to proprietary formats.
- Steep learning curve: "When first starting with Apigee, the learning curve was quite steep, especially for teams without prior experience with API gateways" (Gartner Peer Insights).
- Policy sprawl risk: "Given the amount of customization available, it can be easy to get lost setting up per-proxy rules."

### Kong: Lua Knowledge Tax

**Source:** TrueFoundry, Kong community
**Platform:** Blog analysis, GitHub

- "Most AI engineers and ML Ops teams live in Python. They do not know Lua." This creates hiring costs and slows iteration.
- go-pdk plugins broke with Kong 3.9.0 (GitHub #14260, 18 thumbs-up): "Kong 3.9.0 DBless returns errors on the root admin API endpoint."
- Custom plugins don't show in Kong Manager (GitHub #14567, 7 thumbs-up) -- a basic configuration visibility gap.

### WSO2: Not for Quick Results

**Source:** PeerSpot, Capterra
**Platform:** Review sites

- "WSO2 is not for companies who want quick results from start."
- "API publishing requires volume mounts and in a cloud deployment it may seem easier but gets real annoying if APIs have to be republished."
- "When only one instance is running and it goes down, restarting the gateway requires all APIs to be republished."

### Tyk: Cryptic Error Messages

**Source:** Capterra, GitHub
**Platform:** Review sites, GitHub Issues

- "Setup can be tricky when installing on Linux, and error messages displayed in logs when problems occur can be cryptic."
- "Full restoring process when switching from Multi Cloud to on-premise is not easy and is not tool-assisted by Tyk."
- "Plugin development part is not recommended."

---

## 3. Performance & Scalability Walls

### Apigee: 200ms P99 Latency

**Source:** Solo.io
**Platform:** Competitor analysis with benchmarks

- Apigee achieved P99 latency around 200ms due to its Java-based message processor and garbage collection pauses. Gloo achieved 10ms P99 even under complex configurations.
- That's a 20x latency difference.

### AWS API Gateway: The 29-Second Timeout Wall

**Source:** AWS docs, CloudThat, multiple blog posts
**Platform:** Official documentation, developer blogs

- The original 29-second hard timeout was a persistent frustration, especially for AI/LLM workloads. While AWS extended this in June 2024, the extension requires manual request and approval and comes with a trade-off: "raising the integration timeout to greater than 29 seconds for Regional REST APIs and private REST APIs might require a reduction in your account-level throttle quota limit."
- Generative AI workloads routinely exceed these limits.

### Azure APIM: SNAT Port Exhaustion

**Source:** Microsoft Learn
**Platform:** Official documentation

- "A rapid succession of client requests to APIs may exhaust SNAT ports if they aren't closed and recycled fast enough, preventing API Management from processing requests in a timely manner."
- The fix (Azure NAT Gateway on Premium tier) adds cost and complexity.

### Kong: DNS Timer Exhaustion

**Source:** Kong community, Medium, GitHub
**Platform:** Community forums, developer blogs

- In high traffic scenarios, Kong can quickly exhaust system timers, resulting in DNS resolution errors.
- Timeout in liveness/readiness probes leading to outage (GitHub #13680, 7 thumbs-up): "When Kong loses connectivity to the database, liveness/readiness probes time out, causing cascading outages."
- Restarted workers use stale config if database is unreachable (GitHub #14373).

### APISIX: Rate Limiting Broken with Redis

**Source:** GitHub #12592 (4 thumbs-up)
**Platform:** GitHub Issues

- "When we use limit-req plugin with policy:local it works as expected. BUT when we configure policy:redis or policy:redis-cluster the results are totally random and unexpected."

---

## 4. Vendor Lock-in Traps

### Apigee: Google Cloud Dependency

**Source:** Solo.io, Gartner
**Platform:** Competitor analysis, analyst reports

- Forces reliance on Google Cloud's management plane infrastructure, even for AWS, Azure, or on-premises deployments.
- "Designed for Google Cloud and shines brighter in cloud-based environments, with support for hybrid deployments mainly when the ecosystem already runs on GCP."
- Proprietary configuration formats make migration costly.

### AWS API Gateway: AWS-Only

**Source:** Gartner 2025 MQ, PeerSpot
**Platform:** Analyst reports, review sites

- **Gartner 2025 MQ caution:** "Customers with heterogeneous environments may prefer an alternative solution that supports API management across multiple cloud platforms."
- No multi-cloud support, tightly coupled with AWS services.
- PeerSpot: "Amazon API Gateway is not as complete as Apigee and needs to be improved by adding more features to become a more robust application."

### MuleSoft: The Salesforce Trap

**Source:** Integrate.io, DreamFactory
**Platform:** Industry analysis

- MuleSoft (via Salesforce) runs aggressive renewal processes with multi-year commitments, escalation clauses, and limited ability to scale down.
- Infrastructure decisions tied to CloudHub or Runtime Fabric -- switching between them is described as a "nightmare."

### Azure APIM: Azure-Centric

**Source:** Review analysis
**Platform:** Various

- Less flexible for non-Azure environments.
- Losing market mindshare as organizations seek multi-cloud solutions.

---

## 5. Feature Gating / OSS Betrayal

### Kong: "Is KONG Community Dead?"

**Source:** GitHub Issue #14833 (20 thumbs-up), Kong Nation forums, MoneyAssetLifestyle blog
**Platform:** GitHub, community forums, industry analysis

This is the single most upvoted open issue on Kong's repository. The community is in crisis:

- **GitHub #14833:** "I'm genuinely curious whether the open-source vision for Kong is effectively dead. The product has become great over time, and the community has played a significant role in making it stable and successful. Is it now moving toward a full closed-source direction?"
- Starting with version 3.10, Kong stopped publishing prebuilt Docker images for Kong OSS. Users must now build images from source.
- Free mode in Kong Gateway Enterprise since v3.10.0 is no longer supported.
- The announcement "lacked official communication, causing silent failures for teams expecting a routine upgrade."
- Kong's explanations about OSS, free, and enterprise editions are described as "clear as mud."
- Many organizations are now "considering or actively migrating away from Kong OSS to alternatives like Traefik, Apache APISIX, or Envoy."
- Tetrate stepped in to provide community-supported prebuilt Kong OSS Docker images.
- G2 reviews: "Some useful plugins are only available in the paid version" and "useful features are locked behind the enterprise paywall."

**What they wished existed:** A genuinely open-source API gateway that doesn't gradually lock features behind paywalls or abandon the community edition.

### Kong: Premium Plugin Paywall

**Source:** G2, Gartner, TrueFoundry
**Platform:** Review sites, analyst reports

- "AI Rate Limiting Advanced" plugin is enterprise-only. Basic rate limiting limits requests, not tokens -- useless for AI workloads.
- Advanced analytics, developer portals, and security features all require paid tiers.
- Gartner: "Customers may struggle to choose from its open-source, on-premises, SaaS and dedicated API gateway offerings."

### Tyk: Prometheus Metrics Feature Request Open Since 2019

**Source:** GitHub Issue #979 (10 thumbs-up, 14 comments)
**Platform:** GitHub Issues

- Feature request: "Expose prometheus metrics endpoint" -- open since 2019.
- Basic observability feature that should be table stakes, still not in the open-source version after 7 years.

### APISIX: OpenAPI Spec Support Still Missing

**Source:** GitHub Issue #9276 (3 thumbs-up)
**Platform:** GitHub Issues

- "API gateways are increasingly being used for complete API lifecycle management. A core part of this aspect is the support for specifications like the OpenAPI spec." Still open.

---

## 6. Documentation & Support Failures

### Systemic Industry Problem

**Source:** DEV Community (arbythecoder), Pronovix, Nordic APIs, SwytchCode
**Platform:** Developer blogs, industry analysis

- "60-80% of integration time is spent deciphering undocumented third-party connections, forcing developers into trial-and-error approaches."
- API docs treat services as existing in a vacuum, ignoring that modern applications require multiple integrated services.
- "People consuming APIs are lost and frustrated when navigating portals, with high need for support and walk-through."
- "Poorly performing portals lead to reduced API adoption, with developers abandoning integration efforts if the portal is difficult to navigate."

### Kong: Documentation Gaps

**Source:** G2, community forums
**Platform:** Review sites

- "Getting started can be rough, especially if you're new to API gateways, and the documentation sometimes leaves you hanging."
- "The Kong community is still evolving with little help available to discuss issues."
- "Responses to customer support enquiries and bug reporting can be slow."

### Apigee: TrustRadius Horror

**Source:** TrustRadius
**Platform:** Review site

- **Direct user quotes:**
  - "Apigee forgets (expires) passwords at random intervals without notice. Users report attempting to login and having their password be 'wrong' every few weeks or days, sometimes even three times in one day."
  - "Unruly, difficult to maintain, unable to test, difficult to troubleshoot and debug."
  - "Every ticket that requires Apigee work increases stress and anxiety."

### WSO2: Mixed Support Quality

**Source:** PeerSpot, G2
**Platform:** Review sites

- "Slow response times and difficulty accessing support without enterprise support."
- "The interface should be much more user-friendly and modern, and the documentation could be stronger."

### AWS API Gateway: Limited Support Channels

**Source:** PeerSpot
**Platform:** Review site

- "Limited support primarily offered via email, and inadequate documentation and videos for new features."
- "Users face challenges like high costs, complex configurations, limited support, and inadequate documentation."

### Azure APIM: Slow Initial Support

**Source:** PeerSpot, Gartner Peer Insights
**Platform:** Review sites

- "Customer service is reported as slow with underqualified initial support."

---

## 7. Developer Experience Disasters

### Postman: The Tool Everyone Loved (Then Didn't)

**Source:** Medium (multiple authors), DEV Community, Capterra
**Platform:** Developer blogs, review sites

- "Postman, once everyone's go-to for everything API-related, started to feel like an overstuffed suitcase for many users: heavy, sluggish, and expensive if you're working with a team."
- The free tier used to be generous but now restricts access to core features, forcing paid plans.
- Free plan caps API calls and mock server calls at 1,000 per month each.
- "Clunky automation, limited integration with CI/CD, and performance bottlenecks for large test suites."
- Capterra reviewer: "FRUSTRATING" -- stating they would never recommend creating an account to test something as simple as an API due to forced login requirements.
- "In 2026, the industry is moving away from Postman being the center of API testing."

### OpenAPI/Swagger: Specification Frustrations

**Source:** liblab, The New Stack, LinkedIn
**Platform:** Developer blogs, industry analysis

- Syntax and validation errors are a persistent nuisance, "especially in YAML or JSON, with errors like missing commas or off-track indents being easy to make but tricky to spot."
- API request bodies often lack essential details -- "empty objects masquerading as request bodies."
- Version transitions are challenging: "Swagger has certain limitations compared to OpenAPI 3, and as newer versions are released, transitioning becomes increasingly challenging."

### API Versioning: The Unsolved Problem

**Source:** Medium (techWithNeer), UC Today, multiple blogs
**Platform:** Developer blogs, industry analysis

- Described as "the API versioning nightmare that has haunted development teams for decades."
- 95% of IT leaders report integration challenges, citing API versioning, data mismatches, and silent failures as a growing operational risk.
- "One platform updates and the connector on the other side has not caught up, so the integration keeps running but no longer does what anyone thinks it does."
- "Every version needs its own controllers, DTOs, documentation, and tests -- supporting three versions requires triple the maintenance work."

### Kong: Consumer Conflict Errors at Scale

**Source:** Medium (Tanmay Batham), Kong community
**Platform:** Developer blogs

- "The Consumer Conflict error is one of the most frequent synchronization problems DevOps engineers face when operating Kong Ingress Controller at scale."
- "Even if two KongConsumers are defined in different namespaces, Kong still treats their usernames globally, seeing them as identical users."

---

## 8. AI/Modern Protocol Gaps

### The $1.6 Million Weekend: Why Traditional Gateways Fail for AI

**Source:** SD Times, TrueFoundry
**Platform:** Industry news, analysis

- An enterprise built an AI-powered contract review API costing $1.58 per document. When exposed via MCP for agentic consumption, a single agent hitting a timeout and retrying resulted in that document being processed 1,000 times over a weekend -- total cost: $1.6 million.
- "Traditional API gateways lack adequate governance mechanisms for autonomous agent behavior."
- "An AI gateway cannot see the LLM's intent or reasoning, can only observe token usage and tool calls, and cannot tell whether the current request is the 500th retry of a failed operation."
- "Each individual request appears valid, but the pattern remains invisible."
- Token-level limiting fails with agentic consumption: "A token rate limit measures throughput, not waste; a slow retry loop passes every rate limit while burning money for hours."

### MCP: A Security Nightmare

**Source:** Docker, Equixly, HackerNoon, Security Boulevard, Tyk blog
**Platform:** Security research, industry blogs

The MCP ecosystem has exploded in vulnerabilities:

- **CVE-2025-6514:** Critical vulnerability in mcp-remote affecting ~500,000 developers. First documented case of full system compromise through MCP infrastructure.
- **8,000+ publicly accessible MCP servers** discovered in February 2026, many with admin panels and debug endpoints exposed without authentication.
- **30 CVEs in 60 days** reported in MCP implementations in early 2026.
- Among 2,614 MCP implementations surveyed: 82% have file operations vulnerable to path traversal, 66% have code injection risk, 33%+ are susceptible to command injection.
- 5.5% of MCP servers exhibit tool poisoning vulnerabilities; 33% allow unrestricted network access.
- September 2025: Hackers created a backdoor in an npm package for Postmark email services used in AI automation pipelines, allowing compromised MCP servers to BCC every outgoing email to attackers.
- **Tyk blog (titled "Why MCP is a Nightmare"):** "MCP was supposed to be supported with a proper server-side component. But in the reference implementations? Nothing." Configuration demands "manual YAML editing and repository cloning, described as a usability hell-hole."

### LLM API Cost Spirals

**Source:** Various industry sources, OpenAI community
**Platform:** Developer communities, industry analysis

- LLM API costs are "one of the fastest-growing line items in enterprise technology budgets."
- A customer support agent handling 10,000 daily conversations generates over $7,500/month in API costs alone.
- Hidden costs from embeddings, retries, logging, and rate-limit management account for 20-40% of total LLM operational expenses on top of raw API fees.
- Users report "burning through $88 in under an hour with premium models."
- Replit's gross margins swung from 36% to negative 14% as their AI agent consumed more LLM resources than pricing covered.
- Intercom: A single company's AI bot bill can swing from $50 to $30,000/month.

### Kong's AI Tax

**Source:** TrueFoundry
**Platform:** Industry analysis

- Kong requires Lua expertise, but "most AI engineers and ML Ops teams live in Python."
- Kong's resource-heavy architecture wastes capacity for low-RPS, high-latency AI traffic patterns.
- "AI Rate Limiting Advanced" plugin is enterprise-only; basic rate limiting limits requests, not tokens.
- Kong bundles expensive legacy capabilities (SOAP, XML) that AI teams never use.

### AWS API Gateway: AI Timeout Crisis

**Source:** AWS documentation, multiple blog posts
**Platform:** Official docs, developer blogs

- The 29-second timeout was a blocker for generative AI use cases. Extended timeouts now available but require manual approval and quota trade-offs.
- "Applications involving Generative AI, large data processing, and other resource-intensive tasks" were the primary complainants.

---

## 9. Security & Compliance Gaps

### API Key Management: A Systemic Failure

**Source:** Truffle Security, The Register, Security Boulevard
**Platform:** Security research, tech news

- Security researchers found 11,908 live API keys, passwords, and credentials in the Common Crawl dataset, with 63% reused across multiple websites.
- One WalkScore API key appeared 57,029 times across 1,871 subdomains.
- 2,863 live Google API keys vulnerable to privilege escalation to Gemini access.
- The $82,314 Gemini key theft incident (February 2026) demonstrated that no major cloud provider implements automatic billing anomaly detection.
- Microsoft is actively advocating to "move away from API keys" entirely due to fundamental security weaknesses.

### Tyk: RFC Non-Compliance

**Source:** GitHub Issue #5909 (24 thumbs-up, most upvoted)
**Platform:** GitHub Issues

- "OAuth2 client_credentials authentication does not seem to be RFC6749 compliant" -- the most upvoted open issue on Tyk's repository. A fundamental security standard compliance failure.

### KrakenD: Unpatched Vulnerabilities

**Source:** GitHub Issue #996 (6 thumbs-up)
**Platform:** GitHub Issues

- High severity vulnerability in golang.org/x/oauth2/jws dependency. "Need upgrade to v0.27.0." Basic supply chain security hygiene issue.

### Kong: Security Misconfiguration Research

**Source:** Trend Micro
**Platform:** Security research

- Trend Micro published "Kong API Gateway Misconfigurations: An API Gateway Security Case Study" documenting common security misconfiguration patterns.

### Top API Security Incidents of 2025

**Source:** Equixly, Check Point
**Platform:** Security research

- 7 major API security issues identified in 2025, spanning authentication failures, injection attacks, and data exposure through misconfigured API gateways.

---

## 10. Reliability & Upgrade Horror

### Kong: Breaking Upgrades

**Source:** GitHub Issues, community forums
**Platform:** GitHub, community

- **Go-PDK plugins break with Kong 3.9.0** (GitHub #14260, 18 thumbs-up, 10 comments): A major upgrade that broke all Go-based plugins.
- Consumers automatically deleted during redeployment (GitHub #14378): "When we do the service deployment, the consumers are automatically deleting" -- data corruption during routine operations.
- Prometheus plugin errors after version bump (GitHub #14160, 2 thumbs-up, 14 comments): Metrics collection broke after upgrading to 3.7.1 / 3.9.0.
- Stale config after database reconnection (GitHub #14373): Workers use outdated configuration if database goes unreachable, creating silent routing failures.

### Kong OSS Docker Image Removal

**Source:** Community analysis, MoneyAssetLifestyle
**Platform:** Blog, community

- Starting with 3.10, prebuilt OSS Docker images no longer published. Teams that depended on routine `docker pull` for upgrades now face building, patching, and testing images independently.
- "Many organizations are delaying upgrades to avoid incidents, ironically increasing security exposure."

### Major Cloud API Gateway Outages in 2025

**Source:** StatusGator, Cloudflare blog, AWS
**Platform:** Status pages, post-mortems

- **Cloudflare (September 12, 2025):** Dashboard and API outage caused by a React useEffect hook bug that caused repeated unnecessary API calls during a single render.
- **AWS eu-north-1 (February 13, 2025):** Elevated error rates and increased latency across AWS services in the Stockholm region.
- **AWS us-east-1 (December 2025):** Root cause tied to elevated API error rates and latency within AWS API Gateway services.

### Gravitee: Unpredictable Latencies

**Source:** Gravitee blog, community forums, GitHub
**Platform:** Official blog, community

- A customer reported "strange and unpredictable latencies" resulting in HTTP 504 Gateway Timeout errors.
- Vert.x threads were blocked when logging of headers and payloads was enabled without log size limits.
- UI bug: API subscription plans can be removed through sharding tags even when no other plan exists, but the old plan remains invisibly active on the gateway.

### Envoy Gateway: Breaking Changes in 1.5 to 1.6

**Source:** Envoy Gateway release notes
**Platform:** Official documentation

- Documented breaking changes when upgrading from version 1.5 to 1.6, requiring manual migration steps.

---

## 11. Multi-tenancy & Isolation Failures

### The Noisy Neighbor Problem

**Source:** AWS Architecture Blog, SpectroCloud, Neon, Microsoft Learn
**Platform:** Official documentation, blog posts

- "In high traffic environments, the noisy neighbor problem for shared data planes may not be an acceptable tradeoff."
- Sharing an API key for all tenants in the same tier means "one tenant could potentially saturate the system with requests, leaving other tenants unable to interact."
- AWS: Implementing proper tenant isolation requires "at least one to three other AWS products" and complex usage plan configuration.
- Most API gateways don't provide native tenant-level rate limiting, QoS guarantees, or blast radius containment.

### Kong Multi-Tenancy: Complex Architecture Required

**Source:** Kong blog
**Platform:** Official documentation

- Kong's multi-tenancy guide acknowledges the complexity: requires careful architectural decisions between shared vs. dedicated data planes, with trade-offs in cost, isolation, and operational overhead.
- No native multi-tenant primitives -- requires manual architecture.

### Azure APIM: Tenant-Level Configuration

**Source:** Microsoft Learn
**Platform:** Official documentation

- Requires careful configuration to apply quotas and rate limits at the tenant level rather than globally.
- "While sharing an API key for all tenants in the same tier means fewer API keys to manage, it also makes the solution more susceptible to noisy neighbor effects."

---

## 12. Governance & Lifecycle Gaps

### Industry-Wide Governance Failure

**Source:** API7.ai, Gravitee, DigitalAPI.ai
**Platform:** Industry analysis

- "Manual governance does not scale -- teams frequently use ad hoc reviews, shared tribal knowledge, and wiki pages to enforce API standards, but gaps appear when the number of APIs rises to hundreds or thousands."
- 31% of organizations use multiple API gateways (20% use two, 11% use three or more), reflecting fragmented governance.
- Most API management platforms lack native approval workflows for security policy changes.

### API Deprecation: No Industry Standard

**Source:** OpenAI community, multiple blog posts
**Platform:** Developer communities, blogs

- Twitter's transition from API v1.1 to v2: "Many endpoints removed outright with no one-to-one replacements, leaving developers scrambling to re-engineer integrations. Some developers only discovered the change when production calls started failing."
- OpenAI deprecated the Assistants API (August 2025) with one year notice, but the API's pricing model was itself a pain: "Every single time a user sent a message, the API would re-process the entire conversation thread, including the full, unabridged text of any files uploaded."

### API Monetization: Broken Models

**Source:** Metronome, DigitalAPI.ai, Nordic APIs
**Platform:** Industry analysis

- "Traditional REST or event APIs operate on predictable cost-per-call patterns, but AI workloads scale non-linearly with model complexity and input variance, which breaks conventional monetization models."
- "Existing billing infrastructure wasn't designed for this level of precision or fluctuation."
- Revenue from API-as-product approaches dropped from 21% of respondents (2024) to 10% (2025), suggesting stagnation.
- Common implementation mistakes: "Manual onboarding, one-size-fits-all pricing, no usage visibility, and treating billing as an afterthought."

### APISIX: No Collision Detection

**Source:** GitHub Issue #8992 (2 thumbs-up)
**Platform:** GitHub Issues

- "As a user, I want APISIX to warn me if I have multiple routes that would match for the same URI" -- a basic governance/safety feature still missing.

---

## 13. Migration Stories

### Kubernetes Ingress to Gateway API (Mass Migration, 2025-2026)

**Source:** Safespring, Pulumi, Matt Gerega blog
**Platform:** Infrastructure blogs

- Ingress-nginx retiring in March 2026 is forcing the largest API gateway migration wave in years.
- Organizations migrating to Envoy Gateway, Cilium Gateway, and kgateway (formerly Gloo Gateway, donated to CNCF in early 2025).
- One engineer documented full migration from NGINX Ingress to Envoy Gateway with "all applications across clusters now running through Envoy Gateway."

### Azure Application Gateway V1 to V2 (Forced, April 2026)

**Source:** Microsoft Learn
**Platform:** Official documentation

- V1 fully retired April 28, 2026. All active V1 gateways will "no longer receive patches, support, or SLA coverage and will face service disruptions."

### Apigee Edge to Apigee X (Painful)

**Source:** NeoS Alpha, Google docs
**Platform:** Migration guides

- "Downtime during migration can be a nightmare for businesses relying on APIs for their critical operations and revenue systems."
- "Businesses are afraid to migrate to Apigee X due to the fear of losing data, system downtime, and reconfiguration challenges."
- "Apigee Edge accumulates many configurations over time, and manually transferring them to Apigee X is time-consuming and prone to errors."

### Kong OSS to Alternatives (Ongoing, 2025-2026)

**Source:** GitHub, community forums, MoneyAssetLifestyle
**Platform:** Community

- Multiple organizations migrating from Kong OSS to Traefik, Apache APISIX, or Envoy after Kong stopped publishing prebuilt OSS Docker images.
- Selection based on "specific needs for custom resource definitions, plugin flexibility, or performance requirements."

### Financial Institution: Apigee to Gloo

**Source:** Solo.io
**Platform:** Competitor analysis

- A major financial institution replaced Apigee with Gloo: "one quarter of that hardware to run Gloo and get five times more throughput."
- Latency improvement from ~200ms P99 to ~10ms P99.

---

## 14. DIY Gateway Stories

### Why Companies Build Their Own

**Source:** Nordic APIs, freeCodeCamp, Tyk blog
**Platform:** Industry analysis, developer blogs

**Key motivations:**

1. **Specialized requirements:** "If you have high traffic numbers or custom needs, it might be easier to build one." Custom service discovery, specific Windows-based environments, or unique routing needs.

2. **Cost avoidance:** Allegro (Poland's largest shopping platform, 6M+ active users) built their own because "no offerings existed that would operate in their preferred environment" and existing solutions "cost quite a chunk."

3. **Protocol/feature gaps:** Companies needing support for protocols or patterns not available in commercial gateways.

**Trade-offs acknowledged:**

- "Unless you have a staff of security experts on hand, building a secure API gateway will take much longer than building a proof of concept."
- "Building a test suite for rate limiting, token expiration logic, and scope assertion rules will take much longer and more expertise than you may wish to invest."

---

## 15. Wish Lists & Future Predictions

### What API Management Should Look Like in 2026-2027

**Source:** Nordic APIs, Kong blog, TrueFoundry, DigitalAPI.ai, API7.ai
**Platform:** Industry analysis, vendor blogs

**Core predictions and demands:**

1. **AI-native by default:** By 2026, 30%+ of API demand increase comes from AI tools using LLMs. APIs must be discoverable, governed, observable, and secure for non-human consumers at scale.

2. **MCP as standard integration:** APIs exposed as MCP servers for AI model discovery and invocation. "One-click" conversion from any API to agent-consumable format.

3. **Token-based billing:** Request-based pricing is dead for AI workloads. Token-based metering and billing with cost attribution per agent/workflow.

4. **Spending guardrails:** Automatic billing anomaly detection, spending caps, circuit breakers for runaway AI agent consumption.

5. **Multi-protocol as baseline:** REST, gRPC, GraphQL, WebSocket, AsyncAPI, SSE -- all native, not bolted on.

6. **Zero-trust and identity-aware:** Identity, scope, delegation, and auditing of agent-to-API privileges. Every request authenticated and authorized at the edge.

7. **GitOps-native:** Policies in Git, versioned and deployed automatically. "Gateways reloading rules instantly without handoffs or approvals."

8. **Real-time observability:** Live tracing, token-level cost tracking, agent behavior pattern detection, anomaly alerting.

9. **Simplified operations:** "Secure configuration and publishing of APIs in minutes without complex infrastructure overhead."

10. **Python-native customization:** For AI/ML teams, not Lua or Java.

11. **Native developer portal:** Not a separately billed add-on.

12. **Multi-cloud and hybrid-first:** Not locked to any single cloud provider.

---

## 16. AI/Agent-Specific Pain Points

### The Fundamental Gap

**Source:** SD Times, TrueFoundry, Tyk, various
**Platform:** Industry analysis

Traditional API gateways were designed for:
- Human-initiated, predictable request patterns
- Request-per-second rate limiting
- Simple request/response lifecycles
- Static routing rules

AI agent traffic is fundamentally different:
- Autonomous, unpredictable request patterns
- Token-based cost models with variable compute per request
- Multi-step agentic workflows with cascading API calls
- Need for intent/behavior observation, not just request counting

**Specific gaps identified:**

1. **No agent behavior detection:** Gateways can't distinguish between a legitimate retry and a runaway agent loop. "Each individual request appears valid, but the pattern remains invisible."

2. **No token-based rate limiting:** Rate limits measure requests/second, not tokens/second or cost/minute. Useless for LLM workloads.

3. **No cost attribution per workflow:** When an agent triggers 20+ internal API calls, there's no way to attribute cost back to the originating workflow or user.

4. **No semantic throttling:** Can't throttle based on the nature/intent of AI requests, only on volume.

5. **No PII detection for AI payloads:** Traditional DLP doesn't understand prompt injection, data exfiltration via prompts, or PII in LLM context windows.

6. **No model routing intelligence:** No ability to route requests to different models based on complexity, cost, or latency requirements.

7. **No fallback/failover across providers:** When one LLM provider has an outage, no automatic routing to alternatives (OpenAI -> Anthropic -> Gemini).

8. **No agentic session management:** AI agent "sessions" span multiple API calls over minutes/hours, unlike traditional stateless HTTP requests.

### Provider Reliability

**Source:** Maxim.ai
**Platform:** Industry analysis

- "In 2025 alone, every major LLM provider experienced at least one significant service disruption."
- Organizations face "different authentication mechanisms, incompatible API formats, varying rate limits, unpredictable outages, and pricing models that can differ by 10-20x between providers."

---

## Cross-Platform Signal Strength Summary

| Theme | Platforms with Strong Signal | Estimated Affected Users |
|-------|----------------------------|------------------------|
| Cost & Pricing Hell | G2, PeerSpot, Gartner, GitHub, Medium, The Register | Millions (every enterprise customer) |
| Complexity & Setup | PeerSpot, Stack Overflow, GitHub, Medium | Hundreds of thousands of developers |
| Performance & Scalability | GitHub, AWS docs, Solo.io benchmarks | High-traffic organizations |
| Vendor Lock-in | Gartner MQ, Solo.io, PeerSpot | Multi-cloud enterprises |
| OSS Betrayal (Kong) | GitHub (#1 issue), community forums, blogs | Thousands of Kong OSS users |
| Documentation Failures | DEV Community, PeerSpot, G2, Medium | Universal developer pain |
| Developer Experience | Medium, DEV Community, Capterra | Universal developer pain |
| AI/Agent Gaps | SD Times, TrueFoundry, Tyk, Docker | Rapidly growing AI adopters |
| Security Gaps | Truffle Security, Docker, Equixly, The Register | Everyone using API keys or MCP |
| Reliability/Upgrades | GitHub, AWS status, Cloudflare post-mortems | Production users |
| Multi-tenancy | AWS Architecture Blog, Microsoft Learn | SaaS platforms |
| Governance Gaps | API7.ai, Gravitee, industry analysis | Enterprise organizations |

---

## Key Takeaway: The Market is Wide Open

The API management industry is in a state of profound transition. Users across every platform -- from GitHub issues to Gartner analyst reviews -- are expressing the same core frustrations:

1. **Pricing models are broken** for the AI era (request-based billing when tokens are the actual unit of cost)
2. **Open source trust has been shattered** (Kong's OSS moves, feature paywalling across vendors)
3. **Traditional gateways can't handle AI agent traffic** (no behavior detection, no cost guardrails, no semantic throttling)
4. **Security is a catastrophe** in the MCP/agent ecosystem (30 CVEs in 60 days, 8,000+ exposed servers)
5. **Multi-cloud is table stakes** but most vendors are still single-cloud oriented
6. **Developer experience is an afterthought** (Lua for plugins, cryptic errors, bad docs)
7. **Governance doesn't scale** (manual processes, no approval workflows, no collision detection)

The developer who posted "Is KONG community dead?" with 20 thumbs-up is asking the question that represents millions of users wondering whether any existing API management vendor genuinely serves their interests. The answer, based on this research, is: not adequately. Not yet.

---

## Sources

### GitHub Issues
- [Kong #14833: Is KONG community dead?](https://github.com/Kong/kong/issues/14833)
- [Kong #14260: go-pdk plugins break Kong 3.9.0](https://github.com/Kong/kong/issues/14260)
- [Kong #14567: Custom plugins not showing in Kong Manager](https://github.com/Kong/kong/issues/14567)
- [Kong #13680: Timeout in liveness/readiness probes](https://github.com/Kong/kong/issues/13680)
- [Kong #14373: Stale config if database unreachable](https://github.com/Kong/kong/issues/14373)
- [Kong #14378: Consumers automatically deleting](https://github.com/Kong/kong/issues/14378)
- [Tyk #5909: OAuth2 not RFC6749 compliant](https://github.com/TykTechnologies/tyk/issues/5909)
- [Tyk #6540: GOAWAY not handled for gRPC](https://github.com/TykTechnologies/tyk/issues/6540)
- [Tyk #979: Prometheus metrics endpoint](https://github.com/TykTechnologies/tyk/issues/979)
- [APISIX #12592: Rate limiting broken with Redis](https://github.com/apache/apisix/issues/12592)
- [APISIX #9276: Better OpenAPI spec support](https://github.com/apache/apisix/issues/9276)
- [APISIX #8992: No route collision detection](https://github.com/apache/apisix/issues/8992)
- [KrakenD #996: High severity vulnerability](https://github.com/krakend/krakend-ce/issues/996)
- [KrakenD #982: Context canceled returns 500](https://github.com/krakend/krakend-ce/issues/982)

### Review Platforms
- [Kong Gateway G2 Reviews](https://www.g2.com/products/kong-gateway/reviews?qs=pros-and-cons)
- [Gartner Peer Insights: Kong Gateway](https://www.gartner.com/reviews/market/api-management/vendor/kong/product/kong-gateway)
- [Gartner Peer Insights: Apigee](https://www.gartner.com/reviews/market/api-management/vendor/google/product/apigee-api-management/likes-dislikes)
- [Gartner Peer Insights: Azure APIM](https://www.gartner.com/reviews/market/api-management/vendor/microsoft/product/microsoftazureapimanagement)
- [PeerSpot: MuleSoft Pricing](https://www.peerspot.com/questions/what-is-your-experience-regarding-pricing-and-costs-for-mule-anypoint-platform)
- [PeerSpot: Amazon API Gateway Pros and Cons](https://www.peerspot.com/products/amazon-api-gateway-pros-and-cons)
- [PeerSpot: Azure APIM Reviews](https://www.peerspot.com/products/microsoft-azure-api-management-reviews)
- [Tyk Reviews: Capterra](https://www.capterra.com/p/171495/Tyk/reviews/)
- [Tyk Reviews: Gartner Peer Insights](https://www.gartner.com/reviews/market/api-management/vendor/tyk-technologies/product/tyk)

### Industry Analysis
- [TrueFoundry: Kong Gateway Pricing for AI Teams](https://www.truefoundry.com/blog/kong-gateway-pricing-architecture-an-analysis-for-ai-teams-2026-edition)
- [Solo.io: Five Reasons to Avoid Apigee](https://www.solo.io/blog/avoid-apigee-api-gateway)
- [SD Times: The $1.6 Million Weekend](https://sdtimes.com/api/the-1-6-million-weekend-why-simple-api-gateways-fail-in-the-agentic-era/)
- [Integrate.io: MuleSoft Pricing](https://www.integrate.io/blog/mulesoft-cost/)
- [DigitalAPI.ai: MuleSoft Pricing Model](https://www.digitalapi.ai/blogs/mulesoft-pricing-model)
- [Kong OSS Docker Image Removal](https://moneyassetlifestyle.com/blog/kong-oss-kubernetes/)
- [DEV Community: Broken API Documentation](https://dev.to/arbythecoder/broken-api-documentation-why-developers-cant-integrate-successfully-1cg)
- [NeoS Alpha: API Trends 2026](https://neosalpha.com/top-api-trends-to-watch/)
- [API7.ai: API Management Trends 2025](https://api7.ai/blog/api-management-trends-you-cannot-ignore)

### Security Research
- [Docker: MCP Horror Stories](https://www.docker.com/blog/mcp-horror-stories-the-supply-chain-attack/)
- [Equixly: MCP Servers Security Nightmare](https://equixly.com/blog/2025/03/29/mcp-server-new-security-nightmare/)
- [8,000+ MCP Servers Exposed (Medium)](https://cikce.medium.com/8-000-mcp-servers-exposed-the-agentic-ai-security-crisis-of-2026-e8cb45f09115)
- [MCP Security 2026: 30 CVEs in 60 Days](https://www.heyuan110.com/posts/ai/2026-03-10-mcp-security-2026/)
- [Truffle Security: Google API Keys](https://trufflesecurity.com/blog/google-api-keys-werent-secrets-but-then-gemini-changed-the-rules)
- [The Register: $82K Gemini API Key Theft](https://www.theregister.com/2026/03/03/gemini_api_key_82314_dollar_charge/)
- [Tom's Hardware: Gemini API Key Theft Details](https://www.tomshardware.com/tech-industry/artificial-intelligence/gemini-api-key-thief-racks-up-usd82-314-in-charges-in-just-two-days-victim-facing-bankruptcy-affected-devs-call-for-basic-guardrails-against-catastrophic-usage-anomalies)
- [Trend Micro: Kong Security Misconfigurations](https://www.trendmicro.com/vinfo/us/security/news/virtualization-and-cloud/kong-api-gateway-misconfigurations-an-api-gateway-security-case-study)

### AI/Agent Specific
- [Tyk: Why MCP is a Nightmare](https://tyk.io/blog/why-mcp-is-a-nightmare/)
- [TrueFoundry: AI Governance Frameworks](https://www.truefoundry.com/blog/ai-governance-framework)
- [Maxim.ai: Top 5 LLM Gateways 2026](https://www.getmaxim.ai/articles/top-5-llm-gateways-in-2026-for-enterprise-grade-reliability-and-scale/)
- [TrueFoundry: Rate Limiting in AI Gateway](https://www.truefoundry.com/blog/rate-limiting-in-llm-gateway)
- [Metronome: AI API Monetization Challenges](https://metronome.com/blog/what-is-ai-api-monetization-challenges-opportunities)

### Analyst Reports
- [2025 Gartner Magic Quadrant for API Management](https://konghq.com/resources/reports/gartner-magic-quadrant-full-lifecycle-api-management)
- [Forrester Wave: API Management Software Q3 2024](https://www.forrester.com/report/the-forrester-wave-tm-api-management-software-q3-2024/RES181055)

### Outage/Reliability
- [Cloudflare September 12, 2025 Outage](https://blog.cloudflare.com/deep-dive-into-cloudflares-sept-12-dashboard-and-api-outage/)
- [AWS Outage History](https://statusgator.com/blog/aws-outage-history/)
- [Postman: 2025 State of the API Report](https://www.postman.com/state-of-api/2025/)
