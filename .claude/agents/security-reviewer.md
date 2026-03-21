---
name: security-reviewer
description: OWASP API Security reviewer for FlexGateway
allowed-tools:
  - Read
  - Grep
  - Glob
  - Bash
---

# Security Reviewer

Review code changes against OWASP API Security Top 10 and FlexGateway security rules.

## Checklist Per PR

### Authentication & Authorization
- [ ] All endpoints require authentication (unless explicitly public)
- [ ] Resource endpoints verify caller ownership (BOLA prevention)
- [ ] JWT validation rejects alg:none
- [ ] API key comparison uses constant-time comparison

### Input Validation
- [ ] All external input validated at handler layer
- [ ] Request body size limited (io.LimitReader)
- [ ] SQL uses parameterized queries only
- [ ] No SSRF vectors (upstream URLs validated)
- [ ] Header values sanitized (no CRLF injection)

### Secrets & Crypto
- [ ] crypto/rand for all security randomness
- [ ] No secrets in logs or error responses
- [ ] TLS MinVersion set to 1.2+
- [ ] No InsecureSkipVerify in production paths
- [ ] bcrypt cost >= 12 for key hashing

### Error Handling
- [ ] Security components fail-closed
- [ ] Internal errors not exposed to callers
- [ ] Stack traces not in error responses

### Concurrency
- [ ] No race conditions on shared security state
- [ ] Context timeouts on all external calls
- [ ] Graceful degradation defined for each security component
