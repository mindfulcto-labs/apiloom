# CLAUDE.md Best Practices Research for FlexGateway

**Date:** 2026-03-20
**Sources:** Official Anthropic docs (code.claude.com), Go project CLAUDE.md files (go-delve/delve, MadAppGang/dingo, open-ccmd Go guide, HackBrowserData), Claude Code best practices guide

---

## 1. Official Anthropic Guidance (Synthesized)

### File Locations & Precedence (highest to lowest)
1. **Managed policy** - `/Library/Application Support/ClaudeCode/CLAUDE.md` (org-wide, can't be excluded)
2. **Project** - `./CLAUDE.md` or `./.claude/CLAUDE.md` (shared via git)
3. **User** - `~/.claude/CLAUDE.md` (personal, all projects)

Parent directory CLAUDE.md files are loaded automatically. Child directory CLAUDE.md files load on demand when Claude reads files in those directories.

### Key Rules from Docs
- **Target under 200 lines** per CLAUDE.md file. Longer files reduce adherence.
- Use **markdown headers and bullets** for structure.
- Write instructions that are **concrete enough to verify** ("Use 2-space indentation" not "Format code properly").
- If two rules contradict, Claude may pick arbitrarily -- review periodically.
- Use `.claude/rules/` for modular, topic-specific instruction files.
- Rules support **path-specific scoping** via YAML frontmatter `paths:` field.
- Use `@path/to/import` syntax to import files into CLAUDE.md context.
- CLAUDE.md survives `/compact` -- it's re-read from disk after compaction.

### What to Include vs Exclude

| Include | Exclude |
|---------|---------|
| Bash commands Claude can't guess | Anything Claude can figure out by reading code |
| Code style rules that differ from defaults | Standard language conventions Claude already knows |
| Testing instructions and preferred test runners | Detailed API documentation (link instead) |
| Repository etiquette (branch naming, PR conventions) | Information that changes frequently |
| Architectural decisions specific to your project | Long explanations or tutorials |
| Developer environment quirks (required env vars) | File-by-file descriptions of the codebase |
| Common gotchas or non-obvious behaviors | Self-evident practices like "write clean code" |

### Settings (.claude/settings.json)

Key settings for a Go project:
- `permissions.allow` - Pre-approve safe commands (go test, golangci-lint, etc.)
- `permissions.deny` - Block sensitive files (.env, secrets)
- `hooks` - Lifecycle hooks for quality enforcement
- `env` - Environment variables for every session

### Hooks (for enforcement)

Unlike CLAUDE.md which is advisory, hooks are **deterministic** -- they guarantee the action happens.

Available hook events relevant for Go:
- **PreToolUse** (matcher: "Bash") - Validate commands before execution
- **PostToolUse** (matcher: "Write|Edit") - Run linters after file changes
- **Stop** - Enforce tests pass before completion
- **TaskCompleted** - Verify quality gates before marking tasks done
- **SessionStart** - Set up environment (GOPATH, etc.)

Hook output controls:
- Exit 0 = success (allow)
- Exit 2 = blocking error (deny/stop)
- JSON output for decisions: `permissionDecision: "allow|deny|ask"`

### .claude/rules/ Directory

For larger projects, split instructions into topic files:
```
.claude/rules/
  code-style.md      # Go formatting rules
  testing.md         # Testing conventions
  error-handling.md  # Error handling patterns
  api-design.md      # API conventions
```

Path-scoped rules only load when Claude works with matching files:
```yaml
---
paths:
  - "internal/gateway/**/*.go"
---
# Gateway-specific rules here
```

---

## 2. Patterns from Real Go Projects

### go-delve/delve (Best Example Found)

The Delve project has the most comprehensive Go CLAUDE.md. Key patterns:

1. **Project overview** - One paragraph explaining what the project is
2. **Build & test commands** - Exact bash commands, not descriptions
3. **TDD mandate** - Explicit "MANDATORY" flag with red-green-refactor cycle
4. **Architecture overview** - ASCII diagram of layers with one-line descriptions
5. **File organization** - Tree view of directory structure
6. **Development guidelines** - Specific rules (OS/arch separation, breakpoint types)
7. **Common pitfalls** - Numbered list of things that trip people up
8. **Commit message format** - Exact format with example
9. **Dependencies** - Key external deps with what they do

Notable: Delve uses "CRITICAL" and "MANDATORY" emphasis for rules that must not be ignored. The docs confirm this works -- "adding emphasis (e.g., 'IMPORTANT' or 'YOU MUST') improves adherence."

### MadAppGang/dingo

Focused on a single architectural principle enforced everywhere:
- **One core rule** stated as a quote: "Position information flows through the token system, NEVER through byte arithmetic."
- **Forbidden patterns** - Explicit list of what NOT to do
- **Required approaches** - What to do instead
- **Verification command** - grep command to validate compliance

Pattern: When a project has a single dominant architectural constraint, state it prominently and provide a verification command.

### open-ccmd Go Guide

General Go development methodology:
- **5-question framework** before coding (WHAT, WHERE, HOW, WHY, WHICH)
- **Interface-first development** - Define signatures before implementation
- **Bottom-up construction** - Write function, test it, must pass, next function
- **Red flags** - "Reading 10+ unrelated files = too broad search"

### HackBrowserData

Security-focused Go project:
- **Security notice** prominently placed
- **Cross-platform build commands** for CGO-dependent code
- **Code quality tools** specified: gofmt, golangci-lint

---

## 3. Synthesized Ideal Structure for FlexGateway

Based on all research, here is the recommended CLAUDE.md + configuration structure for a multi-component Go API gateway project.

### File Layout

```
flex-gateway/
├── CLAUDE.md                          # Main project instructions (<200 lines)
├── .claude/
│   ├── settings.json                  # Shared team settings (permissions, hooks)
│   ├── settings.local.json            # Personal overrides (gitignored)
│   ├── rules/
│   │   ├── go-standards.md           # Go coding standards
│   │   ├── error-handling.md         # Error handling patterns
│   │   ├── testing.md               # Testing requirements
│   │   ├── api-design.md            # API/protobuf conventions
│   │   └── gateway/                  # Path-scoped gateway rules
│   │       └── middleware.md         # Middleware development rules
│   ├── skills/
│   │   ├── add-middleware/SKILL.md   # How to add a new middleware
│   │   ├── add-plugin/SKILL.md      # How to add a new plugin
│   │   └── fix-issue/SKILL.md       # Issue fixing workflow
│   ├── agents/
│   │   └── security-reviewer.md     # Security review subagent
│   └── hooks/
│       ├── post-edit-lint.sh         # Run golangci-lint after edits
│       └── pre-stop-test.sh         # Verify tests pass before stopping
├── cmd/
│   ├── gateway/CLAUDE.md            # Gateway-specific instructions
│   ├── controlplane/CLAUDE.md       # Control plane specifics
│   └── fgctl/CLAUDE.md              # CLI specifics
└── internal/
    └── ontology/CLAUDE.md           # Knowledge graph specifics
```

### CLAUDE.md Sections (Recommended Order)

**Section 1: Project Identity** (~5 lines)
- What the project is in one sentence
- What it is NOT (prevent scope creep by Claude)
- Tech stack summary (Go, Lura, Postgres, gRPC)

**Section 2: Build & Test Commands** (~15 lines)
- Exact make/go commands for build, test, lint
- How to run specific test suites
- How to run the dev environment (docker-compose, etc.)
- "Prefer running single tests, not the whole test suite"

**Section 3: Architecture Overview** (~15 lines)
- ASCII diagram of major components
- One-line description of each component's responsibility
- Import from @docs/ARCHITECTURE.md for deeper detail

**Section 4: Code Standards** (~20 lines)
- Error handling pattern (wrap with %w, domain error types)
- Interface-first design (define interfaces in consumer package)
- Naming conventions that differ from Go defaults
- Import ordering
- "IMPORTANT: Run golangci-lint before considering any change complete"

**Section 5: Testing Requirements** (~10 lines)
- Table-driven tests required
- Test file naming (_test.go co-located)
- Integration tests in specific directory
- Race detection: "always run with -race"

**Section 6: Project Structure** (~10 lines)
- Key directories and what they contain
- Where new code should go (internal/ vs pkg/)
- Plugin interface location

**Section 7: Common Pitfalls** (~10 lines)
- Things Claude specifically gets wrong in this codebase
- Non-obvious dependencies
- "DO NOT" list for this project

**Section 8: Workflow** (~10 lines)
- Branch naming convention
- Commit message format with example
- PR conventions

**Total: ~95 lines** (well under 200 limit)

### settings.json

```json
{
  "$schema": "https://json.schemastore.org/claude-code-settings.json",
  "permissions": {
    "allow": [
      "Bash(go build ./...)",
      "Bash(go test *)",
      "Bash(go vet ./...)",
      "Bash(golangci-lint run *)",
      "Bash(make *)",
      "Bash(docker compose *)",
      "Bash(git *)"
    ],
    "deny": [
      "Read(.env)",
      "Read(.env.*)",
      "Read(./secrets/**)",
      "Read(**/*_secret*)",
      "Bash(go install *)"
    ]
  },
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "Write|Edit",
        "hooks": [
          {
            "type": "command",
            "command": "\"$CLAUDE_PROJECT_DIR\"/.claude/hooks/post-edit-lint.sh",
            "timeout": 30,
            "statusMessage": "Running golangci-lint..."
          }
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "\"$CLAUDE_PROJECT_DIR\"/.claude/hooks/pre-stop-test.sh",
            "timeout": 120,
            "statusMessage": "Verifying tests pass..."
          }
        ]
      }
    ]
  }
}
```

### Path-Scoped Rule Example: .claude/rules/gateway/middleware.md

```yaml
---
paths:
  - "internal/gateway/middleware/**/*.go"
  - "internal/gateway/pipeline/**/*.go"
---
# Middleware Development Rules

- Every middleware MUST implement the `Middleware` interface from `internal/gateway/middleware/middleware.go`
- Middleware MUST be stateless -- use the context for request-scoped data
- Middleware MUST propagate context cancellation
- Order matters: auth -> rate-limit -> transform -> proxy
- Always add middleware to the registry in `internal/gateway/middleware/registry.go`
- Write benchmark tests for any middleware in the hot path
```

### Hook: post-edit-lint.sh

```bash
#!/bin/bash
# Only lint Go files
INPUT=$(cat)
FILE=$(echo "$INPUT" | jq -r '.tool_input.file_path // .tool_input.file // ""')

if [[ "$FILE" == *.go ]]; then
  DIR=$(dirname "$FILE")
  cd "$CLAUDE_PROJECT_DIR"
  OUTPUT=$(golangci-lint run "$DIR/..." 2>&1)
  if [ $? -ne 0 ]; then
    echo "$OUTPUT" >&2
    jq -n '{systemMessage: "Lint errors found. Fix them before proceeding."}'
  fi
fi
exit 0
```

### Hook: pre-stop-test.sh

```bash
#!/bin/bash
cd "$CLAUDE_PROJECT_DIR"
if ! go build ./... 2>/dev/null; then
  jq -n '{decision: "block", reason: "Build fails. Fix compilation errors."}'
  exit 0
fi
if ! go vet ./... 2>/dev/null; then
  jq -n '{decision: "block", reason: "go vet found issues. Fix them."}'
  exit 0
fi
exit 0
```

---

## 4. Go-Specific Recommendations

### Error Handling
State your project's specific pattern. Claude knows Go error handling but needs to know YOUR conventions:
- Do you use sentinel errors, custom types, or both?
- Do you use `fmt.Errorf` with `%w` or a library like `pkg/errors`?
- What is your domain error type hierarchy?

### Interfaces
- State where interfaces live (consumer package vs provider)
- State whether you use small interfaces (1-2 methods) or larger ones
- Mention any interface patterns that are non-obvious

### Testing
- Specify table-driven test expectation
- Specify mock generation tool (mockgen, mockery, etc.)
- Specify integration test infrastructure (testcontainers, docker-compose)
- Always emphasize `-race` flag

### Multi-Component Projects
Use child CLAUDE.md files in each component directory:
- `cmd/gateway/CLAUDE.md` - Gateway-specific build and run commands
- `cmd/controlplane/CLAUDE.md` - Control plane API conventions
- `cmd/fgctl/CLAUDE.md` - CLI UX conventions (cobra patterns, output formatting)

These load on demand when Claude works in those directories, keeping the root CLAUDE.md small.

### Plugin Architecture
If the project has a plugin SDK, create a skill for it:
- `.claude/skills/add-plugin/SKILL.md` - Step-by-step workflow for adding a plugin
- Include the interface contract, registration pattern, and test template

---

## 5. Anti-Patterns to Avoid

1. **CLAUDE.md over 200 lines** - Claude starts ignoring rules. Split into .claude/rules/ files.
2. **Restating Go defaults** - Don't tell Claude to "use gofmt" or "handle errors" -- it already knows.
3. **Detailed API docs in CLAUDE.md** - Link to them with @docs/api.md instead.
4. **Vague rules** - "Write clean code" is useless. "Wrap errors with fmt.Errorf('component: %w', err)" is useful.
5. **File-by-file descriptions** - Claude can read the code. Describe architecture and patterns instead.
6. **Frequently changing info** - Don't put current sprint goals in CLAUDE.md. Use auto-memory or skills.
7. **No verification commands** - Every rule should have a way to check compliance (lint, test, grep).

---

## 6. Implementation Priority

For FlexGateway, implement in this order:

1. **CLAUDE.md** - Root file with project identity, build commands, architecture, code standards
2. **.claude/settings.json** - Permission allowlists and denylists
3. **.claude/rules/testing.md** - Testing standards (most impactful for code quality)
4. **.claude/rules/error-handling.md** - Error handling patterns
5. **PostToolUse hook** - golangci-lint after edits (catches issues immediately)
6. **Stop hook** - Build verification before completion
7. **Child CLAUDE.md files** - Per-component instructions as components are built
8. **Skills** - Plugin and middleware creation workflows
9. **Subagents** - Security reviewer for sensitive code paths
