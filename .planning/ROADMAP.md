# Roadmap — FlexGateway

## Milestone: v0.1.0 — Gateway Core (COMPLETE)
All 8 phases complete. Shipped.

## Milestone: v0.2.0 — Unified Control Plane (COMPLETE)
All 6 phases complete. Shipped.

## Milestone: v0.3.0 — Client Portal & Billing (CURRENT)

### Phase 1: Full Client Portal
**Goal:** Organization/team management, API key permissions, webhook subscriptions, SDK generation, per-API guides.
**Requirements:** CP-1.1, CP-1.2, CP-1.3, CP-1.4, CP-1.5, CP-1.6
**Plans:** 4/4 plans complete

Plans:
- [ ] v03-01-01-PLAN.md — Org/team management + per-org branding (CP-1.1, CP-1.2)
- [ ] v03-01-02-PLAN.md — Restricted API key permissions backend (CP-1.3)
- [ ] v03-01-03-PLAN.md — Webhook subscription management UI (CP-1.4)
- [ ] v03-01-04-PLAN.md — SDK generation, getting started guides, scope selector UI (CP-1.3, CP-1.5, CP-1.6)

### Phase 2: OpenMeter Billing
**Goal:** Usage metering with OpenMeter, Stripe payment processing, subscription plans, billing dashboard.
**Requirements:** BIL-2.1, BIL-2.2, BIL-2.3, BIL-2.4, BIL-2.5, BIL-2.6, BIL-2.7
**Plans:** 4/4 plans complete

Plans:
- [ ] v03-02-01-PLAN.md — Durable outbox, usage event emission, gateway UsageBlock (BIL-2.1, BIL-2.2, BIL-2.3)
- [ ] v03-02-02-PLAN.md — Subscription plans and Stripe integration (BIL-2.4, BIL-2.5)
- [ ] v03-02-03-PLAN.md — OpenMeter drain worker and deployment config (BIL-2.1, BIL-2.3)
- [ ] v03-02-04-PLAN.md — Billing dashboard UI and budget alerts (BIL-2.6, BIL-2.7)

### Phase 3: Advanced Self-Service
**Goal:** API onboarding wizard, bulk import (Postman/Kong), environment management, API versioning, canary deploys.
**Requirements:** SS-3.1, SS-3.2, SS-3.3, SS-3.4, SS-3.5
**Plans:** 4/4 plans complete

Plans:
- [x] v03-03-01-PLAN.md — API onboarding wizard: import preview/apply endpoints + portal wizard UI (SS-3.1)
- [ ] v03-03-02-PLAN.md — Environment management: domain model, store, endpoints, portal UI (SS-3.3)
- [ ] v03-03-03-PLAN.md — Postman/Kong parsers + fgctl import subcommands (SS-3.2)
- [ ] v03-03-04-PLAN.md — API versioning with diff/migration notes + canary routing (SS-3.4, SS-3.5)

### Phase 4: GitOps & Declarative
**Goal:** fgctl plan, GitOps workflow, K8s CRDs, drift detection, Terraform provider.
**Requirements:** GIT-4.1, GIT-4.2, GIT-4.3, GIT-4.4, GIT-4.5
**Plans:** 5/5 plans complete

Plans:
- [ ] v03-04-01-PLAN.md — fgctl plan (Terraform-style) + drift detection command (GIT-4.1, GIT-4.4)
- [ ] v03-04-02-PLAN.md — K8s CRDs for FlexRoute/FlexConsumer/FlexPlugin + Terraform provider scaffold (GIT-4.3, GIT-4.5)
- [ ] v03-04-03-PLAN.md — GitOps workflow guide, CRD reference, Terraform docs, CI/CD examples (GIT-4.2)

### Phase 5: Polish & Ship
**Goal:** Wire mock data to real APIs, integration testing, performance optimization.
**Requirements:** POL-5.1, POL-5.2, POL-5.3
**Plans:** 3 plans

Plans:
- [ ] v03-05-01-PLAN.md — Wire billing and webhook pages to real control plane API (POL-5.1)
- [ ] v03-05-02-PLAN.md — Playwright integration tests for portal-to-gateway flow (POL-5.2)
- [ ] v03-05-03-PLAN.md — Bundle analysis, dynamic imports, performance optimization (POL-5.3)
