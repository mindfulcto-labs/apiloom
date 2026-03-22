# Requirements — FlexGateway v0.5.0 Ecosystem & Compliance

Source: PRD-PLATFORM.md

## Phase 1: Security Hardening (Weeks 1-4)
- SEC-1.1: OWASP API Security Top 10 coverage (automated checks) [P0]
- SEC-1.2: DLP integration (Presidio PII detection, field-level masking) [P0]
- SEC-1.3: Secret scanning in config/logs [P0]
- SEC-1.4: Immutable audit log (append-only, cryptographically chained) [P0]
- SEC-1.5: Vulnerability disclosure program setup [P1]

## Phase 2: Compliance Framework (Weeks 3-6)
- COM-2.1: SOC 2 Type I controls and policies [P0]
- COM-2.2: GDPR data residency routing [P0]
- COM-2.3: GDPR right to erasure (ontology-powered cascade delete) [P0]
- COM-2.4: Compliance dashboard (control status, readiness scores) [P0]
- COM-2.5: Encryption at rest for secrets (envelope encryption) [P0]

## Phase 3: Enterprise Identity (Weeks 4-7)
- ENT-3.1: OIDC/SAML SSO for portal (via Zitadel) [P0]
- ENT-3.2: SCIM provisioning [P1]
- ENT-3.3: IP allowlisting per org [P0]
- ENT-3.4: MFA enforcement per org policy [P1]

## Phase 4: Partner Portal & Marketplace (Weeks 5-9)
- MKT-4.1: Partner registration and onboarding [P0]
- MKT-4.2: API product listing (partner publishes APIs) [P0]
- MKT-4.3: Plugin marketplace (browse, install, rate, purchase) [P0]
- MKT-4.4: Revenue sharing (85/15, 0% on first $100K lifetime) [P0]
- MKT-4.5: Stripe Connect for partner payouts [P1]
- MKT-4.6: Plugin security (gRPC-only marketplace, sandboxed) [P0]

## Phase 5: Scale & Launch (Weeks 7-12)
- SCL-5.1: Multi-cluster federation (control plane manages multiple data planes) [P1]
- SCL-5.2: A2A protocol support [P2]
- SCL-5.3: 100K+ RPS benchmark published [P0]
- SCL-5.4: CNCF sandbox application prepared [P0]
- SCL-5.5: Final documentation pass + launch blog update [P0]
