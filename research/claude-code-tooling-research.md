# Claude Code Tooling Research for Flex Gateway (Go API Gateway)

Research date: 2026-03-20
Purpose: Evaluate awesome-claude-code tools for adoption in a Go API gateway project.

---

## 1. cc-tools (Go Hooks) — github.com/joshsymonds/cc-tools

### What It Does
A Go binary that provides a rich statusline for Claude Code. It is NOT a hooks/quality framework despite the name — it is a single-purpose tool: displaying context-aware status information in your Claude Code terminal.

### Concrete Features
- **Statusline hook**: Shows model name, token usage with cost, git branch/status, k8s/AWS context
- **20-second cache** via `/dev/shm` for performance
- **MCP server management**: `cc-tools mcp enable/disable [server]` for selective context injection
- **Config management**: `cc-tools config set/list/reset` for workspace labels, cache settings

### Integration
Configures via `~/.claude/settings.json`:
```json
{
  "statusLine": {
    "type": "command",
    "command": "~/.claude/bin/cc-tools-statusline",
    "padding": 0
  }
}
```
Receives JSON on stdin (cwd, model info, token costs), outputs formatted status.

### Build System (Relevant as Go Reference)
- Uses `make build`, `make check`, `make test`
- golangci-lint config (`.golangci.yml`)
- Race detection in tests: `go test -race ./...`

### Verdict for Flex Gateway
- **ADOPT the build patterns**: Their Makefile + golangci-lint setup is a good reference for our Go project structure.
- **ADOPT the statusline** if we want token cost visibility during long development sessions.
- **SKIP as a development framework** — it does not provide quality hooks, pre-commit checks, or code standards enforcement.

---

## 2. Trail of Bits Security Skills — github.com/trailofbits/skills

### What It Does
35 security-focused Claude Code plugins, each packaged as a SKILL.md with specific instructions, allowed tools, and reference materials. These are not generic advice — they are structured audit workflows with decision trees, anti-rationalization rules, and report templates.

### Complete Plugin List (35 skills)
**Code Auditing (most relevant for us):**
- `static-analysis` — CodeQL, Semgrep, SARIF parsing toolkit
- `semgrep-rule-creator` — Author custom vulnerability detection rules
- `semgrep-rule-variant-creator` — Create variants of existing detection rules
- `variant-analysis` — Find similar vulns across codebases using pattern matching
- `differential-review` — Security-focused PR/commit/diff review with blast radius calculation
- `insecure-defaults` — Detect fail-open configs, hardcoded secrets, weak auth defaults
- `supply-chain-risk-auditor` — Evaluate dependency risk (single maintainer, unmaintained, CVEs)
- `fp-check` — Systematic false positive verification
- `audit-context-building` — Ultra-granular code analysis with function-level micro-analysis
- `entry-point-analyzer` — Identify state-changing functions for audit scoping
- `agentic-actions-auditor` — GitHub Actions workflow security (9 injection vectors documented)
- `spec-to-code-compliance` — Verify implementation matches specification

**Verification/Crypto:**
- `constant-time-analysis` — Detect compiler-induced timing side-channels
- `zeroize-audit` — Missing zeroization of secrets in C/C++/Rust
- `property-based-testing` — Multi-language property-based test guidance

**DevSecOps:**
- `sharp-edges` — Identify dangerous API patterns
- `second-opinion` — Get adversarial review of findings
- `testing-handbook-skills` — Testing methodology reference

**Other:** `building-secure-contracts` (blockchain), `yara-authoring`, `burpsuite-project-parser`, `firebase-apk-scanner`, `devcontainer-setup`, `gh-cli`, `git-cleanup`, `modern-python`, `workflow-skill-design`, `skill-improver`, `culture-index`, `let-fate-decide`, `debug-buttercup`, `claude-in-chrome-troubleshooting`, `seatbelt-sandboxer`, `ask-questions-if-underspecified`, `dwarf-expert`

