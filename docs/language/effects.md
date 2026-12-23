# Effect types for GoML

[English](effects.md) | [简体中文](effects.zh-CN.md)

[GoML language guide](../goml.md)

## What a caller can rely on

An *effect row* bounds the operations that calling a function can cause. Put it immediately after the function arrow. The checker requires the body's effects to fit within that bound. Callers use the declared or inferred bound, including when the function is imported.

```goml
fn inc(x: i32) -> {} i32 {
    x + 1
}

fn trace(x: i32) -> {io} i32 {
    string_println("step");
    x
}

fn twice[effect E](f: (i32) -> {E} i32, x: i32) -> {E} i32 {
    f(f(x))
}

fn quiet() -> {} i32 {
    twice(inc, 10)
}
```

`quiet()` returns `12`. Substituting `trace` for `inc` makes the call require `{io}`, exceeding the empty bound on `quiet`. Calling a callback twice still counts its effects only once. Rows describe which operations may occur. The usual evaluation rules determine order and frequency.

## Syntax and defaults

| Spelling | Meaning at a call |
| --- | --- |
| `() -> {} T` | No tracked operations |
| `() -> {read, alloc} T` | At most shared reads and allocation |
| `() -> {io, E} T` | I/O plus the effects supplied for `E` |
| `() -> {*} T` or `() -> T` | Unrestricted, including unknown operations |
| `fn f() -> T { ... }` | Infer the effects from the body |
| `pub(module) fn f() -> T { ... }` | Infer the effects and share them with other packages in the same module |
| `pub fn f() -> T { ... }` | Unrestricted, even for callers in the same package |

