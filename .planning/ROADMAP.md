# Roadmap — FlexGateway

## v0.1.0 — Gateway Core (COMPLETE)
## v0.2.0 — Unified Control Plane (COMPLETE)
## v0.3.0 — Client Portal & Billing (COMPLETE)
## v0.4.0 — Intelligence & Agents (COMPLETE)

## v0.5.0 — Ecosystem & Compliance (CURRENT)

### Phase 1: Security Hardening
**Goal:** OWASP, DLP, secret scanning, immutable audit log.
**Requirements:** SEC-1.1 through SEC-1.5
**Plans:** 3 plans

Plans:
- [ ] v05-01-01-PLAN.md — OWASP checks + DLP PII masking + secret scanning + security block
- [ ] v05-01-02-PLAN.md — Immutable audit log with cryptographic hash chain
- [ ] v05-01-03-PLAN.md — Vulnerability disclosure program + security status endpoint

### Phase 2: Compliance Framework
**Goal:** SOC 2, GDPR, compliance dashboard, encryption at rest.
**Requirements:** COM-2.1 through COM-2.5
**Plans:** 4/4 plans complete

Plans:
- [ ] v05-02-01-PLAN.md — SOC 2 controls + envelope encryption
- [ ] v05-02-02-PLAN.md — GDPR residency routing + right to erasure
- [ ] v05-02-03-PLAN.md — Compliance dashboard API + UI

### Phase 3: Enterprise Identity
**Goal:** SSO, SCIM, IP allowlisting, MFA.
**Requirements:** ENT-3.1 through ENT-3.4
**Plans:** 2 plans

Plans:
- [ ] v05-03-01-PLAN.md — OIDC/SAML SSO via Zitadel + config API
- [ ] v05-03-02-PLAN.md — SCIM provisioning + IP allowlisting + MFA enforcement

### Phase 4: Partner Portal & Marketplace
**Goal:** Partner onboarding, API listings, plugin marketplace, revenue sharing.
**Requirements:** MKT-4.1 through MKT-4.6
**Plans:** 3 plans

Plans:
- [ ] v05-04-01-PLAN.md — Partner registration + API product listings
- [ ] v05-04-02-PLAN.md — Plugin marketplace + sandbox security
- [ ] v05-04-03-PLAN.md — Revenue sharing engine + Stripe Connect + marketplace UI

### Phase 5: Scale & Launch
**Goal:** Multi-cluster, benchmarks, CNCF sandbox.
**Requirements:** SCL-5.1 through SCL-5.5
**Plans:** 3/3 plans complete

Plans:
- [ ] v05-05-01-PLAN.md — Multi-cluster federation + A2A protocol
- [ ] v05-05-02-PLAN.md — 100K+ RPS benchmark suite + published results
- [ ] v05-05-03-PLAN.md — CNCF sandbox application + final docs + launch blog