### How Skills Work (Actual Structure)
Each skill is a SKILL.md with YAML frontmatter:
```yaml
---
name: insecure-defaults
description: "Detects fail-open insecure defaults..."
allowed-tools:
  - Read
  - Grep
  - Glob
  - Bash
---
```
Then a structured workflow: SEARCH -> VERIFY -> CONFIRM -> REPORT with specific regex patterns, decision criteria, and anti-rationalization tables ("'It's just a development default' -> If it reaches production code, it's a finding").

### What to Adopt for Flex Gateway

**ADOPT — High Priority:**
1. `insecure-defaults` — Critical for an API gateway. Detects hardcoded secrets, weak auth fallbacks, permissive CORS. The skill's workflow (search patterns -> trace code path -> confirm production impact -> report with evidence) is exactly what we need.
2. `differential-review` — Every PR gets security-focused review. Adapts depth to codebase size (SMALL/MEDIUM/LARGE). Risk-level triggers: auth, crypto, external calls, validation removal = HIGH.
3. `supply-chain-risk-auditor` — Evaluates every Go dependency for: single maintainer, unmaintained, low popularity, high-risk features (FFI, deserialization), past CVEs, missing security contact. Uses `gh` CLI for real data.
4. `static-analysis` — CodeQL + Semgrep for Go code scanning.
5. `audit-context-building` — Function-level micro-analysis for security-critical code paths (auth middleware, rate limiting, TLS termination).

**ADOPT — Medium Priority:**
6. `entry-point-analyzer` — Map all API gateway entry points (HTTP handlers, gRPC endpoints, admin API).
7. `semgrep-rule-creator` — Write custom rules for Go API gateway patterns (unsafe header forwarding, SSRF in proxy, path traversal in routing).
8. `agentic-actions-auditor` — If using GitHub Actions for CI/CD.

**SKIP:** Blockchain skills, YARA, Firebase, DWARF, Python-specific tools.

### Specific Configurations to Copy
The `insecure-defaults` skill's search patterns adapted for Go:
- Fallback secrets: `os.Getenv.*\|\|`, `viper.GetString.*default`
- Hardcoded creds: `password.*=.*"`, `apiKey.*=.*"`
- Weak defaults: `Debug.*=.*true`, `AllowAllOrigins`, `InsecureSkipVerify`

The `differential-review` anti-rationalization table should go into our CLAUDE.md:
- "Small PR, quick review" -> Heartbleed was 2 lines
- "Just a refactor" -> Refactors break invariants, analyze as HIGH until proven LOW

---

## 3. SuperClaude Framework — github.com/SuperClaude-Org/SuperClaude_Framework

### What It Does
A meta-programming framework that injects behavioral instructions into Claude Code through 16 cognitive personas, 7 methodologies, and 30 slash commands. Installed via pipx. Currently v4.2.0; v5.0 (TypeScript plugin) in development.

### 16 Cognitive Personas
1. PM Agent — continuous learning documentation
2. Deep Research Agent — autonomous web research
3. Security Engineer — vulnerability identification
4. Frontend Architect — UI/UX patterns
5. **Backend Engineer** — server-side architecture and optimization
6. **DevOps Specialist** — infrastructure and deployment
7. Data Scientist — analytics
8. **QA Engineer** — testing and quality assurance
9. Technical Writer — documentation
10. **Solutions Architect** — system design and integration
11. **Performance Engineer** — optimization and profiling
12. Accessibility Expert — inclusive design
13. **API Designer** — interface specification and versioning
14. **Database Architect** — data modeling
15. Cloud Engineer — multi-cloud strategy
16. ML Engineer — ML pipelines

### 7 Methodologies
1. Brainstorming Mode — clarifying questions
2. Business Panel Mode — multi-expert strategic analysis
3. Deep Research Mode — autonomous web investigation with quality scoring (0.0-1.0)
4. Orchestration Mode — multi-tool coordination
5. Token-Efficiency Mode — 30-50% context savings
6. Task Management Mode — systematic organization
7. Introspection Mode — meta-cognitive decision analysis

### Integration
- Reads PLANNING.md, TASK.md, KNOWLEDGE.md at session start
- 30 slash commands: `/sc:research`, `/sc:implement`, `/sc:test`, `/sc:brainstorm`
- Optional MCP servers: Tavily (search), Context7 (docs), Sequential-Thinking, Playwright

