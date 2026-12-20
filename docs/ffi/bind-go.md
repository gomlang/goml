# Go interoperability

[English](bind-go.md) | [简体中文](bind-go.zh-CN.md)

[GoML language guide](../goml.md)

GoML calls Go through explicit foreign declarations. The compiler checks the declared GoML types and trusts the binding author's signature. The final Go build checks native symbol existence, assignability, method sets and generic constraints. `goml check` and editor analysis do not load Go package metadata.

```goml
use std::ffi;

#[go_type("os", "File")]
extern type File;

#[go_ffi("os", "Open")]
extern fn open_file(name: ffi::String) -> (ffi::Ptr[File], ffi::Error);

#[go_method("Close")]
extern fn close_file(file: ffi::Ptr[File]) -> ffi::Error;
```

An external type is opaque by default. Its import path, Go name and declared type arguments identify it. Declare the fields, methods or underlying [integer](#external-integers-and-constants), [slice, map or string](#external-containers) representation you use. Ordinary analysis relies on these declarations and does not discover members, normalize Go aliases or derive interface structure. `#[go_interface]` takes an explicit raw type, trait signatures and method mappings. The Go compiler checks the generated adapter against the actual interface.

Use a module-root `go.mod` for local Go shims and Go dependencies. Ordinary project builds disable Go workspace mode, select module mode from the presence of `go.mod`, and otherwise use the user's Go environment for dependency and toolchain behavior. Go library export and native SIMD builds retain readonly, offline module handling and require dependencies to be prepared beforehand. Unicode validity, ownership, mutability and concurrency guarantees remain explicit adapter contracts; successful Go compilation cannot prove them.

A final Go build checks reachable uses. To verify unused declarations too, run [`goml check --verify-go`](#declaring-go-bindings). To call GoML from an existing Go package, use [in-package generation](#in-package-go).

See [Go FFI](#go-ffi) for the complete boundary rules, the [file reading example](../../goml/testdata/ffi/file-read/README.md) for explicit pointer and method bindings, and [Go library export](#exporting-a-go-library) for the reverse direction.

<a id="go-ffi"></a>

## Go FFI

The runnable [file reading fixture](../../goml/testdata/ffi/file-read/README.md) combines raw pointers, methods, shared byte buffers, partial reads, error identity, explicit Close and Go↔GoML result transport.

The typed Go FFI binds a top-level GoML declaration to an exported package-level Go function:

```goml
#[go_ffi("strings", "ToUpper")]
extern fn to_upper(value: string) -> string;

#[go_ffi("strings", "Cut")]
extern fn cut(value: string, separator: string) -> (string, string, bool);

fn example() -> string {
    let (before, after, found) = cut("left:right", ":");
    if found {
        to_upper(before + after)
    } else {
        ""
    }
}
```

The first attribute argument is the Go import path and the second is an exported ASCII Go identifier. The GoML function name is local and may differ from the Go symbol. Add `pub` before `extern fn` to expose the binding through another GoML package; interface and Core artifacts preserve the Go import path and symbol. A generic Go function may also include [explicit Go type arguments](#external-structs-and-methods).

Bind an opaque Go type with `#[go_type("time", "Duration")] pub extern type Duration;`. The GoML name may differ from the Go object name. Declarations cannot have a body or an `= Type` target. Import path, Go name and type arguments identify the type: `Duration` differs from `i64`, while two GoML packages binding `time.Duration` share the same type. Values can pass through ordinary GoML functions and explicitly typed foreign calls; generated Go uses the original Go type. To read selected fields, declare an [external struct](#external-structs-and-methods).

```goml
#[go_type("time", "Duration")]
extern type Duration;

#[go_ffi("time", "Sleep")]
extern fn sleep(duration: Duration) -> ();

fn wait(duration: Duration) -> () {
    sleep(duration)
}
```

For an opaque Go `type Point struct { X, Y int64 }`, you can bind helpers such as `NewPoint` and `PointX` in its Go package.

```goml
#[go_type("example.com/geometry", "Point")]
extern type Point;

#[go_ffi("example.com/geometry", "NewPoint")]
extern fn point(x: i64, y: i64) -> Point;

#[go_ffi("example.com/geometry", "PointX")]
extern fn point_x(value: Point) -> i64;
```

`use std::ffi;` exposes `ffi::Ptr[T]`, a transparent spelling for a raw Go pointer to `T`. There is no `*T` source type syntax.

- `ffi::null()` constructs a nil pointer whose type is inferred from context, and `ffi::is_nil(value)` tests for nil. For example, `let empty: ffi::Ptr[Cell] = ffi::null();` declares a nil pointer. Both are also ordinary function values.
- Non-null pointers enter only through explicit Go bindings. GoML cannot construct a pointer from an integer or a `Ref`.
- Passing a pointer through functions, closures or containers never copies the pointed-to object.
- `Option::Some` containing nil stays distinct from `Option::None`.

A separately declared Go alias such as `extern type Handle` stays opaque and is not normalized to `ffi::Ptr[Cell]`. It cannot be passed to `ffi::is_nil()` or receive a value from `ffi::null()`. Use the explicit pointer representation in binding signatures, or bind Go helper functions for the opaque type.

Bind a Go method with `#[go_method("Method")] extern fn`; its first parameter is the receiver. Declarations must be monomorphic and have exactly one ABI attribute. The method name must be an exported ASCII Go identifier. The final Go build checks the receiver's actual method set: pointer-only methods require an appropriate pointer receiver, while value methods can also be called through pointers. There is no implicit address-taking of a copied value. Interface and promoted methods follow the same Go rules. Bindings can be public, imported across packages, or passed as ordinary function values, and are runtime-only, including when loaded from artifacts.

```goml
use std::ffi;

#[go_type("example.com/shim", "Cell")]
extern type Cell;

#[go_method("Read")]
extern fn read(cell: ffi::Ptr[Cell]) -> i64;

#[go_method("Write")]
extern fn write(cell: ffi::Ptr[Cell], value: i64) -> ();
```

These bindings emit Go method expressions such as `(*shim.Cell).Read(cell)`. A nil receiver reaches the Go method unchanged, including any panic or special nil behavior the method defines. Methods do not automatically allocate objects, close resources, or convert errors into `Result`. Obtaining non-null values still requires an explicit Go binding.

`ffi::Error` is the original nullable Go `error` interface. `ffi::nil_error()` constructs a nil interface; `ffi::error_is_nil(value)` tests interface nilness. An interface holding a typed nil pointer is not nil. Errors retain their original object and chain through functions, closures and artifacts. Raw `(T, error)` returns remain tuples; `Option::Some` containing a nil error remains distinct from `None`.

`ffi::NonNilError::from_error(error)` returns `None` for a nil interface and `Some` for a non-nil interface, including typed-nil errors. Its private storage cannot be constructed directly; `as_error()` returns the original error. Consequently `Result[T, ffi::NonNilError]` cannot accept `Err(ffi::nil_error())`. This wrapper does not call `Error()` or inspect concrete error payloads.

`ffi::Outcome::new(value, error)` preserves both results in public `value` and `error` fields, including a partial value returned alongside a failure. The explicitly named `into_result_discarding_value_on_error()` adapter returns `Result[T, ffi::NonNilError]`: it keeps the value only on success and discards it on failure. No such conversion happens automatically. For example:

```goml
let (count, error) = read(buffer);
let outcome = ffi::Outcome::new(count, error);
let partial_count = outcome.value;
let result = outcome.into_result_discarding_value_on_error();
```

Reverse conversion is also explicit. `ffi::Outcome::from_raw_result(result, failure_value)` accepts `Result[T, ffi::Error]` and returns `Result[ffi::Outcome[T], ffi::BoundaryError]`. An `Ok(value)` produces that value with a nil Go error. An `Err(error)` uses the caller-supplied failure value and preserves the error. If that error is a true nil interface, conversion fails with `BoundaryError::NilError`, whose message is `Go FFI boundary rejected Err(nil)`. Typed-nil errors remain failures. The failure-value argument is evaluated normally even when the input is `Ok`.

`ffi::Outcome::from_result(result, failure_value)` accepts `Result[T, ffi::NonNilError]` and applies the same boundary check. `outcome.into_tuple()` returns the exact `(value, error)` pair for an explicit Go call; it does not normalize partial results or nil values. None of these adapters invent a default failure value or implicitly turn a contract error into Go success.

`ffi::error_matches(value, target)` uses Go `errors.Is`, including wrapped chains, custom `Is` methods and Go nil matching semantics. `NonNilError::matches(target)` provides the same operation for a checked wrapper. Matching compares the original error objects and chains, never message strings.

`NonNilError::message_bytes()` invokes the original Go `Error()` method and returns a fresh `std::bytes::Bytes` copy of its bytes. `message()` returns `Result[string, std::utf8::Utf8Error]`, accepting valid UTF-8 and rejecting invalid bytes without replacement. Message access does not replace the stored error. Typed-nil interfaces can enter the checked wrapper, so the underlying Go method's nil handling, side effects and panics remain its own. These APIs do not catch Go panics or implicitly convert errors to strings.

Generic external declarations such as `#[go_type("example.com/shim", "Box")] extern type Box[T];` accept applications such as `Box[i64]` and symbolic `Box[T]` in generic GoML code. Declare each parameter with a type name such as `T`. GoML checks the declared arity and retains the external identity and arguments across packages and artifacts. It does not query the Go declaration, inspect constraints or expand aliases. Final Go compilation checks reachable concrete instances after specialization, including whether the real type and arguments are legal runtime values. Unused generic functions may produce no Go instantiation. Query and LSP analysis use the same declared opaque types.

The foreign-call ABI supports values whose generated Go representations are directly assignable. Raw boundary types and adapters are detailed in the following sections:

| GoML type | Go representation |
| --- | --- |
| `bool`, numeric primitives, `string` | Corresponding Go primitive |
| External named type with concrete arguments | Original Go package type, without a new defined type |
| `ffi::Ptr[T]` | Nullable Go pointer `*T` |
| `ffi::Error` | Nullable Go `error` interface |
| `ffi::String` | Go `string` preserving arbitrary bytes |
| `ffi::Rune` | Go `rune` / `int32` without scalar validation |
| `ffi::RawSlice[T]` | Nullable Go slice `[]T` |
| `ffi::RawMap[K, V]` | Nullable Go map `map[K]V` with comparable keys |
| `char` | `rune` / `int32` |
| `byte` | `byte` / `uint8` |
| Direct [`#[repr(T)]` enum](#integer-enums) parameter or result | Go integer corresponding to `T` |
| `[T; N]` | `[N]T` |
| `Slice[T]` | `[]T` |
| `MutSlice[T]` | `[]T` |
| `ffi::Func[F]` | Nullable Go function with signature F; unit/flat tuple results use zero/multiple Go results |
| `Channel[T]` | `chan T` |
| `Sender[T]` | `chan<- T` |
| `Receiver[T]` | `<-chan T` |
| Direct `dyn Marker` parameter or single return | Go `any` through the trait object's `data` field |
| `()` return | Go function with no result |
| `(A, B, ...)` return | Multiple Go results in the same order |

Tuple types are supported only as the complete return type. Tuple elements and array, slice, or channel elements must themselves be FFI-safe. Parameters cannot be `()`.

`dyn Marker` is supported only as a direct parameter or as the complete single return type. `Marker` must be strictly empty: it cannot declare generic parameters, predicates, supertraits, associated types, or methods, and the `dyn` type cannot have arguments, associated-type bindings, or additional bounds. Artifact validation resolves a local unqualified marker name in the declaring function’s package, including private markers. The wrapper passes the object's `data` field to Go as `any` and wraps a returned Go value back into the empty marker object. Empty marker objects are not yet supported inside tuples, arrays, slices, or channels.

The declaration must be monomorphic. GoML checks the declared boundary shape and trusts the explicit signature. `goml check` and editor analysis do not inspect the native package. The final Go build validates emitted calls against actual symbols, receiver method sets, assignability and generic constraints. Incorrect declarations fail at that build step; unused bindings may not be emitted and therefore need not be checked. A Go named type such as `time.Duration` remains distinct from a GoML `i64` even when their underlying representations match.

The final executable build uses the selected Go executable, target, flags, module policy and generated caller directory. Go checks import legality, including `internal` restrictions. Ordinary builds disable Go workspace mode and select module mode from the presence of the module-root `go.mod`; other Go dependency and toolchain behavior follows the user's Go environment. They impose no additional FFI-specific readonly or offline policy. Go library export and native SIMD builds retain readonly, offline module handling, so prepare their dependencies separately. A successful Go build does not prove Unicode, mutability, lifetime or concurrency contracts. A unit-returning legacy binding may discard Go results; ordinary calls retain Go's generic inference and variadic-call rules.

`Vec`, `Ref`, `HashMap`, `Option`, `Result`, user structs, enums without an integer representation, nonempty trait objects, ordinary GoML function values, nested tuples, generic function declarations, implicit callback conversion, automatic Go object lifetime management, and automatic `error` conversion are not supported by this ABI. Write a small Go shim with an exported function and FFI-safe parameters when adapting such an API:

```go
package goshim

import (
    "os"
    "unicode/utf8"
)

func ReadText(name string) (string, bool) {
    data, err := os.ReadFile(name)
    if err != nil || !utf8.Valid(data) {
        return "", false
    }
    return string(data), true
}
```

```goml
#[go_ffi("example.com/myapp/goshim", "ReadText")]
extern fn read_text(name: string) -> (string, bool);
```

When the GoML module root contains `go.mod`, `goml build`, `goml run`, and test linking invoke Go in module mode, so local shim packages and declared Go module dependencies can be imported. Go workspace mode remains disabled. Without `go.mod`, builds retain the existing module-off behavior. Module-mode Go builds always execute and delegate dependency and source freshness to Go's own build cache, so changes to `go.mod`, `go.sum`, and local `.go` shims are observed.

For methods, choose an explicit `go_method` binding or declare an `extern impl` block. Dynamic symbol lookup and C ABI interoperation require separate mechanisms.

<a id="integer-enums"></a>

### Integer enums

A nonempty enum of unit variants with [`#[repr(T)]`](../language/types.md#discriminants-and-integer-conversion) can cross an `extern fn` or `go_export` boundary as the Go integer corresponding to `T`. Each variant maps to its discriminant. The enum may be a direct parameter, a direct result or one of multiple top-level results. This mapping does not extend to nested positions such as array elements, slice elements, pointer targets or callback signatures.

```goml
#[repr(u8)]
pub enum Bits {
    Low = 1,
    High = 128,
}

#[go_ffi("math/bits", "Reverse8")]
extern fn reverse(bits: Bits) -> Bits;

#[go_export("Reverse")]
pub fn flip(bits: Bits) -> Bits {
    reverse(bits)
}
```

The exported Go signature is `func Reverse(uint8) uint8`. Reversing the bits of `1` produces `128` and vice versa. **An undeclared code entering GoML panics**, whether it comes from an extern result or an argument to an exported function. For a recoverable path, accept a raw integer, derive `EnumValue` and handle `None` from `Bits::from_value(code)`. Inbound mappings must also respect [constructor visibility](../language/packages.md#variant-visibility).

<a id="external-structs-and-methods"></a>

### External structs and methods

An `extern struct` lists the Go fields used by one GoML package. Keep the original field spelling and types. The generated code uses selectors on the original object. No field offsets, replacement Go struct or layout assertion are required.

```goml
use std::ffi;

#[go_type("example.com/graph", "Node")]
extern struct NodeData {
    ID: i32,
    mut Hits: isize,
    Args: Slice[Node],
}

type Node = ffi::Ptr[NodeData];

extern impl Node {
    fn SetArg(self, index: isize, next: Node) -> ();
}

fn replace_first(n: Node, next: Node) -> () {
    if n.Args.len() > 0 {
        n.SetArg(0, next);
        n.Hits += 1;
    }
}
```

The view supports values and pointers. A nil pointer field access follows Go panic semantics. Fields are read-only unless marked `mut`. Writing through nested value fields also requires permission on each containing value. A field view grants access in its declaring GoML package. A public external type can cross that boundary without granting its consumers field access. Omitted fields remain inaccessible. Structural matching requires a separate GoML representation.

Add `#[go_construct]` to a non-generic `extern struct` to enable keyed literals in the declaring GoML package. Use the annotated name and supply every field in its view exactly once, including read-only fields. GoML evaluates initializers in source order.

```goml
#[go_type("image", "Point")]
#[go_construct]
extern struct AxisPoint {
    X: isize,
}

fn along_x(x: isize) -> AxisPoint {
    AxisPoint { X: x }
}
```

The Go literal `image.Point{X: x}` leaves `Y` at zero. Use a view for construction only when Go's zero values are valid for all omitted fields. Private keys require generation in the owning Go package. A literal constructs a value. For a pointer, a custom initializer or a type with invariants, bind a Go constructor. External views do not support `..base` updates.

A read-only field prevents replacing the field. The declared field type controls the available operations on its contents. Here `Slice` prevents replacing argument slots directly. The pointed-to nodes and other aliases of the backing array can still change. Use the Go method for updates that also maintain counts or other invariants.

Use `extern impl` to select methods explicitly. Bind pointer methods on the pointer type or its alias. The Go build checks the actual method set. For a generic Go function, bind one concrete signature. Explicit type arguments support Go scalar names, `error`, `any`, pointers and slices.

```goml
#[go_ffi("slices", "Clone[[]int32]")]
extern fn clone_values(xs: Slice[i32]) -> Slice[i32];
```

<a id="external-containers"></a>

### Named slices, maps and strings

A non-generic Go type can declare its slice, map or string representation. The generated Go signature keeps the original name. Use `as` in either direction with the exact declared representation. Two distinct named types still require separate conversions.

```goml
use std::ffi;

#[go_type("example.com/graph", "Node")]
extern type NodeData;

type Node = ffi::Ptr[NodeData];

#[go_type("example.com/graph", "Nodes")]
extern type Nodes: Slice[Node];

#[go_type("example.com/graph", "Name")]
extern type Name: ffi::String;

#[go_type("example.com/graph", "Counts")]
extern type Counts: ffi::RawMap[Name, i32];

fn wrap(nodes: Slice[Node]) -> Nodes {
    nodes as Nodes
}

fn increment(counts: Counts, name: Name) -> i32 {
    counts[name] += 1;
    counts[name]
}
```

- `Slice[T]` provides indexing, iteration and slice methods. Declare `ffi::RawSlice[T]` or `MutSlice[T]` to allow element writes. A cast preserves nil, length, capacity and the shared backing array.
- `ffi::RawMap[K, V]` preserves the original Go map. A missing key yields the zero value when indexed. Use `counts.lookup(name)` to get `(value, present)`. Named maps also support `len()`, `is_nil()`, `set(key, value)` and `delete(key)`. Writing a nil map panics as in Go. A known slice or map representation cannot serve as a key.
- `ffi::String` preserves arbitrary bytes. Use `ffi::string_text(name as ffi::String)` for checked text conversion. Declare `string` only for trusted UTF-8. Both forms support concatenation and comparison with values of the same named type. The text form also supports GoML string methods.

An explicitly bound Go method takes precedence over a method of the representation. Use `goml check --verify-go` to compare declarations with Go, including types unused by the program.

<a id="external-integers-and-constants"></a>

### Named integers and constants

Give a non-generic Go integer type its exact underlying integer representation. Contextual literals, arithmetic, comparisons, shifts and bitwise operations preserve the named type where applicable. Use `as` for explicit integer conversions.

```goml
#[go_type("time", "Duration")]
extern type Duration: i64;

#[go_const("time", "Second")]
extern const Second: Duration;

fn seconds(n: i64) -> Duration {
    (n as Duration) * Second
}

fn is_one_second(d: Duration) -> bool {
    match d {
        Second => true,
        _ => false,
    }
}
```

`extern const` refers to the original Go symbol. Keep a fallback arm when matching it. Ordinary checks have no native constant value for compile-time evaluation or exhaustiveness. Two bindings of the same Go type share its identity. To distinguish two uses of a single Go ID type, wrap the ID in separate GoML types.

<a id="go-interface-wrappers"></a>

### Go interface wrappers

In module compilation, `go_interface` on a top-level trait generates a wrapper holding an explicitly bound native Go interface and forwarding methods:

```goml
use std::ffi;

#[go_type("io", "Reader")]
pub extern type GoReader;

#[go_interface(GoReader, ReaderAdapter, read = "Read")]
pub trait Reader {
    fn read(self: Self, buffer: ffi::RawSlice[u8]) -> (isize, ffi::Error);
}

fn wrap(raw: GoReader) -> ReaderAdapter {
    ReaderAdapter::from_go(raw)
}
```

The first argument is the raw type path, which may name an imported external type. The second is an unqualified wrapper name; its visibility follows the trait. Named string arguments map every declared trait method to exactly one exported Go method. GoML checks complete mapping of its trait, duplicate or unexported names, and the declared raw boundary types. Generated type/helper names and reserved wrapper members cannot collide with user declarations. The final Go build checks the real native interface and method signatures; GoML does not discover its method set.

`ReaderAdapter::from_go(raw)` stores the original interface value in a private field; `wrapper.into_go()` returns it. These preserve nil interfaces, typed-nil receivers and the identity of referenced Go objects. Forwarded calls retain Go receiver behavior, including nil-receiver handling and panics. No receiver is replaced and no automatic close is added. The raw Go interface remains distinct from `dyn Reader`; use `wrapper as dyn Reader` for an explicit GoML trait conversion.

Method signatures use explicit raw boundaries: `ffi::String`/`ffi::Rune` for text and `ffi::RawSlice` for slices. Apply copy/share adapters explicitly at the caller. Every Go result is preserved: `()` means no results, and `(isize, ffi::Error)` retains both a partial count and its original error. Ordinary GoML text, read-only slices, implicit closures and runtime containers are not automatic interface method conversions.

`ReaderAdapter::from_trait(value: dyn Reader)` creates a wrapper backed by a generated Go bridge. Use `ReaderAdapter::from_trait(implementation as dyn Reader).into_go()` to pass a GoML implementation to Go. Typed forwarding closures retain the supplied trait object after the creating function returns. Go calls preserve shared captured state and every return component; panics propagate in the same goroutine. The generated bridge includes a compile-time Go interface-satisfaction assertion. The resulting interface is non-nil, including when the supplied trait object wraps a nil raw interface. `from_go`, `into_go` and `from_trait` are reserved wrapper method names. Subscription removal and resource closing remain explicit caller responsibilities.

The adapter requires a raw external type and a non-generic GoML trait with instance methods, without supertraits, associated types or additional method predicates. Its explicit signatures and mappings supply the information needed for bridge generation. The final Go build checks that the raw type is a usable interface and that the generated bridge satisfies it, including embedded methods and signature compatibility. Constraint-only interfaces cannot be used as Go runtime values.

<a id="raw-go-function-values"></a>

### Raw Go function values

`ffi::Func[F]` is a nullable raw Go function value, distinct from a GoML closure with signature `F`. For example, `ffi::Func[(i64) -> (i64, ffi::Error)]` represents Go's `func(int64) (int64, error)`, and `ffi::Func[() -> ()]` represents `func()`. `F` must resolve to a function signature whose parameters and results are FFI-safe. Functions cannot be raw map keys.

These requirements are enforced throughout the program:

- They apply after generic struct and enum instantiation, including unused signatures and private fields imported from another package.
- Generic function bodies infer raw function ABI requirements even when the raw type does not appear in the public signature. The requirements propagate through calls and function values and are kept in package interfaces.
- Default trait bodies keep their own requirements. An implementation that uses the default must satisfy them; an explicit override does not inherit requirements from the unused default body.

`ffi::func_nil()` constructs nil with its signature inferred from context, and `ffi::func_is_nil(value)` checks it. Values returned by Go can pass through packages, generic functions, containers and captured GoML closures without losing their Go closure environment. `Option::Some` containing a nil function remains distinct from `Option::None`. Go bindings can receive these raw values and invoke them in Go. Raw functions are not directly callable with GoML call syntax, and neither implicit closure conversion nor struct construction is supported.

```goml
use std::ffi;

fn empty_callback() -> ffi::Func[(i64) -> i64] {
    ffi::func_nil()
}
```

`ffi::func_from_closure(value)` explicitly converts a GoML function or closure into a non-nil raw Go function. `ffi::func_to_closure(value)` returns `None` for nil, or `Some(closure)` for a callable GoML closure. Both directions preserve captured state; converting two closures with the same signature keeps their environments distinct. Captured `Ref` cells retain their ordinary sharing behavior.

```goml
use std::ffi;

fn round_trip() -> bool {
    let callback: ffi::Func[(i64) -> i64] = ffi::func_from_closure(|x| x + 1);
    let Some(call) = ffi::func_to_closure(callback) else {
        return false
    };
    call(41) == 42
}
```

A conversion generates a typed Go method value that keeps the original function and its environment. GoML closures are still lambda-lifted. Unit and flat tuple results are converted explicitly between GoML storage and Go's zero or multiple results. Raw errors and other supported raw values pass through unchanged.

Callback text values must use `ffi::String` or `ffi::Rune`. Ordinary GoML `string` and `char`, including inside arrays, slices, channels or raw maps, are rejected when conversion calls and conversion function values are type checked. Perform checked Unicode conversions inside the callback and choose an explicit shape for the failure result.

Generic conversion requirements propagate through calls and package interfaces. Default trait methods keep them separately, so explicit overrides do not inherit unused conversion requirements.

Only conversion calls perform a conversion. Storing a raw function, testing it for nil or passing it through a native binding does not. Raw pointers, external opaque types and nested raw function values are passed as handles, without inspecting their contents.

The adapters add no synchronization, global registry, reflection or implicit panic recovery.

**Panics.** A panic propagates along the same goroutine, through both conversion directions, and Go and GoML defers run while the stack unwinds. It never turns into an error result automatically. To recover, use an explicit `std::panic::catch` boundary, or a caller-owned Go adapter that uses `defer`/`recover` in that goroutine. Neither can recover a panic in another goroutine or intercept process exit. `panic::resume` keeps the captured panic's diagnostic information in an internal runtime wrapper, so a Go caller that recovers after a resume sees that wrapper, not the original payload's dynamic type.

**Lifetime and concurrency.** Go may keep a converted callback after the GoML call that registered it returns, call it on another goroutine, or reenter GoML recursively. Captured state stays reachable through the Go function value. Concurrent mutation needs ordinary synchronization; conversion does not make a `Ref` thread-safe.

The runnable [callback subscription fixture](../../goml/testdata/ffi/callbacks/README.md) provides explicit unregister, gated asynchronous dispatch, concurrent atomic updates, recursive reentry and registration stress coverage. Its callback reference is removed by unregister; already selected invocations may still run, so callers wait for their batches before disposing of captured resources. GC reachability and registration lifetime are separate. The fixture and its generated Go program are tested with the race detector. Go library exports accept raw `ffi::Func` values with supported signatures. Convert GoML closures explicitly.

Executable, test and library module links embed a versioned JSON index in the generated Go string constant `_goml_source_origins`, relating surviving functions and callback adapters to enclosing GoML declarations. Shared adapters may have several source entries. External-call wrappers also identify the actual extern declarations used, including `go_method`; unused aliases of the same native target are excluded. The index records canonical symbols, the source package, package-relative source files and declaration-name positions, including explicitly defined impl methods; it is not an expression-level stack-trace line table.

The index has `version: 1`, `scope: "enclosing-declaration"` and an `entries` array. Entries contain `generated_symbol`, `source_symbol`, `source_package`, `source_file`, `start`, `end`, `line` and `column`; callback methods use `ReceiverType.Apply` as their generated symbol. Decode the Go string literal before parsing the JSON.

<a id="raw-go-strings"></a>

### Raw Go strings

`std::ffi::String` represents arbitrary Go string bytes and is distinct from the GoML Unicode `string` type. It can cross foreign calls, package interfaces, generic functions and captured closures without changing its bytes. Neither implicit conversion nor direct construction is supported.

| Explicit adapter | Result and policy |
| --- | --- |
| `ffi::string_from_bytes(bytes::Bytes)` | `ffi::String`; copies bytes, including invalid UTF-8 and NUL |
| `ffi::string_from_text(string)` | `ffi::String`; preserves validated text |
| `ffi::string_bytes(ffi::String)` | `bytes::Bytes`; returns an independent mutable byte copy |
| `ffi::string_text(ffi::String)` | `Result[string, utf8::Utf8Error]`; validates UTF-8 without replacing invalid bytes |

```goml
use std::ffi;
use std::bytes;

fn checked_text() -> bool {
    let raw = ffi::string_from_bytes(bytes::Bytes::from_vec(Vec::from_array([255, 0])));
    match ffi::string_text(raw) {
        Ok(_) => false,
        Err(error) => error.valid_up_to() == 0,
    }
}
```

Legacy foreign bindings declared with GoML `string` retain their existing trusted text contract. Use `ffi::String` when a Go producer can return arbitrary bytes. GoLibrary exports may use `ffi::String` to select the raw-byte policy. Public `go_export` signatures reject ordinary GoML `string` and `char`. Use explicit checked adapters at the boundary.

<a id="raw-go-runes"></a>

### Raw Go runes

`ffi::Rune` is a transparent alias of `i32`, matching Go's `rune`. Raw values may be negative, surrogate code points or larger than the Unicode scalar range. `ffi::rune_from_char(char) -> ffi::Rune` preserves a valid character. `ffi::rune_char(ffi::Rune) -> Result[char, ffi::BoundaryError]` checks the scalar range and returns `InvalidRune(original_value)` for invalid input. It never substitutes a replacement character. These adapters use ordinary type alias and function syntax.

<a id="raw-go-slices"></a>

### Raw Go slices

`ffi::RawSlice[T]` is an alias of `MutSlice[T]` and directly represents a Go `[]T` header. Header assignment copies length, capacity and the backing-storage reference; it does not copy elements. Existing checked indexing and subslicing methods remain available.

| Adapter or operation | Policy |
| --- | --- |
| `ffi::slice_nil::[T]()` / `ffi::slice_is_nil(value)` | Preserve and inspect nil separately from a non-nil empty slice |
| `ffi::slice_capacity(value)` | Return the original header capacity |
| `ffi::slice_append(value, item)` | Return Go append's new header; retain it to observe the new length |
| `ffi::slice_shared(vector)` | Share mutable element storage with a snapshot of the Vec header |
| `ffi::slice_from_vec_copy(vector)` / `ffi::slice_copy(value)` | Copy elements into independent storage |
| `ffi::slice_to_vec_copy(value)` | Copy elements into a new Vec |
| `ffi::slice_trusted_readonly(value)` | Share storage through a read-only `Slice[T]` view under the binding author's promise |

Copies are shallow: copying a slice of pointers isolates the element slots, while the pointed-to objects remain shared. Copy adapters produce a non-nil empty allocation for empty input and do not preserve nil identity or spare capacity. Appending may reuse backing storage or allocate another backing array; neither Go append nor Vec append updates previously copied headers. Go writes are visible through aliases sharing the same backing storage. No adapter adds synchronization.

`trusted_readonly` is an explicit author promise that the storage is suitable for read-only use, including coordinating any other writers; Go signatures cannot prove this promise. The conversion does not freeze the original slice or recursively freeze referenced objects. Copy first when independent element storage is needed. Vec and HashMap still have no implicit foreign conversion.

```goml
use std::ffi;

fn append_header() -> bool {
    let original: ffi::RawSlice[i64] = ffi::slice_nil();
    let updated = ffi::slice_append(original, 7);
    ffi::slice_is_nil(original) && updated.len() == 1
}
```

Go exports pass slice headers directly. Use `Slice[T]` for a read-only view or `ffi::RawSlice[T]` for the original mutable Go header. Both share the underlying storage.

<a id="raw-go-maps"></a>

### Raw Go maps

`ffi::RawMap[K, V]` represents Go `map[K]V` directly and is distinct from GoML `HashMap[K, V]`. It preserves nil and shared storage through assignments, foreign calls, package interfaces, generics and captured closures. Go operations on an alias observe the same entries. Indexing follows Go semantics. The expression `m[k]` yields the zero value for a missing key and `m[k] = v` writes through the shared map. Use `ffi::map_get(m, k)` when absence matters.

An enum with a reachable existential payload cannot be a raw map key because the concrete layout depends on the hidden types constructed by the program. For an [indexed enum](../language/types.md#indexed-enums-gadts) or an aggregate containing one by value, read with `ffi::map_get(m, k)`. The compiler rejects raw lookups such as `m[k]` because a missing key could produce a zero value that no variant can construct. This check also applies when a generic function is specialized. Writes with `m[k] = v` remain available.

`ffi::map_nil::[K, V]()` produces a nil `ffi::RawMap[K, V]`. `ffi::map_is_nil(value) -> bool` distinguishes nil from an allocated empty map. An `Option::Some` containing nil remains distinct from `None`. The raw type has no public struct constructor and no implicit conversion to or from `HashMap`; their storage, hashing and equality contracts differ. Raw map syntax uses ordinary qualified generic aliases and functions.

| Operation | Semantics |
| --- | --- |
| `ffi::map_new::[K, V]()` | Allocate a non-nil empty raw map |
| `ffi::map_len(value)` | Entry count; nil has length zero |
| `ffi::map_get(value, key)` | `Option[V]`; distinguish absence from a present zero or nil value |
| `ffi::map_set(value, key, item)` | Insert or replace using Go equality; writing nil retains Go's panic |
| `ffi::map_delete(value, key)` | Delete if present; missing keys and nil maps are no-ops |
| `ffi::map_copy(value)` | Independent entry storage with shallow values; preserve nil |

Assignment and argument passing share entry storage. Use `map_copy` for independent entries. Pointer values in a copy still refer to the original objects. Copy traverses key/value pairs directly, so NaN-keyed entries retain their values even though NaN cannot be looked up by equality. None of these operations freezes storage, introduces synchronization or converts HashMap hashing semantics.

```goml
use std::ffi;

#[go_ffi("example.com/myapp/goshim", "Entries")]
extern fn entries() -> ffi::RawMap[i64, i64];

fn available() -> bool {
    !ffi::map_is_nil(entries())
}
```

For an enum with a [`#[boxed]` payload](../language/types.md#payload-storage), raw Go map keys compare the payload pointer by identity. Separately constructed values with equal fields can be distinct keys. Use a GoML `HashMap` with derived `PartialEq`, `Eq` and `Hash` for structural comparisons.

Raw map keys must be comparable under Go's rules. The final Go compiler enforces those rules, and GoML checks as much as it can earlier so that errors appear before the Go build.

**Rejected key types.** GoML rejects keys that are known not to be comparable: slices, raw maps, arrays or tuples containing them, and local structs with such fields. It also rejects named keys declared with a slice or map representation. A pointer to an otherwise non-comparable type is still a valid key. Inferred generic applications are checked after inference. Repeated local generic wrappers are checked at each concrete instantiation: `Key[Key[RawSlice[i64]]]` is rejected when `Key[T]` stores `T` directly, but wrappers that only store a pointer to `T` remain comparable. Recursive struct layouts, and structural checks deeper than 64 nested struct instantiations, produce recoverable diagnostics.

**Enum keys.** GoML checks enum keys with the same representation planner it uses to emit Go:

- A compact enum stored as a struct is rejected when a stored payload field is not comparable.
- Interface-backed enums and pointer-backed recursive enums follow Go's static comparability rules. An interface-backed key can still panic during Go hashing if its dynamic payload is not comparable, so accepting its static type does not mean every value is usable as a key.
- Generic enum key requirements are checked after specialization. Dependency interfaces keep private layout shapes without exporting private names or fields.

**Hidden types.** A compiler-known hidden type behind an opaque return is checked using its hidden representation. A generic opaque return keeps its requirements until its arguments are known. Public GoML struct interfaces carry a comparability summary for private fields, so downstream checks respect their restrictions without seeing field names or types. Summaries may depend on generic arguments, and unknown hidden structure never proves comparability. The artifact decoder also rejects directly non-comparable key shapes. For other external keys, the final Go build checks the actual fields and concrete type arguments; no native field structure or constraints are imported into GoML analysis.

**Inferred requirements.** Module checking infers comparability requirements from generic function bodies, including requirements reached through function values and nested closures:

- Package checks propagate requirements across files until signatures stabilize, with a recoverable limit of 256 passes.
- Exported function interfaces keep the inferred requirements, so downstream modules can reject invalid keys before building Go.
- Private structural key wrappers are reduced to the type parameters or associated-type projections they require.
- These predicates have no user-written bound syntax and do not introduce let-generalization.
- Source-only dependency analysis checks dependency bodies, including unsaved source overrides, and keeps their inferred requirements before checking callers.
- Struct and enum interfaces also keep the key requirements of maps stored in fields or variant payloads, including private storage and aliases. These propagate between nominal declarations with a recoverable 256-pass limit and are substituted at concrete type applications.
- Each inferred key requirement is limited to 4096 type nodes and 128 nesting levels. The compiler checks the substituted size before building it, so recursively growing generic requirements produce a diagnostic instead of exhausting memory. Recursive type applications are checked through their declaration requirements without repeatedly expanding their layouts.
- Default trait methods keep their inferred map-key requirements separately from the method's declared bounds. An implementation that uses the default body must satisfy those requirements after substituting its receiver and associated types. An explicit override does not inherit requirements from the unused default body.

Go exports preserve the original map, including nil. Raw maps add no synchronization or automatic deep copy.

<a id="declaring-go-bindings"></a>

### Declaring Go bindings

Write declarations by hand or use `goml bind-go` to generate reviewable source. For example, to select one private type in the [host package](#in-package-go), add the following tables to its GoML manifest.

```toml
[bindings.graph]
package = "example.com/graph"

[bindings.graph.node]
fields = ["weight"]
methods = ["scaled"]
```

Keep generated declarations in their own file. Remove equivalent handwritten declarations and use the generated names at call sites. For this selection, use `ffi::Ptr[Node]` as the pointer type and call `n.scaled(2)`. Run these commands in the GoML module.

```sh
goml bind-go --in-package --output bindings.goml
goml bind-go --in-package --output bindings.goml --check
goml check --verify-go
```

`--check` compares the expected source with the file on disk. `--verify-go` requests native validation of declared bindings, including unused ones. It checks exact Go types, integer representations, selected fields, method sets, constants and interface adapters. Neither operation can establish read-only, lifetime or synchronization promises. See [tool options and dependency requirements](../tooling.md#go-package-integration).

<a id="c-compatible-strings"></a>

### C-compatible strings

`std::c` provides `CString`, checked C string literals and boundary errors using ordinary GoML types and calls. See [C-compatible strings](../stdlib.md#c-compatible-strings) for its API and compile-time validation. These APIs add no pointer arithmetic, native layouts or `extern "C"` syntax.

<a id="exporting-a-go-library"></a>

### Exporting a Go library

The frontend recognizes `#[go_export("Add")] pub fn add(x: i64, y: i64) -> i64 { x + y }`. It checks that the declaration is an ordinary top-level public function without generics, comptime/derive capability, or test attributes. The Go name starts with an ASCII uppercase letter and contains only ASCII letters, digits, or underscores; names must be unique across the selected GoML package. Duplicate attributes and attributes on methods, externs, types, fields, and other non-function items are rejected.

Public `go_export` signatures accept booleans, numeric primitives, `ffi::String`, `ffi::Error`, exported Go named types and their concrete applications, arrays, `Slice`, `MutSlice`, channels, `ffi::Ptr`, `ffi::RawMap` and `ffi::Func`. Element, key, value and raw callback types must obey the same rules. Transparent aliases such as `ffi::RawSlice` expand before checking. Returns additionally allow unit or a flat tuple of non-unit permitted values. [Integer enums](#integer-enums) are also permitted as direct parameters and results. GoML `string`, `char`, ordinary closures, GoML structs, other enums, tuple parameters and nested tuple returns stay outside this boundary.

The text boundary policy is explicit in the GoML types and adapter body:

| Exported GoML type | Go signature | Boundary policy |
| --- | --- | --- |
| `ffi::String` | `string` | Preserve arbitrary bytes, including invalid UTF-8 and NUL; no implicit Unicode conversion |
| `ffi::Rune` (alias of `i32`) | `int32` / `rune` | Preserve the raw integer; no implicit scalar validation |
| ordinary `string` / `char` | Rejected | Choose raw types and write an explicit checked adapter |

Use `ffi::string_text` or `ffi::rune_char` inside the exported function to validate values before treating them as Unicode. Failure must be expressed by the adapter's supported return signature or a deliberate boundary failure strategy. The following adapter returns the original bytes with `false` for invalid UTF-8, and validated text with `true` otherwise. It never silently substitutes replacement characters:

```goml
use std::ffi;

#[go_export("CheckedText")]
pub fn checked_text(value: ffi::String) -> (ffi::String, bool) {
    match ffi::string_text(value) {
        Ok(text) => (ffi::string_from_text(text), true),
        Err(_) => (value, false),
    }
}
```

A raw echo returning `ffi::String` can preserve bytes without decoding. A rune adapter can return `(ffi::Rune, bool)` in the same way. Fixed arrays and flat tuple returns preserve these element policies. `Result` itself is not a Go export ABI type; selecting and documenting the failure shape belongs to the adapter author.

Interface and Core artifacts keep the selected Go export name, a stable package and function identity, the resolved signature and the relative source origin. Export names and signatures are part of the interface semantic hash; source positions are not.

The internal library pipeline works as follows:

- Before dead-code elimination and monomorphization, the linker uses only the chosen package's declared exports as function roots. Reachable private and cross-package helpers are kept, and no `main` is required.
- The Go library backend emits callable wrappers for these signatures. Unit maps to no Go result, and a flat tuple maps to multiple Go results.
- Library wrappers use package-level `OnceCell` initialization and preserve panics.
- Generated internal package declarations are private Go identifiers. Only explicitly selected export names become public API; `pub` alone does not request a Go export.

Use `goml export-go` to generate a library from one package in the current GoML module:

```text
goml export-go [PACKAGE_DIR] --import-path example.com/host/gen/calclib --out ./gen/calclib
```

The default source is the GoML module root. Explicit source and output paths are relative to the current working directory. The source must be a package in the current module and must not declare `package main`. Only its `go_export` declarations become Go API; dependency exports are retained only when reachable. The output directory's basename is the Go package name and must be a non-main ASCII Go identifier.

The GoML module root must already contain `go.mod`. The output must remain inside that Go module, outside nested Go modules, and the supplied import path must equal the Go module path plus the canonical relative output path. Parent traversal is rejected and symlinks are resolved before checking boundaries. The command never creates or repairs `go.mod` or `go.sum` or downloads missing dependencies.

The output contains `goml_generated.go` and `goml_exports.json`. The manifest records public signatures, generation version, Go build prerequisites and ownership digests. Build prerequisites include the Go toolchain, target, cgo setting, flags and build tags. Handwritten Go files are preserved and checked together with the candidate generated source. New output is checked using a Go overlay before publication; malformed Go, duplicate symbols and import cycles fail without publishing the candidate. Modified or unowned generated files are not overwritten. Concurrent generation for the same output is rejected. Publication rolls back reported file replacement errors; two-file publication is not crash-atomic across power loss or forced process termination.

Go compilation checks the candidate generated package and every emitted foreign call before publication. Foreign declarations remain trusted during GoML analysis; unused declarations need not appear in the candidate. `--compiler`, `--target-dir`, `--jobs` and `--dry-run` are supported. The generated pure-Go library builds with the Go toolchain alone. A complete bidirectional example, including a Go executable and Go tests, is available in [the interoperability fixture](../../tools/release/testdata/go-export).

<a id="in-package-go"></a>

### Generating code in an existing Go package

Suppose the module `example.com/graph` defines this Go type in its root package.

```go
package graph

type node struct {
    weight int64
}

func (n *node) scaled(factor int64) int64 {
    return n.weight * factor
}
```

Place the [GoML manifest](../tooling.md#go-package-integration) in `_goml/goml.toml`. In `_goml/score.goml`, declare a partial view, a method and two entry points.

```goml
package optimizer;

use std::ffi;

#[go_local_type("example.com/graph", "node")]
extern struct NodeData {
    weight: i64,
}

type Node = ffi::Ptr[NodeData];

#[go_local_method("scaled")]
extern fn scaled(n: Node, factor: i64) -> i64;

#[go_local("score")]
fn score(n: Node) -> i64 {
    if n.weight > 0 { scaled(n, 2) } else { 0 }
}

#[go_local_test("readWeight")]
fn read_weight(n: Node) -> i64 {
    n.weight
}
```

Run `goml export-go --in-package` in `_goml`. The host can call `score(n)` and its same-package tests can also call `readWeight(n)`. Only test-specific declarations go in the test file. Production and test callers use the same generated types and shared helpers. No dummy `main` is needed.

Use `go_local_type`, `go_local_ffi`, `go_local_method` and `go_local_const` for private declarations of the target Go package. Go visibility still applies across packages. The backend omits the package qualifier only for the configured import path.

`go_local` and `go_local_test` select ordinary monomorphic top-level functions. Both permit private GoML functions and require distinct Go identifiers other than `_` or `init`. Go capitalization determines visibility to other Go packages. A local entry may pass trusted GoML `string` values and concrete GoML handles between functions in the same generated package. Use `ffi::String` for arbitrary bytes. Treat generated handles as internal implementation details and avoid depending on generated names or layout. The compiler keeps local root metadata in Core artifacts and out of the GoML public API.

The [in-package fixture](../../goml/testdata/ffi/in-package/README.md) shows a private route type, tie-breaking and a Go helper used only by tests.
