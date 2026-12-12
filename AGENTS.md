# Repository guidelines

[English](AGENTS.md) | [简体中文](AGENTS.zh-CN.md)

GoML is self-hosted and targets Go 1.26. This file is authoritative. The Chinese version is a reference translation.

Start with the affected package and its closest test. Follow the links below for the parts of the system you touch. For compiler bugs, find the first stage that produces the wrong result and fix it there. Use `stage2/bin/gomlc run-single --dump-go file.goml` to inspect output, or select an earlier stage such as `--dump-hir` or `--dump-anf`.

## Bootstrap and language evolution

**The pinned stage0 must build both `gomlc/` and `goml/`.** Tests and fixtures can exercise a new capability immediately. Wait for release and stage0 advancement before using new syntax, types, traits, builtins or library APIs in self-hosted production code.

- For incompatible syntax, ship support for both forms, advance stage0, migrate consumers, then remove the old form in a later release. Keep the compiler CLI, driver protocol and other bootstrap interfaces compatible with the previous stage0 for at least one release.
- Ship new standard-library APIs with source catalog and packaging support, dependency selection, navigation, docs and external tests. Keep compiler fallbacks until self-hosted consumers can migrate.
- Artifact formats may break compatibility only if each clean bootstrap stage reads its own outputs. Rebuild affected artifacts and the compiler world when formats or builtin/prelude contracts change.

## Where to make changes

| Area | Decisions and boundaries |
| --- | --- |
| [Compiler](gomlc/README.md) | `hir/` resolves names. `checker/` owns type-directed decisions, including contextual enum patterns. `tast/` owns typed data. Production TAST and backend code must never import the checker. |
| Control flow | [ANF](gomlc/anf/model.goml) joins are local continuations. Preserve [lexical scope and tail `Jump` arguments](gomlc/anf/verify.goml). [Lower](gomlc/go_backend/lower.goml) recursive joins to structured Go loops without `goto`. Preserve labeled `break` and `continue`, continuation merging and [DCE](gomlc/go_backend/dce.goml). |
| [Driver](goml/README.md) and LSP | Keep [manifests, workspaces and registry resolution](docs/tooling.md) in `goml/`. Reuse `gomlc/query/` for LSP analysis, dependency navigation and document caching. |
| [Packages](docs/language/packages.md) | Imports are file-scoped. `pub(module)` stops at the canonical module boundary, even in workspaces. Dependency interfaces retain metadata needed to use visible APIs. Local codegen needs the full private environment. |
| [Libraries](docs/library-boundaries.md) | Only `lib/builtin/` owns runtime externs and language items. `lib/prelude/` supplies automatically scoped APIs. Implement `lib/std/` algorithms in GoML using compiler hooks. [User Go FFI](docs/ffi/bind-go.md) trusts explicit signatures and leaves native validation to the Go build. |

Return failures for ambiguous or missing lookups, invalid caches and dependency errors so callers can report recoverable diagnostics. Never terminate the compiler from lookup or environment code.

## Editing conventions

- Do not add code comments. In [GoML](docs/goml.md), use four spaces, explicit top-level signatures, snake_case functions and packages, and CamelCase types. In TypeScript, use two spaces and PascalCase components, and prefer named exports.
- Define and call methods when there is a natural receiver. Keep standalone constructors as free functions. Prefer contextual variants where inference permits, indexing for `Vec`, and `get` for `FrozenVec` or distinct lookup semantics.
- Update English Markdown and its complete `.zh-CN.md` translation together. Preserve [anchors, examples and API names](docs/development.md#bilingual-documentation). For language or builtin changes, update the affected [topics](docs/goml.md#reading-guide), examples, limitations, [comparison and grammar](docs/language/grammar.md). For public standard-library API changes, update the [standard-library reference](docs/stdlib.md), examples, limitations and common-task table.

## Tests and golden files

Choose the smallest deterministic regression that demonstrates the behavior.

- Under `gomlc/testdata/`, use `pipeline/NNN_description/main.goml` for IR and execution, `module/projectNNN_description/` for multi-package output, `module_diagnostics/` for visibility and package errors, and `formatter/*.input.goml` for formatting.
- **Never hand-edit snapshots**, including `.golden.goml`, generated Go and `.out` files. Regenerate only with `just update-golden` and review the diff for unintended changes.
- Compiler CLI tests needing a world use [`compiler_command`](gomlc/test_support/compiler.goml) to reuse `GOML_TEST_COMPILER_WORLD` across working directories. Invoke directly only to test world construction or commands without `--world`.
- Put standard-library behavior tests in `lib/std/<package>/tests/` as `package tests`. Use native assertions and [fixed known answers](lib/std/KNOWN_ANSWERS.md). Reserve user FFI for interoperability tests.
- Derive version expectations from the version module. Avoid test or example traits named `Eq` or `Hash` unless testing disambiguation.

## Validation

Run [just recipes](.justfile) from the root. Use `stage2/bin` for local commands. Run `just make` if the tools or their adjacent `stage2/lib/` resources are missing or stale. Keep outputs in `_bootstrap/`, `_artifact/` or the configured target directory.

After editing `.goml`, run `goml fmt` in each affected module before testing or committing, e.g. `(cd gomlc && ../stage2/bin/goml fmt)`. The root workspace covers only `gomlc/` and `goml/`. Format each affected `lib/` module separately. [Module formatting](docs/formatting.md#command-line) skips `testdata/`.

| Change | Checks |
| --- | --- |
| Markdown | `python3 tools/check-docs.py` suffices for docs alone |
| Imports or package ownership | `just check-package-boundaries` |
| Compiler or driver | `goml test FILTER` matches [test names](docs/tooling.md#check-and-run-tests) within a module. For compiler tests that load resources, follow the setup in [`just test`](.justfile). `just verify-golden` checks snapshots. `just test` runs the compiler, driver and library suites. |
| Standard library | `just test-stdlib` |
| [VS Code](editors/vscode/README.md) | `just vscode-ext` and `(cd editors/vscode && npm run test:unit)` |
| Bootstrap compatibility, toolchain construction, packaging, release preparation or explicit request | Run `just ci` locally on Linux amd64. See [development](docs/development.md) for macOS checks. |

Expand or repeat passing checks only for new changes or unresolved risks. Report what changed, the checks run and any remaining gaps.

## Commits and releases

- Prefer imperative Conventional Commits. Separate logic, test sources and generated snapshots into successive commits when present. In PRs, describe behavior changes, link relevant issues and report validation.
- Follow the [release guide](docs/releasing.md). During early bootstrap, advance one `0.1.x` patch at a time with `just set-version`. Require passing main CI before merge and on the exact commit before tagging.
- Pin [stage0](bootstrap/stage0.env) to the Linux amd64 and macOS arm64 archives of a single published release. Take both SHA-256 digests from `SHA256SUMS`. Run `just set-bootstrap-stage0` then `just bootstrap`. Commit the pin separately before migrating consumers.