### Verdict for Flex Gateway
**ADOPT selectively:**
- The **API Designer persona** concept is useful — we should encode API gateway design principles (versioning, backward compat, rate limit headers) directly in our CLAUDE.md rather than installing the full framework.
- The **Backend Engineer + Performance Engineer + Security Engineer** persona trio maps well to gateway concerns.
- **Token-Efficiency Mode** concept is worth adopting — keep CLAUDE.md lean, use conditional loading.
- The **3-file context pattern** (PLANNING.md, TASK.md, KNOWLEDGE.md) is a good structure for tracking gateway development.

**SKIP the full framework** — it is heavyweight (pipx install, 16 personas). Instead, extract the relevant behavioral instructions and encode them directly in our project's CLAUDE.md and rules files. We do not need Frontend Architect, Accessibility Expert, ML Engineer, or Data Scientist personas for a Go API gateway.

### Specific Rules to Copy
From the API Designer persona concept, encode in CLAUDE.md:
- All API changes must be backward compatible or versioned
- Rate limit headers (X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset) on every response
- Error responses follow RFC 7807 Problem Details
- OpenAPI spec must be updated with every handler change

---

## 4. ContextKit — github.com/FlineDev/ContextKit

### What It Does
A Claude Code planning framework implementing a 4-phase development methodology with built-in quality agents. Originally Swift/iOS focused, but the planning system is language-agnostic. Note: ContextKit is deprecated in favor of PlanKit (plugin-based successor).

### 4-Phase Planning System
1. **Phase 1: Business Case** (`/ctxk:plan:1-spec`) — User stories, acceptance criteria, success metrics. No technical details. Explicit uncertainty marking (no AI guessing).
2. **Phase 2: Technical Architecture** (`/ctxk:plan:2-research-tech`) — Technology choices with rationale, platform-specific patterns, integration with existing project patterns.
3. **Phase 3: Implementation Tasks** (`/ctxk:plan:3-steps`) — File-by-file task list (S001-S999 numbering), parallel execution markers `[P]`, dependency chains, TDD task ordering.
4. **Phase 4: Development** (`/ctxk:impl:start-working`) — Execute within approved framework, quality agents run automatically.

Quick mode (`/ctxk:plan:quick`) for smaller tasks: single-file plan with interactive validation, scope boundaries, edge case identification.

### Quality Agents (Sub-agents that activate automatically)
- `build-project` — Execute builds, report results
- `run-test-suite` — Full test suite with structured failure reporting
- `run-specific-test` — Focused test execution
- `check-accessibility` — VoiceOver, contrast, keyboard nav (not relevant for API)
- `check-localization` — String catalog validation (not relevant)
- `check-error-handling` — Error patterns, typed errors, user-friendly messages
- `check-modern-code` — Replace outdated APIs, enforce modern patterns
- `check-code-debt` — Remove AI artifacts, consolidate patterns

### File Structure
```
Context/
├── Context.md              # Project config
├── Features/
│   ├── 001-UserAuth/       # Full feature (folder)
│   │   ├── Spec.md
│   │   ├── Tech.md
│   │   └── Steps.md
│   ├── 002-LoginButton.md  # Quick task (single file)
├── Ideas-Inbox.md          # User-editable
├── Ideas-Backlog.md        # AI-managed
├── Bugs-Inbox.md
└── Bugs-Backlog.md
```

### Verdict for Flex Gateway
**ADOPT the 4-phase planning pattern** — this is the most transferable concept. For each gateway feature (rate limiting, auth middleware, circuit breaking):
1. Spec: Define behavior, edge cases, success criteria
2. Tech: Choose Go packages, define interfaces, plan integration
3. Steps: File-by-file implementation plan with test-first ordering
4. Execute: Implement with quality checks

**ADOPT the quality agent concept** — create project-specific agents:
- `build-gateway` — `go build ./...` + `golangci-lint run`
- `run-tests` — `go test -race -cover ./...`
- `check-security` — Run insecure-defaults scan on changed files
- `check-api-compat` — Verify OpenAPI spec matches implementation

