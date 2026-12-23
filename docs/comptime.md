# Compile-time evaluation architecture

[English](comptime.md) | [简体中文](comptime.zh-CN.md)

GoML compile-time evaluation is a typed frontend phase:

```text
lexer → parser → CST → AST → HIR → TAST
                                      │
                                      ├─ capability validation
                                      ├─ CTIR lowering
dependency interfaces and CTIR ───────┤
                                      ├─ CTIR verification
                                      ├─ deterministic evaluation
                                      └─ value reification
                                                │
                                                ▼
                                      finalized TAST
                                                │
                           Core → Mono → Lift → ANF → Go
```

The phase boundary has three invariants:

- `#[comptime]` bodies are validated in their defining package even when no call site currently uses them.
- Every imported CTIR unit is treated as untrusted data and verified before it enters a dependency environment.
- Finalized TAST contains no `Comptime` expression. Core lowering checks this invariant again, so Core and every later IR are independent of CTFE.

CTIR is a typed, tree-walking representation. Before nominal field and enum payload types are converted to CTIR types, they are instantiated with the shared TAST parameter substitution traversal.

CTIR supports:

- deterministic values and local state
- structured control flow and pattern matching
- iteration over fixed arrays and builtin ranges
- direct and indirect calls, and closures
- references and vectors owned by the evaluator
- checked dynamic dispatch
- deterministic string and integer-formatting intrinsics
- `compile_error`

It has no runtime hooks, host I/O, channels or concurrency.

Closures share their captured local cells, but each invocation gets fresh parameter and local cells. Mutable values and function values belong to a single evaluation and cannot escape into runtime constants.

Dynamic dispatch follows these rules:

- Dynamic construction needs a concrete local implementation whose methods are marked `#[comptime]`. Each invocation checks the selected method's signature.
- The dynamic method table covers every normalized object bound. Methods are keyed by their declaring trait as well as their name, and qualified calls keep that key throughout evaluation.
- A trait method value lowers to a closure whose body uses the ordinary call lowering path, so capability validation and qualified dynamic dispatch still apply.
- Compile-time method entries and static target selection include the complete trait application, so different type or const arguments never share an implementation.

Before evaluation, the verifier checks local slot types, call signatures, control-flow targets, source-origin IDs, structured value types and target compatibility.

CTIR value types have finite structural layouts. Recursive nominal layouts, including recursion through references, vectors, or function signatures, produce a recoverable capability diagnostic. Finite nested instances such as `Wrap[Wrap[i32]]` remain supported. Type lowering checks full instantiated types for cycles and uses deterministic depth and visited-node limits before recursively resolving or expanding a type.

