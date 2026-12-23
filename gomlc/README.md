# gomlc

[English](README.md) | [简体中文](README.zh-CN.md)

`gomlc` is the complete self-hosted GoML compiler and language server. It implements:

```text
lexer → parser → CST → AST → HIR → TAST → Core → Mono → Lift → ANF → Go
```

`hir/` lowers AST and resolves names. `checker/` checks HIR and owns inference,
constraint solving, method selection, diagnostics, and query facts. Its
`CheckResult` contains the optional TAST file, compile-time output, diagnostics,
and `TypeckResults` used by `query/`.

`tast/` defines the typed representation and shared signature metadata. It owns
type inspection and substitution, traversal, printing, verification, and builtin
type queries used by later stages. The checker depends on TAST; TAST and
production backend code do not import the checker. Core lowering accepts an
optional `tast::File`, while callers retain the checker diagnostics and query
facts. Builtin and prelude source checking lives in `checker/toolchain.goml`.
For a package with several files, `checker/shared_declarations.goml` resolves
sibling and dependency signatures once, and the files are then checked in
parallel with separate inference state. A file may only read the shared
declarations. Results, diagnostics and effect variables are merged in file
order. Packages that define `impl Trait` returns are checked one file at a time.

Use [short-circuit queries and visitors](tast/expr_visit.goml) to inspect typed expressions.
Use [expression transforms](tast/expr_traversal.goml) when a pass needs a new tree.
Both follow the same structural order, including call arguments before the callee.
Runtime evaluation follows the language rules. The [shared vector helpers](traversal/vec.goml)
carry the callback's effects through each pass. `Scan` covers reads and possible bounds
failures during iteration. `Rebuild` also covers allocation and writes to the new vector.

Inference variables and deferred callable tags currently remain in the shared
representation. The checker resolves deferred calls before a successful result;
separating inference types from finalized types is a separate concern from the
package boundary.

The [GADT design notes](../docs/design/gadt.md) describe how explicit variant
results affect type checking, exhaustiveness and monomorphization.

See [repository development](../docs/development.md) for requirements,
toolchain layout, builds and bootstrap verification.

Run a single source or inspect an IR stage:

```sh
stage2/bin/gomlc run-single file.goml
stage2/bin/gomlc anf file.goml
stage2/bin/gomlc run-single --dump-go file.goml
```

The regression corpus and every generated golden file live in `gomlc/testdata`. Verify or update them with:

```sh
just verify-golden
just update-golden
```

See the [language guide](../docs/goml.md), [formatter rules](../docs/formatting.md), [API documentation](../docs/documentation.md), and [compile-time evaluation architecture](../docs/comptime.md) for the corresponding compiler contracts.

Project-aware queries obtain module descriptions from the matching `goml` driver through `project_info/`; `query::analyze_with_project` also accepts an explicit description from its caller. Manifest, workspace, and registry interpretation remain in the driver. Source import resolution, package analysis, and navigation remain in `query/`. Standalone compiler commands keep their existing inputs and do not need project dependency resolution. Set `GOML_PROJECT_DRIVER` when the driver is not installed beside the compiler or language server and cannot be discovered through `GOML_HOME/bin` or `PATH`.

`compiler/` owns source compilation, package worlds, artifact loading and linking;
`cmd/gomlc/` owns command parsing and command execution. Compiler service tests
live alongside the services, while CLI tests remain with the command.

`diagnostic/` owns shared diagnostic values and formatting. `builtin_source/`
owns builtin source loading, parsing and cached HIR metadata; `tast/` retains
typed builtin conversion and contract validation. Installed worlds inject builtin
metadata through the same loader, and the lazy source fallback remains available.
`names/` supplies shared name matching and name sets without depending on typed representations. `parallel/` maps independent items on several workers and keeps their input order. Use it only when the callback does not write shared state, such as a fresh-name counter.

`expect/` rewrites inline test expectations. `expect::update_source` takes a source
and the observations for that file and returns the new text without file access.
`goml test --update` gives each test process a log path in `GOML_EXPECT_LOG`, then runs
`gomlc update-expect --module MODULE --root DIRECTORY LOGS` on the log directory.
`std::testing::expect` writes these logs. A format change needs a new `version` in
both places.

`go_ir/` owns the Go representation and printer, `go_types/` owns representation
type lowering and mangling, and `go_runtime/` emits runtime support. `go_backend/`
assembles these pieces, lowers control flow and performs Go dead-code elimination.
Standard-package selection uses the resource catalog and its dependency closure,
rather than a separate boolean field for every package.

`just check-package-boundaries` checks production imports, dependency layers and
cycles for both compiler and driver packages. It also rejects imports of command
packages from reusable packages.