**ADOPT the S001-S999 task numbering** with `[P]` parallel markers — good for tracking gateway component development.

**SKIP**: The full ContextKit installation (deprecated, Swift-focused). The Ideas/Bugs inbox system adds overhead we do not need.

---

## 5. Pilot Shell (formerly Claude CodePro) — github.com/maxritter/claude-codepro

### What It Does
Commercial enhancement layer on top of Claude Code. Provides spec-driven development, mandatory TDD, persistent cross-session memory, quality automation, and a web-based console dashboard. Requires Claude subscription.

### TDD Enforcement
- Quality hooks run on every file edit: ruff (Python), ESLint (JS), gofmt + go vet (Go)
- `/spec` command replaces plan mode: Plan -> Approve -> Implement (RED/GREEN/REFACTOR) -> Verify -> Done
- Pre-commit hooks prevent staging without passing all quality gates
- Sub-agents: plan-reviewer validates completeness, unified-reviewer checks compliance + quality + goal alignment

### Cross-Session Memory
- Local database in `~/.pilot/` captures observations automatically
- Three categories: Decisions (architectural choices), Discoveries (bug patterns, codebase insights), Bugfixes (root causes and solutions)
- Observations load into Claude's context in subsequent sessions
- Console "Memories" view: browsable, searchable, filterable

### Other Features
- Model routing: Opus for planning, Sonnet for implementation (cost optimization)
- RTK proxy: 60-90% token savings through output compression
- 9 built-in workflow rules + 5 coding standards (Python, TypeScript, Go, Frontend, Backend)
- Language servers: basedpyright, vtsls, **gopls** (Go)
- Git worktree isolation for complex tasks
- Context optimization: conditional rule loading, progressive skill disclosure, lazy MCP tool loading

### Integration
- Install script: `curl -fsSL https://raw.githubusercontent.com/maxritter/pilot-shell/main/install.sh | bash`
- `/setup-rules` — auto-generates project rules from codebase analysis
- Extensions in `.claude/rules/`, `.claude/commands/`, `.claude/skills/`, `.claude/agents/`

### Verdict for Flex Gateway
**ADOPT concepts, SKIP the product** (commercial, adds dependency):

Key concepts to replicate ourselves:
1. **Memory system**: Create `MEMORY.md` in project with Decisions/Discoveries/Bugfixes sections. Update after each session. (We already have this in our global CLAUDE.md instructions.)
2. **Go quality hooks**: Add to `.claude/settings.json`:
   - Pre-commit: `go vet ./...`, `golangci-lint run`, `go test -race ./...`
   - On file save: `gofmt -w`
3. **Model routing concept**: Use Opus for architecture decisions, Sonnet for implementation. Encode in CLAUDE.md: "For architecture decisions or security-critical code, request Opus-level reasoning."
4. **Spec workflow**: Adopt Plan -> Approve -> Implement (TDD) -> Verify as our standard feature flow.
5. **gopls integration**: Ensure gopls is available for real-time Go diagnostics.

**SKIP**: The commercial product itself, RTK proxy, web console, license management.

---

## 6. cc-devops-skills — github.com/akin-ozer/cc-devops-skills

### What It Does
31 Claude Code skills covering IaC, CI/CD, containers, k8s, observability, and scripting. Each skill is a generator/validator pair that wraps real toolchains (not just advice).

### Complete Skill List (31 skills)

**Infrastructure as Code (6):**
- `terraform-generator` / `terraform-validator` (fmt -> tflint -> validate -> Checkov -> plan)
- `ansible-generator` / `ansible-validator`
- `terragrunt-generator` / `terragrunt-validator`

**CI/CD Pipelines (8):**
- `github-actions-generator` / `github-actions-validator` (actionlint + act)
- `gitlab-ci-generator` / `gitlab-ci-validator`
- `azure-pipelines-generator` / `azure-pipelines-validator`
- `jenkinsfile-generator` / `jenkinsfile-validator`