For [indexed enums](language/types.md#indexed-enums-gadts), lowering compares each variant result with the concrete enum instance before expanding its payload. It substitutes the recovered type parameters, gives the matching variants consecutive tags in declaration order and includes the indices in the CTIR type name. Constructors and patterns use the same mapping. When an evaluated value becomes a TAST constant, the compiler restores the original declaration tag. A matching variant with an existential parameter has no fixed payload type and produces a diagnostic.

Evaluation is bounded by limits on semantic fuel, call depth, temporary nodes, temporary memory and final result size. It never uses a wall-clock deadline, so results do not depend on machine speed.

Direct-call results are memoized only within a pure evaluation. Creating a closure, reference or vector turns memoization off for the rest of that evaluation.

Integer values store their signedness, width and raw bits. The CTIR target specification decides the width of `isize` and `usize`, and it is part of the semantic hash.

Integer `to_string` lowers to a typed `comptime.to_string.iN` or `comptime.to_string.uN` intrinsic for widths 8, 16, 32, or 64. The verifier checks the argument width and signedness; evaluation formats raw bits using target integer semantics, including signed minima and unsigned maxima. This does not enable arbitrary trait calls in CTFE.

An interface artifact exports public comptime entries and the reachable closure of private comptime helpers and constants. Public constants carry canonical values. Source origins are debug metadata, use package-relative paths, and do not participate in the CTIR semantic hash. A [caller location](language/metaprogramming.md#caller-locations) is an ordinary value, so it does participate. Function bodies, local slot types, target semantics, public values, and referenced dependency interface hashes do participate. The artifact decoder checks its format and semantic hash, and dependency loading then runs the CTIR verifier with the complete imported module set.

Index lowering selects the operation from the checked receiver type: fixed arrays use CTIR indexing and vectors use evaluator buffer reads. Receiver and index evaluation order is preserved, and each operation retains its own bounds checks.

CTIR block result types account for statements that cannot complete normally, even when there is no tail expression or the tail is unreachable. Lowering evaluates a diverging `let` initializer without emitting an unreachable pattern binding. Evaluation propagates `return`, `break`, and `continue` from binding initializers and assignment values before changing local cells. Capability checks and CTIR verification still visit unreachable operations and validate their types and slots.

CTFE failures are recoverable compiler diagnostics. They identify the failing source origin, the requesting comptime site, and the compile-time call stack. A failed or resource-exhausted evaluation never terminates the compiler process.

## Programmable derive phase

Programmable derive reuses verified CTIR but runs at an earlier consumer-side phase:

```text
dependency interface → verify derive CTIR ──────────────┐
                                                        │
source → parser → CST → AST → resolve derive entry → evaluate handler
                                                        │
                                                        ▼
                                                generated AST items
                                                        │
                                                        ▼
                                          HIR → TAST → ordinary CTFE
```

The handler was type checked and lowered to CTIR when its defining package was compiled. The consuming package never executes untyped source or host code. Evaluation receives an opaque `DeriveInput` handle and must return an opaque `DeriveOutput` handle. Compiler intrinsics expose structured attributes, source locations, and type shapes through opaque `MetaAttribute`, `MetaSpan`, and `MetaType` handles. Expression, pattern, arm, block, method, and declaration builders construct structured output items. The result cannot contain arbitrary tokens or declarations, and it enters normal HIR lowering, name resolution, coherence checking, type checking, monomorphization, and code generation.

Public `#[comptime_derive]` entries and the reachable closure of private derive helpers are part of the interface CTIR semantic section. A derive body change therefore changes the interface hash. Derive entries are not runtime exports. The interface decoder verifies meta types, intrinsic signatures, direct-call targets, IDs, and the semantic hash before evaluation.

Definition-site builders qualify unqualified trait, type, and function names with the handler package. Explicit call-site builders leave names in the target package scope. Generated local bindings use handler-selected names; `derive_fresh_name` provides collision-free compiler names. Generated nodes initially use the requesting derive attribute as their diagnostic origin. `MetaSpan` handles select field type and attribute argument spans; `derive_set_span` changes the origin for subsequent builders, and `derive_error_span`, `derive_error_at`, and `derive_error_at_argument` select a precise diagnostic location.

Derive evaluation uses the normal fuel, depth, value-node, and temporary-memory limits. It additionally permits at most 100,000 metadata or syntax-builder operations. Derive calls are not memoized because their opaque arena handles are evaluation-local.

The query layer retains formatted post-expansion AST per source file. `gomlc run-single --dump-expanded-ast` and the LSP `goml/expandedDerive` request expose the same expansion boundary without bypassing normal derive evaluation or diagnostics.

Single-file compilation selects standard-library interfaces from the file's imports. It uses their compile-time modules and re-exports during derive resolution and carries those modules into import checking. This lets a file import a derive such as [`visit::Visitor`](stdlib.md#tree-visitors) even when the package exports no runtime item of that name.

A derive output starts with one trait implementation or one inherent implementation. `derive_output_inherent(input)` keeps the target's generic parameters and identity. Two builders add inherent methods:

- `derive_output_add_method` adds a private method.
- `derive_output_add_public_method` adds a public method. Using it on a trait implementation is a diagnostic.

Both kinds of method go through the usual visibility and type checks. An output can also:

- add associated types and constants
- set trait arguments and equality predicates
- merge additional impls
- emit private helper functions, structs and type aliases

All of these declarations go through normal name resolution and type checking.

Same-package handlers are prepared before expansion. A restricted AST pass keeps declarations and compile-time functions, removes derive requests and runtime function bodies, and builds verified local CTIR. The final pass expands the original AST using those local handlers and checks the complete package. A local handler cannot depend on declarations that its own expansion has yet to generate. Private named handlers stay private; imported derives still require public entries. Project compilation, single-file compilation, and query analysis share the same preparation routine.

Structured attribute access tokenizes balanced argument lists, preserving literal kinds, names, nested types, and expression syntax. Raw strings are decoded with the ordinary parser. Type and expression accessors parse exactly one value in the deriving file's scope. The original attribute text remains available. Generated closures use typed parameter lists; `meta_expr_type_member` carries owner and member type arguments without resolving a caller's same-named type.

The builtin `ToString` derive implements [enum variant templates](language/metaprogramming.md#attributes-and-derive) in GoML derive handlers. It reads `#[to_string("...")]` through structured attribute access, validates placeholders at their source spans, and builds ordinary match arms with fresh locals for referenced fields. Only fields used by a template contribute `ToString` bounds; variants without templates retain default formatting and their field bounds. The compiler supplies the metadata and syntax builders rather than interpreting the template syntax itself.
