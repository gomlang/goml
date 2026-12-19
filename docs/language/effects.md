# Effect types for GoML

[English](effects.md) | [简体中文](effects.zh-CN.md)

[GoML language guide](../goml.md)

## What a caller can rely on

An *effect row* bounds the operations that calling a function can cause. Put it immediately after the function arrow. The checker requires the body's effects to fit within that bound. Callers use the declared bound, including when the function is imported.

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
| `fn f() { ... }` | Same signature as `fn f() -> {*} ()` |

[Function types](types.md#function-effects) associate to the right. Each arrow has its own row. Labels need no import. Order is immaterial. Unknown labels, duplicates, unbound effect parameters and mixing `*` with other entries are errors. See the [grammar](grammar.md#informal-grammar-quick-facts).

An unannotated named function is unrestricted even if private or recursive. A [trait implementation](#traits-and-hidden-calls) can inherit its declaration's bound. When adopting annotations, start with leaf functions and work toward their callers.

## Which operations count

Effects combine by union. These examples assume the operands are already available.

| Label | Examples |
| --- | --- |
| `read` | `Ref.get()`, `Vec.len()`, reads through a `Slice`, reading a captured mutable binding |
| `write` | `Ref.set()`, mutating shared storage, writing a captured mutable binding |
| `alloc` | String concatenation with `+`, a closure with captures, boxing a value as `dyn Trait`, creating or growing a vector |
| `io` | Host I/O such as `string_println` |
| `sync` | Channel creation, send, receive, close and `select` |
| `spawn` | Starting a goroutine with `go` |
| `panic` | Indexing, integer division and remainder, shifts with a signed count, channel send and close, explicit panic |

**Shared storage.** Reassigning an uncaptured local adds no shared access. Creating a `Ref` or `Vec` requires `{write, alloc}`, even when used only locally. Reading `v[i]` from a vector requires `{read, panic}`, replacing it requires `{write, panic}`, and integer `v[i] += 1` requires `{read, write, panic}`. A read-only `Slice` can alias a writer. Its `get_checked` requires `{read}`. A `FrozenVec` has immutable outer storage, so its `get` requires only `{panic}`.

**Allocation.** `alloc` tracks possible dynamic storage requests by GoML operations. For example, `Vec.push` requires `{write, alloc}` even when the vector has spare capacity. Ordinary scalar, tuple and fixed-array construction adds no allocation effect of its own. Go escape analysis, runtime bookkeeping and optimization can affect actual heap use. Omitting `alloc` from a closed row gives no guarantee of zero heap allocations.

**Errors.** `Result` and `Option` carry ordinary values. [Propagation with `?`](basics.md#try-operator) adds only the operand's effects. A function can return `Err` with an empty row.

```goml
fn increment(input: Result[i32, string]) -> {} Result[i32, string] {
    Ok(input? + 1)
}
```

If the payload is a callback, it keeps its own effect bound. For example, `Ok(|| string_println("done"))` can have type `Result[() -> {io} (), string]`. Unwrapping it with `?` does no I/O. Invoking the returned callback requires `io`.

A potentially failing primitive contributes `panic` even for a constant in-range index. The checker also recognizes `std::panic::raise` and `std::panic::resume` as requiring `{panic}`. [Catching a panic](../stdlib.md#panic-boundaries) does not subtract that effect or roll back writes. The current `std::panic::catch` wrapper accepts an unrestricted callback and itself requires `{*}`.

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

Declare `effect E` after ordinary type and const parameters on a function or method. Each effect parameter must appear alone on the outer arrow of a direct callback parameter. It may repeat there on other callbacks and appear in unions on the result arrow or successive returned function arrows. An effect parameter cannot appear inside a nominal type argument or a `where` predicate.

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

An unrestricted call requires `{*}`. Listing all seven labels still excludes unknown operations. For example, [prelude `println`](../../lib/prelude/prelude.goml) can call an arbitrary `ToString` implementation and remains unrestricted. To print a string under `{io}`, use `string_println`. The checker recognizes a limited set of [builtin operations](../../gomlc/checker/effect_primitives.goml). Many library wrappers still require unrestricted effects, as do implicit iterator calls in `for` loops and overloaded operators.

## Runtime and package boundaries

- [Go FFI](../ffi/bind-go.md) calls and raw Go function signatures require unrestricted effects. The Go ABI carries no effect information.
- [Compile-time evaluation](metaprogramming.md#compile-time-evaluation) retains its own eligibility and escape checks. A reified `comptime` expression adds no runtime effects. An empty row alone does not grant compile-time capability.
- Package interfaces and API snapshots retain declared effect contracts. Widening a function's effects or narrowing the effects accepted from callbacks can break callers. Narrowing a trait bound can break implementations.

<a id="compiler-integration-and-rollout"></a>

## Current limits

Effects are checked statically and erased before Go execution. They provide no termination, race-freedom or resource guarantees. There are no user-defined effect labels, handlers or effect aliases. Editor signatures can show symbolic rows. They do not trace all inferred effects back to individual expressions.

<a id="acceptance-tests"></a>

See the [callback and capture tests](../../gomlc/checker/effects_test.goml), [primitive checks](../../gomlc/checker/effect_primitives_test.goml), [signature checks](../../gomlc/checker/effect_signature_test.goml) and [cross-package tests](../../gomlc/compiler/effect_interface_test.goml) for further examples.