**Containers & Kubernetes (7):**
- `dockerfile-generator` / `dockerfile-validator` (hadolint + security)
- `helm-generator` / `helm-validator` (lint -> template -> kubeconform -> dry-run)
- `k8s-yaml-generator` / `k8s-yaml-validator` (CRD detection -> kubeconform -> kubectl dry-run)
- `k8s-debug` — runtime cluster troubleshooting

**Observability (6):**
- `promql-generator` / `promql-validator`
- `logql-generator`
- `loki-config-generator`
- `fluentbit-generator` / `fluentbit-validator`

**Scripting & Build (4):**
- `bash-script-generator` / `bash-script-validator` (ShellCheck)
- `makefile-generator` / `makefile-validator`

### Integration
Install via plugin marketplace: `/plugin marketplace add akin-ozer/cc-devops-skills`
Also available as GitHub Actions wrapper replacing `anthropics/claude-code-action@v1`.

### Verdict for Flex Gateway

**ADOPT — High Priority:**
1. `dockerfile-generator` + `dockerfile-validator` — Multi-stage Go builds, distroless base images, hadolint linting
2. `helm-generator` + `helm-validator` — Gateway Helm chart with proper values, templates, kubeconform validation
3. `k8s-yaml-generator` + `k8s-yaml-validator` — Gateway deployment manifests, services, HPA, PDB
4. `github-actions-generator` + `github-actions-validator` — CI/CD pipeline with actionlint validation
5. `promql-generator` — Gateway metrics queries (request rate, latency percentiles, error rates, circuit breaker state)
6. `makefile-generator` — Standardized build targets for Go project

**ADOPT — Medium Priority:**
7. `terraform-generator` + `terraform-validator` — If deploying gateway infrastructure
8. `k8s-debug` — For troubleshooting gateway pod issues
9. `bash-script-generator` — For deployment/migration scripts

**SKIP:** Ansible, Terragrunt, Azure Pipelines, GitLab CI, Jenkins, Loki config, FluentBit (can add later if needed).

---

## 7. Anthropic Cookbook — Context Engineering Techniques

### What It Does
Official Anthropic documentation on prompt caching and context optimization. Not a Claude Code tool — these are API-level techniques that inform how we structure our CLAUDE.md and rules files.

### Key Techniques

**Prompt Caching:**
- First call: cache write (1.25x base price)
- Subsequent calls: cache read (0.1x base price = 90% savings)
- Minimum cacheable: 1,024 tokens (Sonnet), 4,096 tokens (Opus/Haiku)
- TTL: 5 minutes (refreshed on each hit)
- Up to 4 explicit cache breakpoints per request

**Multi-Turn Pattern:**
- Turn 1: System + User:A cached (write)
- Turn 2: System + User:A from cache; new content written
- Turn 3+: Nearly 100% cache hits on prior context

**Benchmarks:**
- No caching: 4.89s for 187k tokens
- Cache hit: 1.48s (3.3x faster, 90% cost reduction)

### Verdict for Flex Gateway
**ADOPT these principles in our CLAUDE.md structure:**

1. **Front-load stable context**: Put project rules, architecture decisions, and coding standards at the top of CLAUDE.md. These rarely change and will cache effectively.
2. **Keep CLAUDE.md under 4,096 tokens** for the stable section — ensures it caches on Opus.
3. **Separate volatile context**: Session-specific tasks, current sprint goals go in separate files (TASK.md, MEMORY.md) loaded conditionally.
4. **Rules files over CLAUDE.md**: Use `.claude/rules/*.md` for domain-specific rules (security, API design, Go standards). These load conditionally based on file patterns, reducing base context size.
5. **Avoid redundancy**: Every duplicated instruction wastes cache space and tokens.

---

## 8. Compound Engineering Plugin — github.com/everyinc/compound-engineering-plugin

### What It Does
A Claude Code plugin implementing an iterative development cycle where each iteration builds institutional knowledge. The core idea: each unit of engineering work should make subsequent work easier, not harder.

