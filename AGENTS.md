# gzh-cli-core

## Development workflow

Agents follow `gzh-cli-devbox:AGENTS.md#development-workflow` for the shared
board, worktree lifecycle and verification rules. Use this repository's
`.ce/task-runtime.yaml` and keep cards and receipts in the DevBox.
For documentation edits, check the diff and relevant links or configuration.

- GitLab CI is not required to build, test, or contribute. GitHub Actions and
  server-side branch rules are separate and must still be respected where present.
- Preserve in-file locked regions. Do not change machine-global installed tools
  or unrelated repositories as part of this repository's workflow.

This file provides LLM-optimized guidance for Claude Code when working with this repository.

---

Use [the CI declaration](dva.yml) and `dva ci --list` to choose a gate.
Request `--json` only when full output is needed.
Follow `quality:verification-workflow` for evidence. The optional `dva ci context`
profile requires CE and checks resolved documentation references locally.

## Project Context

**Module**: `github.com/gizzahub/gzh-cli-core`
**Type**: Shared library for gzh-cli-* tools
**Consumer Go Version**: 1.26 (`go.mod` directive)
**Preferred Development / CI Toolchain**: see the `toolchain` directive in `go.mod`

### Purpose

Core library providing common utilities across all gzh-cli tools:
- Logger, TestUtil, Errors, Config, CLI, Version

---

## Package Overview

| Package | Purpose | Key Types |
|---------|---------|-----------|
| `logger` | Structured logging | `Logger`, `SimpleLogger`, `Level` |
| `testutil` | Test helpers | `TempDir`, `Assert*`, `Capture` |
| `errors` | Error handling | Sentinel errors, `Wrap*`, validation |
| `config` | Config loading | `Loader`, env helpers |
| `cli` | Cobra helpers | `OutputV2Flags`, `ValidateOutputTree`, `Output` |
| `version` | Version info | `Info`, `Get()` |

---

## Development Workflow

```bash
# Run all tests
go test ./...

# Run with coverage
go test ./... -cover

# Format code
go fmt ./...
```

---

## Important Rules

### Adding New Utilities

For new CLI consumers follow the [v2 registration and testing guide](docs/api-compatibility.md#cli-output-v2).
Keep the published v0.1.0 interfaces intact.

1. Keep packages focused - one concern per package
2. Write tests for all public functions
3. Use interfaces for testability
4. Document public APIs

### Dependencies

- Minimize external dependencies
- Only stdlib + yaml.v3 + cobra/pflag
- No CGO dependencies (cross-compile friendly)

### Commit Format

```
{type}({scope}): {description}
```

---

## Usage in Other Projects

```go
// go.mod
require github.com/gizzahub/gzh-cli-core v0.1.0

// Import packages as needed
import (
    "github.com/gizzahub/gzh-cli-core/logger"
    "github.com/gizzahub/gzh-cli-core/errors"
    "github.com/gizzahub/gzh-cli-core/config"
)
```

---

**Last Updated**: 2026-08-31
