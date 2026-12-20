# Developing GoML

[English](development.md) | [简体中文](development.zh-CN.md)

Run all `just` recipes from the repository root. [.justfile](../.justfile) lists
every command.

## Requirements

To build the toolchain you need:

- Linux amd64 or macOS arm64
- Go 1.26 or newer
- `just`, Bash, curl and tar
- `sha256sum` or `shasum`

Tests also need a C compiler, because Go's race detector uses one. Full CI
additionally needs Node 20+, npm, jq, Python 3, Perl's `shasum` (for the
checksum portability tests) and the Linux development headers (for checking
the generated syscall ABI and record layouts).

The independent [gomlgo frontend and interpreter](https://github.com/gomlang/gomlgo)
targets Go 1.26 and needs Go 1.26.x to run it and its differential tests.

## Build and test

```sh
just make
just test
just ci
just clean
```

- `just make` builds stage2 incrementally, directly from the pinned stage0.
- `just test` builds the tools and runs the compiler, driver and
  standard-library tests. `just all` is an alias for it.
- `just ci` does a clean stage2 build, verifies the bootstrap fixed point, runs
  the tests, compiles the editor extension and smoke-checks the release
  archives.
- `just clean` removes the root, compiler and driver build caches and the
  generated development stages. It keeps the downloaded stage0 toolchain.

Standard-library behavior tests live next to their implementations in
`lib/std/<package>/tests`. Run them with `just test-stdlib`.
[Standard-library known answers](../lib/std/KNOWN_ANSWERS.md) explains where
the known answers come from, their data formats and how to update them.

Local CI runs its check groups concurrently. Three environment variables change
this:

- `GOML_CI_SEQUENTIAL=1` runs the groups one after another.
- `GOML_BUILD_JOBS` limits the number of bootstrap package workers.
- `GOML_TEST_JOBS` overrides the test concurrency of the compiler, driver and
  standard-library suites.

Compiler fixtures use Yaegi when it is on `PATH`. If Yaegi is missing or cannot
run a fixture, they fall back to native Go compilation.

GitHub CI builds the test artifacts once, then runs them in shards with
`goml test --no-build`. See [the workflow](../.github/workflows/ci.yml) for job
dependencies, and [test commands](tooling.md#check-and-run-tests) for sharding
and artifact reuse.

## Bootstrap

Bootstrap reads [bootstrap/stage0.env](../bootstrap/stage0.env), picks the
published `linux-amd64` or `darwin-arm64` stage0 archive for the host, and
verifies its pinned SHA-256 checksum. Both platforms use the same release
version. To skip the download, set `GOML_STAGE0_ARCHIVE` to a local copy of the
host's pinned archive. Unsupported hosts are rejected before anything is
downloaded or any bootstrap output is cleaned.

`just bootstrap` runs these steps:

1. Rebuild stage2 from stage0.
2. Build stage3 with stage2.
3. Use stage3 to rebuild the compiler and driver artifacts, and compare them
   with the first stage3 build.

### macOS

The full `just ci` and the complete compiler and standard-library test suites
need Linux amd64, because they exercise Linux syscalls and ABI headers. On
macOS arm64, run `just make` or `just bootstrap`, then run
`just _ci-toolchain-scripts` and `just _ci-release-smoke`. These check
installation, caching, packaging and the published-toolchain workflows. They
also serve as native bootstrap and runtime validation.

GitHub CI cross-compiles the macOS arm64 archive on Linux, and that CI check is
allowed to fail. Publishing a release still requires verified archives for both
targets.

## Local toolchains

Use `stage2/bin` for local development. Each toolchain prefix (`stage0`,
`stage2` and `stage3`) contains:

- `bin`, the command-line tools
- `lib`, the library projects
- `lib/compiler`, the finalized compiler world

Downloaded archives are cached in `_bootstrap/cache`. The compiler and driver
keep their bootstrap products in their own module-local `_bootstrap`
directories. Git ignores all generated outputs.

`just install` installs and finalizes the tools under
`${GOML_HOME:-$HOME/.goml}`. Add its `bin` directory to `PATH`.

## Repository layout

The root `goml.work` groups the `gomlc` and `goml` modules:

- The driver (`goml`) owns manifest parsing, workspace selection, registry
  indexing and dependency resolution, under `goml/manifest` and
  `goml/registry`.
- The compiler's query engine (`gomlc`) consumes the project descriptions that
  `goml` produces. It never resolves manifests or registry dependencies itself.

Run `stage2/bin/goml fmt --check --workspace` to check formatting in the
workspace. Library modules under `lib/` are formatted and tested separately.

[gomlc/testdata/pipeline](../gomlc/testdata/pipeline) contains source programs
together with a golden file for every compiler stage. `just verify-golden`
checks this corpus, and `just update-golden` regenerates it with the
self-hosted compiler.

Fixtures for direct Go FFI integration live in
[goml/testdata/ffi](../goml/testdata/ffi). Driver regression tests and release
smoke checks share them. The full SQLite and LLVM integrations are maintained
in [gomlang/sqlite](https://github.com/gomlang/sqlite) and
[gomlang/llvm](https://github.com/gomlang/llvm).

For component-specific commands and architecture, see the
[compiler](../gomlc/README.md) and [project driver](../goml/README.md)
documentation.

## Bilingual documentation

English documentation is canonical and stays at its existing paths. The root
[AGENTS.md](../AGENTS.md) is maintained in English only. Every other Markdown
document has a complete Simplified Chinese translation next to it, with the
`.zh-CN.md` suffix. When a change adds or changes documentation, language
semantics, public APIs or development workflows, update both versions in the
same change.

Keep code examples, commands, API identifiers and diagnostic or output text
identical in both languages. Use consistent terminology: package (包), module
(模块), monomorphization (单态化), closure lifting (闭包提升) and compile-time
evaluation (编译期求值). Keep `trait` and IR names in English where they
identify language or compiler concepts. Translate all explanatory prose; do not
replace a section with a summary.

The [language guide](goml.md) is an overview and reading map. Keep the rules
themselves in the right place:

- language rules in the linked `language/` topics
- project workflows in [project tools](tooling.md)
- Go boundary rules in [Go interoperability](ffi/bind-go.md)

When you reorganize content, keep the overview's original section anchors and
point them at the canonical topic. Other documents should link to the canonical
topic directly.

Both versions of every bilingual document start with an `English | 简体中文`
switch. Chinese documents link to Chinese counterparts where they exist.
Chinese headings carry explicit anchors with the English heading fragments, so
existing cross-references keep working. When you change a heading, update its
links and anchors in the same change.

Run `just check-docs` (or `python3 tools/check-docs.py`) from the repository
root. It checks bilingual coverage, language switches, heading structure, code
examples, and local links and anchors. These checks only catch structural
drift; reviewers must still check that translations are accurate and complete.
A documentation-only change needs only the relevant documentation checks, not
the full compiler CI suite.

## Package boundaries

Run `just check-package-boundaries` to verify the production imports,
dependency layers and import cycles of the compiler and driver. CI runs this
check too.
