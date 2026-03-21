---
name: security-review
description: Security review workflow for FlexGateway code changes (adapted from Trail of Bits)
---

# Security Review

Run this review on all code changes touching auth, crypto, network, or data handling.

## Phase 1: Automated Pattern Search

Search for known-bad patterns in changed files:

```bash
# Insecure randomness
grep -rn "math/rand" --include="*.go" .

# Insecure comparison
grep -rn '== .*[Kk]ey\|== .*[Tt]oken\|== .*[Ss]ecret\|== .*[Pp]assword' --include="*.go" .

# SQL injection
grep -rn 'fmt.Sprintf.*SELECT\|fmt.Sprintf.*INSERT\|fmt.Sprintf.*UPDATE\|fmt.Sprintf.*DELETE' --include="*.go" .

# Insecure TLS
grep -rn 'InsecureSkipVerify.*true' --include="*.go" .

# Missing TLS version
grep -rn 'tls.Config{' --include="*.go" . | grep -v 'MinVersion'

# Unbounded reads
grep -rn 'io.ReadAll\|ioutil.ReadAll' --include="*.go" .

# Hardcoded secrets
grep -rn 'password.*=.*"\|secret.*=.*"\|apikey.*=.*"' --include="*.go" .
```

## Phase 2: Code Path Tracing

For each finding:
1. Trace the code path from entry point to the finding
2. Determine if the finding reaches production code
3. Check if there are mitigating controls upstream

## Phase 3: Risk Classification

| Finding | Risk | Action |
|---------|------|--------|
| math/rand in security context | CRITICAL | Fix immediately |
| SQL string interpolation | CRITICAL | Fix immediately |
| InsecureSkipVerify in production | CRITICAL | Fix immediately |
| Missing input validation on boundary | HIGH | Fix before merge |
| Unbounded io.ReadAll on untrusted input | HIGH | Wrap with LimitReader |
| Missing context timeout | MEDIUM | Fix in same PR |
| Missing error wrapping | LOW | Fix if touching file |

## Phase 4: Report

Output findings as:
```
[SEVERITY] file:line — Description
  Evidence: <code snippet>
  Fix: <recommended fix>
```

## Anti-Rationalization Rules
- "It's just for development" — If it can reach production, it's a finding
- "We'll fix it later" — Security debt compounds. Fix now.
- "The input is trusted" — Verify. Trace the input source.
- "It's behind authentication" — Authn != authz. Still validate.
