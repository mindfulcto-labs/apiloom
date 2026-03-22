# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability in FlexGateway, please report it responsibly. We take security seriously and will respond promptly.

### How to Report

Send an email to **security@flexgateway.io** with:

- A description of the vulnerability
- Steps to reproduce the issue
- The potential impact
- Any suggested remediation

For sensitive reports, encrypt your email using our PGP key available at `https://flexgateway.io/.well-known/security/pgp`.

### Scope

**In scope:**

- FlexGateway data plane (gateway binary)
- FlexGateway control plane (API server)
- FlexGateway client portal
- FlexGateway CLI (fgctl)
- FlexGateway Kubernetes operator
- Official container images
- Authentication and authorization logic
- Data plane security blocks (OWASP, DLP, secret scanning)

**Out of scope:**

- Third-party dependencies (report upstream; let us know so we can track)
- Social engineering attacks against FlexGateway team members
- Denial of service attacks against production infrastructure
- Issues in software not maintained by the FlexGateway project

### Response Timeline

| Stage | Target |
|-------|--------|
| Acknowledgment | 24 hours |
| Initial triage | 72 hours |
| Status update | 7 days |
| Fix target | 90 days |

We may request additional information during triage. Complex issues may take longer than 90 days, and we will communicate revised timelines.

### Severity Classification

We use CVSS v3.1 to classify vulnerabilities:

- **Critical (9.0-10.0):** Patch release within 7 days
- **High (7.0-8.9):** Patch release within 30 days
- **Medium (4.0-6.9):** Fix in next scheduled release
- **Low (0.1-3.9):** Fix in next major release

### Safe Harbor

We support responsible security research. If you follow this policy:

- We will not pursue legal action against you for good-faith security research
- We will not report you to law enforcement for good-faith testing
- We consider your research an authorized activity under the Computer Fraud and Abuse Act (or equivalent local laws)

Good-faith research means:

- You do not access or modify data belonging to other users
- You make every effort to avoid service disruption
- You do not exploit the vulnerability beyond what is necessary to demonstrate it
- You report the vulnerability before disclosing it publicly

### Recognition

We maintain a security acknowledgments page for researchers who report valid vulnerabilities. Recognition includes:

- Credit in release notes for the fix
- Listing on our security acknowledgments page (with your permission)
- Optional CVE credit as discoverer

### Disclosure

We follow coordinated disclosure. After a fix is released:

1. We publish a security advisory with CVE identifier (when applicable)
2. The reporter may publish their findings
3. We credit the reporter in the advisory

We ask that reporters wait until a fix is available before public disclosure. If we have not addressed the issue within the response timeline, we will coordinate a disclosure date.

## Security Architecture

For details on FlexGateway's security architecture, see [ARCHITECTURE.md](./ARCHITECTURE.md).

The gateway implements defense-in-depth:

- OWASP API Security Top 10 checks at the data plane
- DLP and PII detection with configurable masking strategies
- Secret scanning with entropy analysis
- Immutable audit trail with hash chain integrity verification
- SCIM 2.0 provisioning with constant-time token comparison
- SSO via OIDC and SAML with live metadata validation
- IP allowlist with SSRF prevention (private range rejection)
