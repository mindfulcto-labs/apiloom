# Requirements — FlexGateway v0.3.0 Client Portal & Billing

Source: PRD-PLATFORM.md

## Phase 1: Full Client Portal (Weeks 1-4)
- CP-1.1: Organization creation and team management in client portal [P0]
- CP-1.2: Per-org branding (logo, accent color) [P1]
- CP-1.3: API key permissions (restricted keys with granular scopes) [P0]
- CP-1.4: Webhook subscription management (register, view delivery logs, test) [P0]
- CP-1.5: SDK generation from OpenAPI specs [P1]
- CP-1.6: Getting started guides per API (auto-generated + custom) [P0]

## Phase 2: OpenMeter Billing (Weeks 3-6)
- BIL-2.1: OpenMeter deployment configuration [P0]
- BIL-2.2: Usage event emission from gateway (every API call → OpenMeter) [P0]
- BIL-2.3: Durable event outbox (Postgres WAL-backed, never lose events) [P0]
- BIL-2.4: Subscription plans (free/Pro/Business/Enterprise) [P0]
- BIL-2.5: Stripe integration for payment processing [P0]
- BIL-2.6: Billing dashboard in client portal [P0]
- BIL-2.7: Budget alerts (80%, 90%, 100%) [P1]

## Phase 3: Advanced Self-Service (Weeks 4-7)
- [x] SS-3.1: API onboarding wizard (OpenAPI → auto-configure) [P0]
- SS-3.2: Bulk import from Postman/Kong [P1]
- SS-3.3: Environment management (dev/staging/prod) [P0]
- SS-3.4: API versioning with migration guides [P1]
- SS-3.5: Canary deployments [P2]

## Phase 4: GitOps & Declarative (Weeks 5-8)
- GIT-4.1: fgctl plan (Terraform-style) [P0]
- GIT-4.2: GitOps workflow guide [P0]
- GIT-4.3: K8s CRDs for platform resources [P1]
- GIT-4.4: Drift detection [P1]
- GIT-4.5: Terraform provider [P1]

## Phase 5: Polish & Ship (Weeks 7-10)
- [x] POL-5.1: Wire portal mock data to real API calls [P0]
- POL-5.2: Integration testing [P0]
- POL-5.3: Performance optimization [P1]
