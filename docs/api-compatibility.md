# API compatibility policy

## Scope and start of the baseline

The published `v0.1.0` tag establishes the initial public API baseline for
`github.com/gizzahub/gzh-cli-core`. Earlier pseudo-versions were development
snapshots outside this compatibility promise.

The module's `go 1.26` directive is the consumer minimum Go version. The
`toolchain` directive in `go.mod` selects the preferred compiler for development
and CI.

## Public packages

| Package | Compatibility surface |
| --- | --- |
| `cli` | Exported flag/configuration types, `Output`, root/version helpers, package output helpers, and their documented selector/flag behavior. The original `SetFormat` API routes `json`, `yaml`/`yml`, and `llm`; other selector values use the shipped text fallback. The v2 API uses `SetOptions` and rejects unsupported formats. |
| `config` | `DefaultEnvPrefix`, environment and config-directory helpers, `Loader` and its methods, `DefaultPaths`, and `Save`. |
| `errors` | The nine exported sentinel error identities plus exported wrapping, inspection, and validation helpers. |
| `logger` | `Level` constants, `Logger`, `SimpleLogger`, `NopLogger`, constructors, methods, and global helpers. |
| `testutil` | Exported temp, capture, environment, working-directory, and assertion helpers whose behavior is documented or tested. |
| `version` | Build variables, `Info`, its exported fields and JSON/YAML tags, its methods, `Get`, and `LdFlags`. |

The tagged source, GoDoc, and these package-level boundaries are authoritative;
this document intentionally does not duplicate every identifier.

## Compatibility rules

Although this is a `v0` module, this project keeps the stricter product policy:
breaking changes to the published `v0.1.0` baseline require a SemVer major
release and a migration note.

The following require compatibility review and, when breaking, a migration note:

- removing, renaming, or changing an exported name, type, signature, method
  set, constant, variable, or exported struct field;
- adding a method to `logger.Logger`, because external consumers can implement
  that interface;
- adding an exported struct field when it can break consumers that use unkeyed
  literals;
- changing `version.Info` JSON/YAML tags, sentinel error identities, or the
  documented wrapping behavior of exported error helpers;
- changing documented CLI flags/defaults, environment prefix/fallback behavior,
  or documented helper behavior; and
- removing a deprecated API.

Before the first tag there is no earlier released API to migrate from. Once a
tagged baseline exists, every breaking release note must show the prior use,
the replacement, and the migration steps.

## Exclusions

The following are not compatibility commitments unless a later public document
states otherwise:

- pre-tag pseudo-versions and unexported implementation details, including
  `cli.llmFormatter` and exact internal formatting structure;
- exact dependency versions, repository layout, Make targets, CI mechanics,
  and the preferred development/CI toolchain;
- undocumented logger timestamp/context iteration details; and
- `testutil.Capture*` panic or large-output behavior and `AssertNil` or
  `AssertNotNil` behavior for non-nil-able values.

## CLI output v2

For a product adopting the [CLI output contract](https://gitlab.polypia.net/definer/contracts/engineering-definer/-/blob/9b2abc0bc1328cd1693d1286ec952d7318633d16/docs/cli.md),
register each command with its own output policy. Use `DeclareTextOutput` for a
text-only command or a group that displays help. Use `DeclarePassthroughOutput`
when the handler forwards raw arguments to an external tool. Register
`AddGlobalV2Flags` on the root for diagnostics and send these messages to
`cmd.ErrOrStderr()`. Quiet mode preserves warnings and errors. Explicitly
initialize help and shell script generation with `DeclareCobraBuiltins(root)`
after all application commands. Cobra owns its private `__complete` and
`__completeNoDesc` shell protocol, which it creates only during execution.

For a single-document command, use one `OutputV2Flags` per command and call
`AddOutputV2Flags(cmd, &flags)`. In the handler, call `flags.Resolve()`, check
the error, and pass the options to
`NewOutput().SetWriter(cmd.OutOrStdout()).SetOptions(options).Print(data)`.
The handler selects summary fields when `options.Summary` is true. Preserve
status, errors and the path to detail. Keep every field if no projection exists.
Only commands with a row-limited summary should set `DefaultRows` to a positive
value before registration. Apply `options.MaxRows` to display only, after querying
and computing totals.

| Invocation | Result |
| --- | --- |
| `--json` or `-o json` | Full pretty JSON |
| `--json --compact` | Full compact JSON |
| `--json --summary` | Pretty summary JSON |
| `--llm` or `--json --summary --compact` | Compact summary JSON |

Explicit selections override `GZH_OUTPUT` (`text`, `json`, `yaml`, `llm`, or
empty for text). Without that setting, a nonempty `CODEX_THREAD_ID`,
`CLAUDECODE=1` or a recognized `AI_AGENT` selects the LLM preset. The normal
default is text. `--json --llm` selects full pretty JSON in either order.
Conflicting selections fail before the command's pre-run hooks or handler.

When migrating from `AddOutputFlags`, move file destinations from `-o PATH` to
a product-owned `--output-file PATH` and use `-o json` for the terminal format.
Replace the old `--format llm` with `--llm`. The v2 `--format` and `-f` aliases
accept the same formats as `--output`. Existing consumers can continue using
the original functions until they opt into v2.

In CI, run `ValidateOutputTree(root)` on the executable's actual constructor.
It checks every registered command including hidden children, the ownership
of reserved names and shorthands, and agreement with flag parsing. Test the
four JSON outputs and compare decoded data for each information level.
