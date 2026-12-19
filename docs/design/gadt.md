# Generalized algebraic data types for GoML

[English](gadt.md) | [简体中文](gadt.zh-CN.md)

**Design and implementation notes.** See [indexed enums](../language/types.md#indexed-enums-gadts) for the supported syntax and limitations. Variants can also [hide payload types and provide trait bounds](../language/types.md#variant-bounds-and-existential-types).

A generalized algebraic data type (GADT) lets each variant specify which instances of its enum it can construct. An *index* is a type argument constrained by the variant's result. For example, the index of `Expr[i32]` is `i32`. Construction checks the constraint. A successful pattern match makes the corresponding type equality available along that path.

## A typed evaluator

The ordinary declaration `enum Expr[T] { Int(i32), Flag(bool) }` admits `let e: Expr[bool] = Int(1);`. Neither payload constrains `T`. A function returning `T` then has no way to justify returning the integer in the `Int` arm. An explicit result on each constructor solves both problems.

```goml
enum Expr[T] {
    Int(i32) -> Expr[i32],
    Flag(bool) -> Expr[bool],
    Add(Expr[i32], Expr[i32]) -> Expr[i32],
    Pair[A, B](Expr[A], Expr[B]) -> Expr[(A, B)],
    Choose {
        cond: Expr[bool],
        yes: Expr[T],
        no: Expr[T],
    },
}

fn eval[T](expr: Expr[T]) -> T {
    match expr {
        Int(n) => n,
        Flag(b) => b,
        Add(l, r) => eval(l) + eval(r),
        Pair(l, r) => (eval(l), eval(r)),
        Choose { cond, yes, no } => if eval(cond) {
            eval(yes)
        } else {
            eval(no)
        },
    }
}

fn main() -> () {
    let expr: Expr[(i32, bool)] = Pair(
        Choose { cond: Flag(true), yes: Add(Int(40), Int(2)), no: Int(0) },
        Flag(false),
    );
    let value = eval(expr);
    println(value.0);
    println(value.1);
}
```

The expected output is `42` followed by `false`. In `Add`, both calls return `i32` and the branch proves `T = i32`. In `Pair` the two calls may have different types. Their tuple has exactly the required type because `T = (A, B)`. `Choose` works for every `T` and introduces no equality. The declared signature of `eval` remains available at each recursive call.

## Variant signatures

Extend only `variant` in the [grammar](../language/grammar.md). Keep the existing attribute, field, comma and trailing comma rules.

```text
variant         = attribute* upper_ident
                  (variant_params variant_payload? "->" type
                  | variant_payload? ("->" type)?)
variant_payload = "(" type_list? ")" | "{" variant_fields? "}"
variant_params  = "[" variant_param ("," variant_param)* ","? "]"
variant_param   = upper_ident (":" trait_set)?
```

| Form | Scope and result |
| --- | --- |
| `Choose { ... }` | The enum parameters are in scope. The implicit result is `Expr[T]`. |
| `Int(i32) -> Expr[i32]` | The signature is closed over names visible at the declaration. It has no type parameters. |
| `Pair[A, B](Expr[A], Expr[B]) -> Expr[(A, B)]` | `A` and `B` are fresh parameters scoped to the fields and result of this variant. |
| `Refl[X] -> Same[X, X]` | A unit variant can relate two indices without storing any data. |

In an explicit signature the author names all its type parameters after the variant. The enum header declares the arity of the family. Its parameters are unavailable in that signature unless independently bound there. Thus `Wrap(T) -> Expr[i32]` has an unbound `T`, while `Wrap[X](X) -> Expr[i32]` hides `X` in the payload. A variant parameter list requires an explicit result. Ordinary enums keep their existing meaning, including const parameters.

An enum is indexed if at least one variant declares an explicit result. An explicit signature needs a type parameter on the enum or on the variant. Const parameters are unsupported. The result must name the declaring enum directly, with its full arity and canonical identity. Outer aliases, other enums and `Self` are rejected in this position. Use the following rules for the indices inside that result.

- After transparent alias expansion, allow variant parameters, scalar types, unit, tuples and nominal GoML structs and enums applied to allowed indices. Compare nominal identities, including phantom arguments, independently of their Go layout.
- Each variant parameter must be recoverable from the expanded result or appear in the expanded payload. A parameter absent from the result is existential. Repeated occurrences must agree. An alias that drops an argument cannot establish this property. Associated type projections, opaque types, `dyn`, function types and const expressions are outside this initial index grammar.
- This restriction concerns the **written result template**. A bare parameter can still be instantiated with any valid value type. Check field types and their well-formedness requirements as usual under the variant's own binders.

The explicit result shows the constructor's callable type and lets `Pair` introduce two parameters for one index. Expressing just `Int` with a variant-level `where T = i32` would also work, but `Pair` would still need fresh binders and a rule for solving backwards. Keep one spelling and reuse `where` equality machinery internally.

## Construction and matching

```goml
enum Same[A, B] {
    Refl[X] -> Same[X, X],
}

fn transport[A, B](proof: Same[A, B], value: A) -> B {
    match proof {
        Refl => value,
    }
}

fn impossible(proof: Same[i32, bool]) -> never {
    match proof {}
}
```

`transport` needs no primitive cast. The one successful pattern proves `A = B`. No instantiation of `Refl` can produce `Same[i32, bool]`. Index comparison uses exact type equality. A diverging expression can appear where a `bool` is expected, but this gives no proof that `never` equals `bool`.

### Construction must prove the result

Resolve names with the existing precedence for locals, qualified paths, aliases and contextual variants. Instantiate the chosen signature with fresh inference variables per use. Constrain its result by any explicit owner arguments and expected type, check the payload, then discharge the remaining obligations. A generic caller has to prove any required equality from its current assumptions. Construction cannot add an assumption.

| Expression | Decision |
| --- | --- |
| `let x = Expr::Int(1);` | Infer `Expr[i32]` directly. |
| `let f: (i32) -> Expr[i32] = Int;` | Check the tuple constructor as a function value. |
| `let p: Same[i32, i32] = Refl;` | Both indices determine `X = i32`. |
| `let p = Same::Refl;` with no further context | Ask for the result type since `X` remains unknown. |
| `Expr::[bool]::Int(1)` or `let x: Expr[bool] = Int(1);` | Reject the conflicting result indices at `Int`. |
| `fn fake[T]() -> Expr[T] { Int(1) }` | Reject. The caller chooses `T`. |

Explicit arguments continue to belong to the enum. `Expr::[(i32, bool)]::Pair` fixes the whole result index. `Expr::Pair::[i32, bool]` stays invalid. Named fields use expected types as today. Constructor values retain [monomorphic local bindings](../language/basics.md#no-let-polymorphism).

### A successful pattern supplies local equalities

For a scrutinee `E[S]` and constructor `K[X](P) -> E[R]`, treat `S`, `X`, `P` and `R` as lists. Check the following steps independently for every alternative.

1. Determine the scrutinee type before applying a refining pattern. Resolve ordinary inference constraints first. If an index still contains an unsolved inference variable, ask for a scrutinee annotation. A declared parameter such as `T` is already known and can be refined.
2. Open `X` with fresh identities. Compare `S` and `R` under the outer equalities. Decompose equal tuples and equal nominal heads, reconcile repeated variables and perform an occurs check. Distinct rigid heads or a finite type equal to a proper structural part of itself give a contradiction. Never invert a projection or arithmetic operation.
3. Solve determined parameters and keep remaining ones as fresh, rigid local types. For `Pair` against `Expr[T]`, retain `T = (A, B)`. Against `Expr[(i32, bool)]`, substitute `A = i32` and `B = bool` immediately. Check nested patterns under the accumulated equations, then the guard and body. Validate the whole pattern before publishing its bindings.
4. Check every successful exit against its outer target using these equations. A result can leave as `T` when the branch proves its type equals `T`. No fresh identity may escape via a result, a captured variable's outer type, mutation, an inferred bound, or a pending constraint. Restore the incoming assumptions on failure and at the join.

When there is no expected result type, infer each refining arm independently and merge its normalized result in the parent scope. Ignore diverging arms. Reject a type containing a fresh local parameter. If the arms return different types related only by their indices, supply an expected type, as in `let result: T = match expr { ... };`. Swapping independent arms must preserve acceptance.

For example, `Flag(b) => 0` in `eval` fails because the expected type inside that arm is `bool`. In `Pair(l, r) => eval(l)`, the left component alone has type `A` and cannot escape as `T = (A, B)`. After `if let Int(n) = expr { ... }`, an unrelated `value: T` still has type `T`. In particular, the branch cannot permanently fix an untyped outer mutable slot to `i32`.

### Scope by control flow

| Site | Extent of the equalities |
| --- | --- |
| `match` and a receive followed by `match` | Nested subpatterns, the guard and that arm's body. Guard failure resumes with the incoming context. |
| `if let` and `while let` | Later conditions in the same chain and the successful body. Start the next iteration with the outer context. |
| Irrefutable `let`, `let ... else` | The remaining lexical scope on success. The diverging `else` sees the original context. |
| `for` | The current iteration's body after the usual irrefutability check. |
| `name @ pattern` | The whole value keeps its original type, usable through the local equalities. |
| Or-pattern | Check alternatives independently. Require identical bindings and mutability, equivalent refinements and equal binding types up to renaming of local variables. Otherwise ask for separate arms. |

A wildcard supplies no negative type information. A nested closure can use the branch facts internally. Its public type must be expressible in the enclosing scope. Check `return`, `break` and `?` against their actual enclosing targets. Keep ordinary effect checking for every feasible arm of a generic function, even if some specializations will skip it.

## Exhaustiveness and unreachable patterns

```goml
enum Tag[T] {
    Number -> Tag[i32],
    Bit -> Tag[bool],
}

fn compare_tags[T](x: Tag[T], y: Tag[T]) -> bool {
    match (x, y) {
        (Number, Number) => true,
        (Bit, Bit) => false,
    }
}
```

Only the two diagonal cases exist. Choosing `Number` in the first column gives `T = i32` for the second column. Checking each column independently would report a spurious missing case `(Number, Bit)`. With independent indices `Tag[A]` and `Tag[B]` all four combinations remain possible.

For each constructor, compare its result with the current column under the path's equations. Use the same relation for typing, usefulness, witnesses, irrefutability and empty matches.

| Outcome | Consequence |
| --- | --- |
| Consistent, with equations | Specialize the payload and all remaining columns under the extended equations. Keep the existing checks for uninhabited payloads. |
| Contradiction | Exclude this constructor from the domain. An explicit contradictory pattern such as `Bit` on `Tag[i32]` is a type error. |
| Unknown | Keep the case possible for coverage. Introduce only proven equalities. Request a type annotation or a fallback if checking cannot proceed. |

A repeated feasible pattern remains an unreachable-branch warning. Guards follow [existing coverage rules](../language/basics.md#match). A missing case must satisfy the whole path. When the search budget expires, ask for a fallback without presenting an unproved example as a witness.

Cache by normalized type **and** relevant equations, with fresh binders canonicalized. In [match_analysis.goml](../../gomlc/checker/match_analysis.goml), `coverage_inhabitation_type` can abstract inhabited arguments to `()`. Disable that shortcut for an indexed family and for types whose inhabitation depends on it. `Tag[i32]` and `Tag[string]` differ even though `i32` and `string` both have values. Retain bounded recursive search and the existing ordinary enum tests.

## Compiler design

### Checking and interfaces

- Extend `variant_with_marker` in [the parser](../../gomlc/parser/file.goml), CST, AST, the formatter and HIR with optional local binders, a result and source spans. HIR resolves declaration identities and binder scopes. The checker retains contextual constructor selection.
- Carry an optional signature consisting of local binders, trait bounds and result arguments alongside fields in [`EnumVariantInfo`](../../gomlc/tast/metadata.goml), `EnumVariantDef` and Core metadata. Absence denotes the existing uniform case. Canonicalize binders by identity so an imported `T` cannot capture a caller's `T`.
- Have [constructor resolution](../../gomlc/checker/resolve.goml) instantiate a single signature for unit, tuple and named variants and constructor values. Split the pattern path in [check.goml](../../gomlc/checker/check.goml) from ordinary expression unification. `check_match_expr` gives each refining arm a child context with local `TypePredicate::Equality` assumptions, normalization caches and its own deferred work.
- Freeze outer inference variables during refinement. [`InferenceSnapshot`](../../gomlc/checker/inference.goml) records variable bindings alone. Resolve local method, projection, numeric and trait obligations before leaving the scope, or retain the exact scope with the work. Commit diagnostics, typed nodes, effects and query facts, never a branch's substitutions to the parent. Hover should show the refined local type and navigation should still find the declaration.
- Record equality evidence on successful pattern edges in TAST and Core. Verifiers check its origin against the declared result, its scope and the type of each exit. Final coverage reconstruction must retain the signatures. Shared typed data and substitution belong in `tast/`. Keep the solver in `checker/` and keep checker imports out of downstream passes.
- Round-trip signatures through [dependency environments](../../gomlc/compiler/artifact_environment.goml), private layouts, [artifact codecs](../../gomlc/artifact/) and [API snapshots](../../gomlc/api/snapshot.goml). Include result types and variant bounds in visibility checks and API diffs. Reject malformed or stale metadata with a recoverable diagnostic. Preserve full local definitions for code generation.

### Specialization and representation

The [pattern compiler](../../gomlc/core/pattern.goml) uses [ordered lowering](../../gomlc/core/ordered_pattern.goml) for indexed patterns so the refined type stays on the successful edge. Evaluate the scrutinee once, leave guard failure outside the assumption and keep guarded bodies under their constructor test even when the pattern binds no values. A shared continuation can use only facts valid on every incoming path.

In [`specialize_match`](../../gomlc/mono/specialize.goml), match the concrete owner against each result template **before** specializing the pattern, projections, guard, body or callees. Drop contradictory edges, substitute recovered binders and verify that each remaining equality reduces to identity. When successive tests on the same value rule out every remaining variant, skip specialization of the fallback. Preserve fallback order and effects. An unresolved concrete obligation is a compilation diagnostic. Erase the evidence before Lift. No runtime type tests, type dictionaries or casts are needed for refinement.

Use the same concrete selection in [type dependency discovery and materialization](../../gomlc/mono/lower.goml). A discarded field must never enqueue a recursive instance. Keep source variant ordinals in generic metadata. For each concrete instance build one dense layout in declaration order and translate constructors, patterns, projections and constants through the same map. [Go layout planning](../../gomlc/go_types/enum_plan.goml) numbers variants by position. [Map key checking](../../gomlc/checker/go_map_layout.goml) must see that same selected layout. An empty selection uses the existing empty enum representation.

| Concrete owner | Source ordinals and variants in physical order | Calls required by `eval` |
| --- | --- | --- |
| `Expr[i32]` | `0 Int`, `2 Add`, `4 Choose` | `eval::[i32]`, `eval::[bool]` |
| `Expr[bool]` | `1 Flag`, `4 Choose` | `eval::[bool]` |
| `Expr[(i32, bool)]` | `3 Pair`, `4 Choose` | `eval::[i32]`, `eval::[bool]`, `eval::[(i32, bool)]` |

For example, `Choose` has physical ordinal 2 for `Expr[i32]` and 1 for `Expr[bool]`. Reuse existing recursive instances and keep growth diagnostics for unbounded specialization. The table describes available constructors by index. Coverage may further exclude an uninhabited payload without changing layout.

<a id="initial-boundaries"></a>

### Existential specialization and limits

For `Pack[X: ToString](X) -> AnyPrintable`, construction must prove `ToString` for the inferred type of the argument. Unpacking introduces a fresh abstract type with that bound for the successful path. Two unpackings can have different types. Their arguments cannot be interchanged.

TAST and Core carry the hidden type arguments on each constructor. During monomorphization, collect the distinct combinations used by reachable constructors for each concrete owner and variant. Revisit consumers when new combinations appear, until the set is stable. Allocate a physical variant for each combination, substitute its types into the arm and freshen its local names. Each concrete owner and source variant can have up to 4,096 combinations. A function can expand up to 4,096 tracked arms per pass. Discovery stops with a diagnostic if it exceeds 256 replay rounds or the compiler’s type size limit.

If the scrutinee is a local variable or a tuple projection from one, the compiler can drop a tag test with only one possible outcome. It keeps the expression that first evaluated the scrutinee, including any effects.

Compile-time evaluation uses the variants compatible with the concrete indices. It preserves source ordinals when reifying values and rejects reachable existential payloads. Prelude derives check their generated arms under the local assumptions. Custom derive handlers still require implicit variant results. Const indices and associated type projections on local parameters in stored fields are unsupported.

Exclude indexed enums from shape-based `Option` and `Result` recognition for `?`. Keep the [Go export boundary](../ffi/bind-go.md) unchanged. Reject operations that could expose an invalid zero value, such as a missing-key raw map read of `Same[i32, bool]`, including through generic wrappers. Explicit foreign signatures retain their existing trust contract.

## Delivery and acceptance

1. Land syntax, formatting, declaration validation and metadata round trips together, with a recoverable unsupported-use diagnostic until checking and code generation agree. Keep the current language reference unchanged until support ships.
2. Implement construction, scoped pattern checking and coverage. Then add evidence-aware lowering, specialization and layout. Enable the feature when the following cases pass end to end.
3. Update the bilingual type, pattern, grammar, comparison and tooling references at release. Write self-hosted production code using syntax accepted by pinned stage0. Only tests and fixtures may use the new syntax before release and stage0 advancement. Rebuild the compiler world for codec changes. Each clean stage must read its own artifacts.

| Test location | Acceptance criteria |
| --- | --- |
| `gomlc/checker/` | Accept `eval`, `transport`, `impossible` and both arm orders of `compare_tags`. Reject wrong owners, arity, erased binders, `fake`, bad payloads, contradictory patterns and escaping local types. |
| `gomlc/checker/` | Exercise guards, let chains, or-patterns, outer mutable slots, delayed methods and closures. Check independent indices, recursive payloads and warmed caches in both orders. |
| `gomlc/testdata/pipeline/` | Run the evaluator and inspect Core, Mono and Go. Verify dense tags, single evaluation, guard fallthrough and absence of impossible calls. Test a growing recursive dependency confined to a discarded variant. |
| `gomlc/testdata/module/` and `module_diagnostics/` | Import an indexed enum through an alias. Compare source and cached results. Test private index leakage, module visibility, changed signatures and invalid caches. |
| `gomlc/testdata/formatter/` and `gomlc/query/` | Round-trip all field forms, preserve old enum output and check constructor navigation and branch hover types. |

During implementation, format affected modules, regenerate snapshots only with `just update-golden` and review the diff. Run `just verify-golden`, `just check-package-boundaries`, `python3 tools/check-docs.py` and `just ci` on Linux amd64 for bootstrap and artifact changes.