[Function types](types.md#function-effects) associate to the right. Each arrow has its own row. Labels need no import. Order is immaterial. Unknown labels, duplicates, unbound effect parameters and mixing `*` with other entries are errors. See the [grammar](grammar.md#informal-grammar-quick-facts).

Functions and inherent methods follow the same defaults, including when the result type `()` is omitted. The compiler propagates effects through calls across files in the same package until recursive groups stabilize. Write `{*}` explicitly to opt out of inference. A [trait implementation](#traits-and-hidden-calls) can inherit its declaration's bound.

For example, a helper in `scores/first.goml` reads a vector and can panic on an empty input.

```goml
package scores;

pub(module) fn first(values: Vec[i32]) -> i32 {
    values[0]
}
```

The package interface carries the inferred row `{read, panic}`. Another package in the [same module](packages.md#visibility) can rely on it.

```goml
package report;

use module::scores;

pub fn leader(values: Vec[i32]) -> {read, panic} i32 {
    scores::first(values)
}
```

Adding a call to `string_println` in `first` adds `io` to its inferred row. The call in `leader` then exceeds its declared bound. To catch that change in `first` itself, give it an explicit `{read, panic}` bound.

To find missing bounds on `pub` functions and inherent methods, run [`goml check --warn-missing-effects`](../tooling.md#check-and-run-tests). The optional `missing_effects` lint accepts any explicit bound, including `{*}`.

## Aliases and lexical handlers

`effect State = {read, write};` introduces an alias for a row. `effect Log;` introduces a distinct label. Both can be exported with `pub`. The compiler expands aliases in the scope of their declaration and checks import visibility.

```goml
effect Log;
effect State = {read, write};

fn forward[effect E](log: (string) -> {E} (), msg: string) -> {E} () {
    log(msg)
}

fn announce() -> {io} () {
    handle Log with string_println {
        perform Log("begin");
        forward(perform Log, "end")
    }
}
```

The handler expression is evaluated once. In its block, `perform Log("begin")` calls the bound function, and `perform Log` passes it as a value. Normal argument, result and effect checks apply. Here `announce` requires `io` because the handler prints. A nested handler shadows the outer binding. Outside a handler a single callback parameter explicitly carrying `Log` can supply that operation. An unbound or ambiguous operation is an error. Handlers have lexical scope and use ordinary function calls. They cannot intercept arbitrary effects in the dynamic call stack or remove primitive effects.

## Which operations count

Effects combine by union. These examples assume the operands are already available.

| Label | Examples |
| --- | --- |
| `read` | `Ref.get()`, `Vec.len()`, reads through a `Slice`, reading a captured mutable binding |
| `write` | `Ref.set()`, mutating shared storage, writing a captured mutable binding |
| `alloc` | String concatenation with `+`, a closure with captures, boxing a value as `dyn Trait`, constructing a [`#[boxed]` variant](types.md#payload-storage), creating or growing a vector |
| `io` | Host I/O such as `string_println` |
| `sync` | Channel creation, send, receive, close and `select` |
| `spawn` | Starting a goroutine with `go` |
| `panic` | Indexing, integer division and remainder, shifts with a signed count, channel send and close, explicit panic |

**Shared storage.** Reassigning an uncaptured local adds no shared access. The checker can also remove `read` and `write` for local `Ref` and `Vec` storage with tracked aliases and no escape. Returning it, capturing it or passing it to an unknown operation prevents that proof. Allocation remains visible. With an external vector, reading `v[i]` needs `{read, panic}`, replacement needs `{write, panic}`, and `v[i] += 1` for an integer needs `{read, write, panic}`. A read-only slice can alias writable storage. Its `get_checked` needs `{read}`. The outer storage of a `FrozenVec` is immutable, so `get` needs only `{panic}`.

**Allocation.** `alloc` tracks possible dynamic storage requests by GoML operations. For example, `Vec.push` requires `{write, alloc}` even when the vector has spare capacity. Ordinary scalar, tuple and fixed-array construction adds no allocation effect of its own. Go escape analysis, runtime bookkeeping and optimization can affect actual heap use. Omitting `alloc` from a closed row gives no guarantee of zero heap allocations.

**Errors.** `Result` and `Option` carry ordinary values. [Propagation with `?`](basics.md#try-operator) adds only the operand's effects. A function can return `Err` with an empty row.

```goml
fn increment(input: Result[i32, string]) -> {} Result[i32, string] {
    Ok(input? + 1)
}
```

If the payload is a callback, it keeps its own effect bound. For example, `Ok(|| string_println("done"))` can have type `Result[() -> {io} (), string]`. Unwrapping it with `?` does no I/O. Invoking the returned callback requires `io`.

The checker can prove some operations safe, including constant indices in fixed arrays and integer division by an immutable divisor guarded by `if d != 0`. Without a proof, the operation retains `panic`. Both `std::panic::raise` and `std::panic::resume` require `{panic}`. [Catching a panic](../stdlib.md#panic-boundaries) does not roll back writes. The contract for `std::panic::catch` combines `{read, write, alloc, panic}` with the effects of the callback.

`never` describes a lack of normal return. An infinite loop can have an empty row.

## Evaluation and delayed work

A call includes the effects of evaluating its callee, receiver and arguments plus the effects on the invoked arrow. Creating a noncapturing closure has an empty immediate row. Capturing a local adds `alloc` at creation. Capturing a mutable binding also requires `write` to initialize shared storage. Accesses to that binding in either scope follow the shared rules.

```goml
fn later(msg: string) -> {alloc} () -> {io} () {
    || string_println(msg)
}

fn launch(msg: string) -> {alloc, io, spawn} () {
    go later(msg);
}

fn counter() -> {write, alloc} () -> {read, write} i32 {
    let mut n: i32 = 0;
    || {
        n += 1;
        n
    }
}
```

`later("hello")` allocates a capture environment at the language level. `later("hello")()` also prints. [`go f`](basics.md#go) includes the effects of computing `f`, `spawn` and all effects of calling `f`. The `unstructured_go` lint still applies.

Checked branches and guards contribute their union, including conditional work. A [`defer`](basics.md#block-values-and-semicolons) contributes the complete deferred expression's effects to its block, even on early return. Evaluation still takes place at block exit.

## Higher-order functions and inference

Declare `effect E` after the ordinary type and const parameters of a function or method. Each effect parameter must appear in an input type. Nested arrows such as `() -> {} () -> {E} ()` and unions such as `{read, E, F}` are allowed. A call constrains the callback's actual effects to fit the annotated row. Nested function types inside stored values remain invariant.

```goml
fn logged[effect E](f: () -> {E} i32) -> {io, E} i32 {
    defer string_println("done");
    f()
}
```

The body must work for every choice of `E`. Declaring only `{E}` would fail when `E = {}`. Calls infer effect arguments from callbacks. Explicit arguments such as `invoke::[i32]` supply only type and const arguments.

### Value compatibility

A function value can flow to a wider outer row when its parameter and result types agree. For example, `let f = inc;` retains `{}` while `let f: (i32) -> i32 = inc;` widens the row to `{*}`. Choosing between `inc` and `trace` requires their union, `{io}`. Nested arrows must agree. Widening `Ref[() -> {} ()]` to `Ref[() -> {io} ()]` would let one alias store a printer and another call it under an empty bound.

### Constraint solving

Each reference to a generic function instantiates its effect parameters. A local `let run = twice;` shares one instantiation across its uses, following [local monomorphism](basics.md#no-let-polymorphism). The [checker](../../gomlc/checker/effect_constraints.goml) propagates required effects into inferred rows until they stop growing, then checks the upper bounds. An `effect_mismatch` diagnostic reports a violated bound or ambiguous effect arguments. For ambiguity, give the callbacks explicit function types. Changing `quiet` to use `trace` produces this diagnostic.

```text
error[typer/effect_mismatch]: effect mismatch: call to twice requires {io}, allowed {}
```

## Traits and hidden calls

Default bodies and implementations must satisfy the trait method's declared bound. An implementation may omit its row to inherit the bound or declare a narrower row. Calls through the trait use its declared bound even for a known concrete receiver. An inherent method uses its own signature. Methods with effect parameters are outside the [dyn-safe subset](types.md#dyn-trait).

An associated effect lets a trait give each implementation a different bound. In the following example `read(true)` has an empty row. A different implementation may bind `Access` to `{io}`. A trait with an associated effect cannot be used as `dyn Trait`.

```goml
trait Source {
    effect Access;
    fn get(self) -> {Self::Access} i32;
}

impl Source for bool {
    effect Access = {};
    fn get(self) -> {} i32 { 1 }
}

fn read[T: Source](x: T) -> {T::Access} i32 {
    x.get()
}
```

A `for` loop checks the selected iterator operations. Iterating a fixed array contributes no effect of its own. Overloaded comparisons use the resolved trait methods. The [builtin method signatures](../../lib/builtin/impls.goml) of `Result.map` and `Option.and_then` propagate callback effects. The checker tracks [lazy iterator adapters](../../gomlc/checker/effect_iterators.goml) separately. Creating an iterator and advancing it can have different effects. Unknown calls still require `{*}`, even if all seven built-in labels are allowed. For example, generic `println` may call an arbitrary `ToString` implementation. Use `string_println` for a known `{io}` bound.

## Allocation and resource checks

- `#[noalloc]` rejects operations that may request storage, including unrestricted calls. It checks the function body even if the public signature omits a row.
- `#[noheap]` additionally restricts the body to a verified scalar subset with an empty row. Arithmetic, local variables, branches, loops and pattern matching on scalar values are supported. Calls, captures and aggregates are rejected. This is a source-level restriction. It cannot measure or guarantee the heap behavior of the Go runtime.
- `#[check_resources]` enables the `unclosed_resource` warning for local handles with an inherent zero-argument `.close()` method. The check recognizes direct aliases, deferred cleanup and transfer by return. It is a local warning with limited knowledge of ownership transfer and panic paths.

```goml
#[noheap]
fn half(x: i32) -> {} i32 {
    x / 2
}

#[noalloc]
fn first(xs: [i32; 3]) -> {} i32 {
    xs[0]
}
```

## Runtime and package boundaries

- [Go FFI](../ffi/bind-go.md) calls and raw Go function signatures require unrestricted effects. The Go ABI carries no effect information.
- [Compile-time evaluation](metaprogramming.md#compile-time-evaluation) retains its own eligibility and escape checks. A reified `comptime` expression adds no runtime effects. An empty row alone does not grant compile-time capability.
- Package interfaces retain declared bounds and inferred `pub(module)` bounds. [Public API snapshots](../documentation.md) exclude module-internal declarations. Widening a function's effects or narrowing the effects accepted from callbacks can break callers. Narrowing a trait bound can break implementations.

<a id="compiler-integration-and-rollout"></a>

## Current limits

Effects are checked statically and erased before Go execution. They provide no guarantee of termination or freedom from data races. Library contracts cover selected operations. Other operations can require `{*}`. Run `stage2/bin/gomlc run-single --dump-effects file.goml` to inspect inferred rows and individual causes. Diagnostics can show the call chain behind a violated bound. The language server offers hover information, inlay hints, label completion and reviewable fixes for missing labels on explicit bounds.

<a id="acceptance-tests"></a>

See the [callback and capture tests](../../gomlc/checker/effects_test.goml), [primitive checks](../../gomlc/checker/effect_primitives_test.goml), [signature checks](../../gomlc/checker/effect_signature_test.goml) and [cross-package tests](../../gomlc/compiler/effect_interface_test.goml) for further examples.