### The Compound Cycle
1. `/ce:ideate` — Initial idea exploration
2. `/ce:brainstorm` — Structured ideation with clarifying questions
3. `/ce:plan` — Detailed execution plan
4. `/ce:work` — Implementation (only 20% of time)
5. `/ce:review` — Multi-agent code assessment
6. `/ce:compound` — Document learnings for future work

The 80/20 split: 80% planning and review, 20% execution. "Brainstorms sharpen plans, plans inform future plans, reviews catch more issues, patterns get documented."

### Integration
Plugin marketplace: `/plugin marketplace add EveryInc/compound-engineering-plugin`
Skills in `~/.claude/skills/`, commands in `~/.claude/commands/`.
Cross-tool sync: works with OpenCode, Codex, Cursor, Windsurf, and others.

### Verdict for Flex Gateway
**ADOPT the compound learning concept**, but implement it ourselves rather than installing the plugin:

1. **DECISIONS.md**: After every architectural decision, document: what was decided, alternatives considered, why this choice, when to revisit. This becomes institutional memory.
2. **PATTERNS.md**: After every bug fix or code review finding, extract the pattern: what went wrong, how to detect it, how to prevent it. Feed these back into our rules files.
3. **Post-implementation review**: After completing each gateway component, spend 10 minutes documenting: what worked, what was harder than expected, what we would do differently.
4. **Rules evolution**: Our `.claude/rules/` files should grow organically from discoveries, not be written upfront. Each bug becomes a rule. Each security finding becomes a check.

**SKIP the full plugin** — the 6-command workflow adds ceremony. The core insight (document learnings, feed them back) can be achieved with two files and a CLAUDE.md instruction.

---

## Summary: Adoption Plan for Flex Gateway

### Install These Tools
| Tool | Action | Reason |
|------|--------|--------|
| Trail of Bits `insecure-defaults` | Install plugin | API gateway security audit |
| Trail of Bits `differential-review` | Install plugin | Security-focused PR review |
| Trail of Bits `supply-chain-risk-auditor` | Install plugin | Go dependency risk assessment |
| Trail of Bits `static-analysis` | Install plugin | CodeQL + Semgrep for Go |
| cc-devops-skills `dockerfile-*` | Install plugin | Container build + validation |
| cc-devops-skills `helm-*` | Install plugin | K8s deployment charts |
| cc-devops-skills `k8s-yaml-*` | Install plugin | Manifest generation + validation |
| cc-devops-skills `github-actions-*` | Install plugin | CI/CD pipeline |
| cc-devops-skills `promql-generator` | Install plugin | Gateway monitoring queries |

### Encode in CLAUDE.md / Rules (No Install Needed)
| Concept | Source | What to Encode |
|---------|--------|----------------|
| 4-phase planning | ContextKit | Spec -> Tech -> Steps -> Implement for each feature |
| TDD enforcement | Pilot Shell | RED/GREEN/REFACTOR cycle, tests before implementation |
| Anti-rationalization rules | Trail of Bits | "Small PR" != "quick review", "Just a refactor" = HIGH risk |
| Go quality gates | cc-tools + Pilot Shell | golangci-lint, go vet, go test -race in pre-commit |
| API design standards | SuperClaude API Designer | RFC 7807 errors, rate limit headers, backward compat |
| Token efficiency | Anthropic Cookbook | Front-load stable context, separate volatile context |
| Compound learning | Compound Engineering | DECISIONS.md + PATTERNS.md, rules grow from discoveries |
| Cross-session memory | Pilot Shell | MEMORY.md with Decisions/Discoveries/Bugfixes sections |
| Security personas | SuperClaude | Security Engineer + Backend Engineer behavioral instructions |
| Model routing | Pilot Shell | Opus for architecture, Sonnet for implementation |

### Skip Entirely
| Tool | Reason |
|------|--------|
| cc-tools (full install) | Only a statusline; not a dev framework |
| SuperClaude (full install) | Too heavyweight; 16 personas when we need 4-5 |
| ContextKit (full install) | Deprecated; Swift-focused; extract the planning pattern only |
| Pilot Shell (full install) | Commercial product; extract concepts instead |
| Compound Engineering (full install) | Plugin adds ceremony; the insight is simple enough to self-implement |
