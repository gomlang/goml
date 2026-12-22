<a id="types-patterns-and-traits"></a>

# Types, patterns, and traits

[English](types.md) | [简体中文](types.zh-CN.md)

[GoML language guide](../goml.md)

Types, structs, enums, generic parameters, pattern matching, traits, and dynamic dispatch. See [language basics](basics.md) for function declarations, expressions, and control flow.

On this page: [Type](#type), [Structs](#structs), [Enums](#enums), [Functions and generics](#functions-and-generics), [Patterns](#patterns), [Trait and impl](#trait-and-impl), [`dyn Trait`](#dyn-trait).

<a id="type"></a>

## Type

<a id="basic-types-and-composite-types"></a>

### Basic types and composite types

| Type | Example | Description |
| --- | --- | --- |
| empty tuple | `()` | The only value is `()` |
| never | `never` | No values; a function annotated `-> never` cannot return normally |
| Boolean | `bool` | `true`, `false` |
| platform-sized integer | `isize` | Corresponds to the `int` of the target Go platform and is also the default type of integers. |
| signed integer | `i8`, `i16`, `i32`, `i64` | fixed width |
| unsigned integer | `usize`, `u8`, `u16`, `u32`, `u64` | `usize` corresponds to the target Go platform's `uint`; the others have fixed widths |
| byte | `byte` | Transparent builtin alias of `u8` |
| floating point | `f32`, `f64` | IEEE floating point |
| SIMD vectors and masks | `simd::u8x16`, `simd::i32x8`, `simd::f32x4`, `simd::f64x4`, matching masks | Fixed 128/256-bit integer and floating-point vectors, imported from `std::simd` |
| string | `string` | Go string backend |
| character | `char` | Compile to Go `rune` |
| tuple | `(i32, string)` | Nonempty tuples in type syntax have at least two elements |
| fixed array | `[i32; 4]` | The length is part of the type |
| function | `(i32, string) -> bool` | parameter type list to return type |
| Generic application | `Option[i32]`, `pkg::Box[string]` | Use square brackets |
| channel | `Channel[isize]`, `Sender[isize]`, `Receiver[isize]` | Bidirectional and directional Go channel backends |
| trait object | `dyn Render`, `dyn Consumer[string] + Close` | One or more dyn-safe trait bounds; associated types must be bound |
| opaque return | `impl Iterator[Item = isize]` | A function's single hidden concrete return type, exposed through its trait bounds |
| Associated type projection | `I::Item`, `Self::Output`, `I::IntoIter::Item` | There must be corresponding trait constraints; projections may be chained |

Example of function type:

```goml
let predicate: (i32) -> bool = |value: i32| value > 0;
let combine: (i32, i32) -> i32 = |a, b| a + b;
let action: () -> () = || println("run");
let accepts_empty: (()) -> () = |value: ()| value;
```

`()` is the empty-tuple type. At the left of `->`, `() -> T` is a zero-parameter function type, while `(()) -> T` is a function taking one `()` parameter.

An expression of type `never` does not produce a value, so it can appear where any other value type is expected. Container and function types are not converted implicitly: `Vec[never]` is not `Vec[isize]`, and `() -> never` is not `() -> isize`. To adapt a non-returning function to a callback with another return type, wrap it in a closure of the expected callback type. Ordinary values and normally returning callbacks cannot satisfy a `never` annotation.

An expression also has type `never` when one of the inputs it must evaluate first has type `never`:

- the condition of `if` or `while`
- the scrutinee of `match`
- the channel, send value or guard of `select`
- the receiver or index of an indexing expression
- the receiver of a field access or tuple projection

Branch bodies are still type checked with the ordinary expected result type. An outer `never` annotation does not require these unreachable bodies to diverge themselves. A `match` arm guard runs conditionally, so it does not by itself make the whole match divergent.

Tuple, array, and nominal construction and function calls also have type `never` when a required input diverges. Inputs are evaluated in order only up to the diverging input; later inputs and the enclosing operation do not run. Array repetition evaluates its element even when the length is zero. Creating a closure or starting a goroutine does not evaluate the function body synchronously, and the right operand of `&&` or `||` remains conditional. All supplied inputs still undergo type checking.

When a tuple or array pattern matches `never`, its component and rest bindings also have type `never`. Nominal constructor patterns retain their declared field types, and unreachable arm bodies still undergo ordinary type checking.

`(value)` in value and pattern is a group, `(value,)` is a single-element tuple. The current type syntax cannot directly annotate single-element tuples: `(T,)` still normalizes to `T`, so the type of such values must be inferred from the local context.

`A -> B -> C` is right-associative. Parenthesize function parameter lists, especially in higher-order function types: `(A) -> (B) -> C`.

Array lengths are nonnegative integer constant expressions. They accept integer literals in the usual bases, named integer constants, const generic parameters, parentheses, unary `-` and `~`, and binary `+`, `-`, `*`, `/`, `%`, `<<`, `>>`, `&`, `|`, `^`.

Integer overflow, division by zero, invalid shifts, negative lengths and cyclic constant references are diagnostics. The negative minimum literal `-9223372036854775808` is valid inside a constant expression, provided the final length is nonnegative. For the smallest signed index value, `% -1` is zero, while `/ -1` overflows. Lengths fit the target signed indexing range. Named constants use their evaluated declared types, including numeric conversions and integer-width wrapping; their initializer text is not reinterpreted as an untyped length expression. These expressions do not execute function calls:

```goml
const WIDTH: usize = 2;
let pair: [string; WIDTH] = ["left", "right"];
let bytes: [byte; WIDTH * 2] = [1, 2, 3, 4];
```

The number of array literal elements must match the array type. Empty arrays and empty generic containers usually require type annotations.

`[value; N]` constructs a fixed array by evaluating `value` once and copying that result into every element. Its length follows the same integer constant-expression rules as array types and can be a const generic parameter:

```goml
let zeros: [byte; 16] = [0; 16];
let labels = ["ready"; WIDTH * 2];

fn filled[T, const N: usize](value: T) -> [T; N] {
    [value; N]
}
```

The value is evaluated even when `N` is zero. Repetition uses ordinary value copying, so repeating a `Ref`, `Vec`, or another shared handle preserves shared storage; it does not clone that storage or call the initializer once per element. Array repetition is also available in `comptime` and constant initializers when its value is supported there.

<a id="type-aliases"></a>

### Type aliases

Top-level aliases are transparent and may have type parameters:

```goml
type UserId = u64;

type Pair[T] = (T, T);

pub type Names = Vec[string];
```

Aliases do not create nominally distinct types and recursive alias cycles are rejected. Public aliases can be referenced across packages. Aliases may also name trait or inherent implementation targets; those implementations attach to the underlying type, without creating a new type identity. Associated method calls and method values through an alias use the underlying type's methods; generic alias arguments may be explicit or inferred from the call and expected type.

Enum constructor calls, constructor values, and qualified patterns also accept aliases of enum types. A specialized alias retains its fixed arguments:

```goml
type Maybe[T] = Option[T];
type Flag = Maybe[bool];
let present = Maybe::[i32]::Some(1);
let flag = Flag::Some(true);
```

Struct literals, struct updates, newtype constructors, and their patterns also accept aliases. Fixed alias arguments and the underlying fields' visibility still apply.

Use a single-field tuple struct when a value needs a distinct nominal type instead of an alias:

```goml
struct UserId(u64);

struct Box[T](T);
```

This form is the newtype pattern. Construct it with `UserId(value)`, access its field with `value.0`, and destructure it with `let UserId(inner) = value;`. The field is private by default. A public newtype that can be constructed and unwrapped across package boundaries marks both the type and field public: `pub struct UserId(pub u64);`.

A field declared as `_0` in a named struct keeps that name. Access it with `value._0` and destructure it with a named pattern such as `Record { _0 }`.

<a id="type-syntax-not-currently-available"></a>

### Type syntax not currently available

GoML has no Rust reference or lifetime syntax, pointer arithmetic, slice literals, or union types. Use `Ref[T]` for shared mutable storage, `Option[T]` for optional values, and `Slice[T]` or `MutSlice[T]` for read-only or mutable contiguous views. `std::ffi::Ptr[T]` carries nullable Go pointers and remains distinct from `Ref[T]` and numeric types. `ffi::null()` and `ffi::is_nil()` operate on this explicit pointer type. A type declared with `extern type` remains opaque even when its Go declaration aliases a pointer; it does not gain these pointer operations automatically.

On Linux amd64, `std::os::linux::syscall` accepts numeric machine words, scoped byte-buffer arguments, and explicit pointer fields between byte buffers for low-level kernel calls. It does not add pointer casts, pointer arithmetic, or native struct layout to the language.

`A + B` combines trait bounds in generic constraints, supertrait lists, `dyn A + B` objects, and `impl A + B` returns. It is not a general intersection type for concrete values.

`Self` names the implementing type in trait signatures and impls; ordinary top-level functions cannot use `Self` as an implicit type parameter. In an impl whose owner is a known struct or enum, constructors and patterns may use `Self { ... }` or `Self(value)` for a struct or `Self::Variant(...)` and `Self::Variant { ... }` for an enum. These forms retain the owner's generic arguments. A type parameter constrained to that nominal type by an equality can use the same constructor and pattern forms; unconstrained parameters cannot select constructors.

[Named Go integers](../ffi/bind-go.md#external-integers-and-constants) retain Go type identity. For example, after `#[go_type("time", "Duration")]` and `extern type Duration: i64;`, write `d as i64` to extract the underlying integer and `n as Duration` to convert back. Integer casts with `as` require at least one operand type to be an external type with a declared integer representation. Two distinct named Go types cannot be mixed implicitly even when their widths agree.

Named Go integers can index arrays, `Vec`, `Slice`, `MutSlice`, and strings directly. For example, if `v.ID` and `r` have different named integer types, `rows[v.ID][r]` uses both at their original widths. A writable target also accepts updates such as `regs[r] |= 1 << r`. The usual bounds and mutability checks apply. Map keys must still match the declared key type.

[A Go struct view](../ffi/bind-go.md#external-structs-and-methods) exposes only the fields explicitly listed in the current package. Replacing a field requires `mut`. Its declared type determines which operations can modify referenced objects.

<a id="structs"></a>

## Structs

```goml
struct Point {
    x: i32,
    y: i32,
}

struct Box[T] {
    value: T,
}
```

A newtype is a nominal structure with exactly one unnamed field:

```goml
struct UserId(u64);

fn increment(value: UserId) -> UserId {
    UserId(value.0 + 1)
}
```

Unlike `type UserId = u64;`, the newtype is not interchangeable with `u64`. It must be explicitly constructed or destructured. Newtypes may be generic, their field is private by default, and a trailing comma inside the parentheses is accepted. This syntax requires exactly one field; tuple structs with zero or multiple fields are not supported.

Struct and enum type parameter lists do not accept bounds. Put constraints on the functions, traits, or impls that use the type. A field cannot refer to an unconstrained associated type such as `T::Item`. Use a payload parameter instead, such as `struct Holder[Item] { value: Item }`, and instantiate `Holder[T::Item]` where `T` has the required trait bound.

Write out the fields during construction, allowing field abbreviations:

```goml
fn make_point(x: i32, y: i32) -> Point {
    Point { x, y }
}
```

Structs and struct-like enum variants evaluate field expressions once each in the order written, even when it differs from the field declaration order.

Named-field literals do not accept turbofish arguments. Supply a type annotation when field values do not provide the intended generic type, for example `let value: Box[bool] = Box { value: true };`. This also applies to structure updates.

Field access uses dot notation:

```goml
let x = point.x;
```

Structure update copies omitted fields from a base value of the same structure type. The `..base` item must be last. Explicit field expressions are evaluated from left to right, followed by the base expression, and every expression is evaluated once:

```goml
let moved = Point { x: point.x + 1, ..point };
```

Structure update is rejected when inaccessible fields prevent construction across a package boundary.

A directly recursive structure would have infinite size, so recursion must go through an indirection such as `Ref` or `Vec`:

```goml
struct Node {
    value: i32,
    next: Option[Ref[Node]],
}
```

<a id="enums"></a>

## Enums

See [discriminants and integer conversion](#discriminants-and-integer-conversion), [payload storage](#payload-storage), [variant visibility](packages.md#variant-visibility) and [derived methods](metaprogramming.md#enum-derives) for controls on individual enums and variants.

```goml
enum Message[T] {
    Quit,
    Value(T),
    Pair(T, T),
    Named { value: T },
}
```

Unit variants are values, tuple variants use function-call syntax, and struct-like variants use named fields:

```goml
let quit: Message[i32] = Message::Quit;
let value: Message[i32] = Message::Value(42);
let pair = Message::Pair("left", "right");
let named = Message::Named { value: 42 };
```

A unit variant provides no payload from which to infer generic arguments, so it usually needs an expected type:

```goml
let none: Option[i32] = Option::None;
```

Tuple variant constructors are also available as first-class function values:

```goml
let some: (i32) -> Option[i32] = Option::Some;
```

Explicit generic arguments belong to the enum owner and appear before the variant name. They constrain the payload and result type for both direct construction and constructor function values:

```goml
let value = Message::[i32]::Value(42);
let quit = Message::[string]::Quit;
let make = Message::[bool]::Value;
let ready = make(true);
```

For an enum with const parameters, the same list includes its const arguments, such as `Storage::[i32, 2]::Values([1, 2])`. Supplied arguments must match the enum's parameter count and kinds. Explicit arguments must agree with any expected type and payload types. A constructor expression takes no second list of arguments after the variant name.

Struct-like variants use an expected type instead of turbofish arguments: write `let value: Message[bool] = Message::Named { value: true };`. `Message::[bool]::Named { value: true }` is rejected.

An expected enum type also permits an unqualified constructor in an expression:

```goml
let none: Option[i32] = None;
let nested: Option[Result[i32, string]] = Some(Ok(42));
let message: Message[string] = Named { value: "ready" };
let some: (i32) -> Option[i32] = Some;

fn success(value: i32) -> Result[i32, string] {
    Ok(value)
}
```

Annotations, function parameters, return types, and enclosing constructor payloads can provide this context. In comparisons such as `value == Empty` and `Empty != value`, the enum type of either operand supplies context for the other operand’s constructor. It works for unit, tuple-like, and struct-like variants, including public variants from imported enums and enums reached through a type alias. An expected constructor function type uses its return type to select the enum. Ordinary name resolution takes precedence; an existing local value or struct is not replaced with an enum constructor. A unique variant declared in the current package remains usable without expected type information. When neither ordinary name resolution nor the expected type selects a variant, qualify it with `Enum::Variant`.

Structural variants use field constructs and field patterns:

```goml
match named {
    Message::Named { value } => value,
    _ => 0,
}
```

Patterns may omit the enum qualifier. When the expected pattern type is `Option[T]`, `Some(value)` and `None` resolve to `Option::Some(value)` and `Option::None`. The same rule applies to unit, tuple-like, and struct-like variants of user enums, including enums imported from another package and enums reached through a type alias. Duplicate variant names in unrelated enums are not ambiguous because the expected enum type selects the owner. Nested patterns are resolved recursively, so `Some(Ok(value))` uses the payload type of `Some` to resolve `Ok`.

<a id="indexed-enums-gadts"></a>

### Indexed enums (GADTs)

A generalized algebraic data type (GADT) is an enum whose variants can specify their own result types. The type argument constrained by the result is called an index. In this example the index of `Expr[T]` tells the caller what type `eval` returns.

```goml
enum Expr[T] {
    Int(i32) -> Expr[i32],
    Flag(bool) -> Expr[bool],
    Pair[A, B](Expr[A], Expr[B]) -> Expr[(A, B)],
}

fn eval[T](expr: Expr[T]) -> T {
    match expr {
        Int(n) => n,
        Flag(b) => b,
        Pair(l, r) => (eval(l), eval(r)),
    }
}

fn main() -> () {
    let expr: Expr[(i32, bool)] = Pair(Int(42), Flag(false));
    let value = eval(expr);
    println(value.0);
    println(value.1);
}
```

`Int(42)` constructs an `Expr[i32]`. Assigning it to `Expr[bool]` is a type error. In the `Int` arm, matching proves `T = i32`, so returning `n` satisfies the declared return type. In the `Pair` arm, `T = (A, B)` and the two recursive calls return `A` and `B`. Each equality holds only in its own arm. The program prints `42` and `false` on separate lines.

A variant without a result annotation still uses the enum's parameters. For example, adding `Value(T)` to `Expr[T]` would allow `Value` at every index. A variant with an explicit result declares its own type parameters after its name. They are local to that variant's bounds, payload and result. At a use site, `Expr::[(i32, bool)]::Pair` supplies the complete index of `Expr`. The compiler infers `A` and `B`.

The result must name the declaring enum directly with all its type arguments. An explicit signature requires at least one type parameter on the enum or the variant. Const parameters are unsupported. Result indices can use variant parameters, scalars, unit, tuples and nominal GoML structs or enums. Transparent aliases within an index expand before checking. These limits apply to the result written in the declaration. A type parameter can still stand for any valid value type.

A successful pattern refines types in the guard and body of a `match` arm, the rest of an `if let` or `while let` condition and its success branch, or the body of a `for` loop. After an irrefutable `let` or a successful `let ... else`, the equalities hold for the rest of the block. The `else` branch uses the original types. Use separate arms if alternatives of an or-pattern would establish different equalities.

Before checking an indexed pattern, the compiler applies the usual numeric defaults to unconstrained literal indices. If an index is still undetermined, annotate the matched value. When the arms return a common type that is valid in the outer scope, the compiler can infer the result. For example, `let is_int = match expr { Int(_) => true, _ => false };` has type `bool`. When arms return different types and the result depends on the index, provide an expected type. The return type of `eval` supplies that context above. For a local binding write `let result: T = match expr { ... };`.

### Variant bounds and existential types

A variant parameter can carry one or more trait bounds, such as `X: ToString + Debug`. Callers must satisfy them when constructing a value or using a constructor as a function. A successful pattern makes the traits and their supertraits available in the guard and body. Other arms gain no such capabilities.

A type parameter hidden from the result is an existential parameter. Its type must be recoverable from the payload. The following program uses `AnyPrintable` to store three different types in a single vector. It prints `42`, `true` and `hello` on separate lines.

```goml
enum AnyPrintable {
    Pack[X: ToString](X) -> AnyPrintable,
}

fn display(value: AnyPrintable) -> string {
    match value {
        Pack(x) => x.to_string(),
    }
}

fn main() -> () {
    let values: Vec[AnyPrintable] = Vec::from_array([Pack(42), Pack(true), Pack("hello")]);
    for value in values {
        println(display(value));
    }
}
```

Each unpacking introduces a distinct abstract type. Inside `Pack(x)` you can call `x.to_string()` or repack `x`. The hidden type cannot escape through a return value, a closure signature or an outer variable. Fields in one payload can share a parameter. For example, the function in `Task[X](X, (X) -> bool) -> Job` can accept the value unpacked from the same payload.

At link time the compiler creates a distinct variant layout for each concrete combination of hidden types constructed by the program. Repeated combinations share a layout. Unbounded specialization growth is a compilation error. An enum with a reachable existential payload cannot serve as a raw Go map key or a compile-time value. Concrete indices with finite layouts support [`comptime` and builtin derives](metaprogramming.md). Generated implementations must still meet the type and trait requirements of each arm.

Bounds belong on variant parameters. Variant-level `where` clauses and stored projections such as `X::Item` on a local parameter are unsupported. Payloads cannot impose Go map key, raw Go function or const requirements that depend on a variant-local parameter. For example, `Table[X](GoMap[X, bool]) -> Expr[X]` would require `X` to be a comparable Go map key.

<a id="discriminants-and-integer-conversion"></a>

### Discriminants and integer conversion

Each variant has an integer discriminant. Assign explicit values for codes that must stay stable when declarations move. An omitted first value is zero. Each later omission adds one to the preceding value, even after an explicit assignment.

```goml
#[repr(u16)]
#[derive(EnumValue, EnumIter, EnumCount)]
pub enum Status {
    Ok = 200,
    Created,
    Missing = 404,
}

fn status_code(status: Status) -> u16 {
    status.value()
}

fn parse_status(code: u16) -> Option[Status] {
    Status::from_value(code)
}
```

Here `Created` has value `201`, and `Status::from_value(202)` returns `None`. `Status::variants()` returns all three variants in declaration order and `Status::count()` returns `3`. The [enum derives](metaprogramming.md#enum-derives) generate these methods. The enum remains a distinct type. Match on `Created` and use `.value()` when an integer is needed.

Unit, tuple and named variants can all have explicit integer discriminants. Use a [constant expression](basics.md#constants) of the discriminant type. The compiler rejects duplicate values and checks literals, arithmetic, shifts and automatic increments for overflow. For example, both `A = 255 + 1` and `A = 255, B` overflow `u8`. A called `#[comptime]` function retains its ordinary arithmetic rules. The default discriminant type is `isize`. A nonempty enum with only unit variants can use `#[repr(T)]` to choose both the discriminant type and the integer storage type. Supported choices are `i8`, `i16`, `i32`, `i64`, `isize`, `u8`, `u16`, `u32`, `u64` and `usize`. A discriminant alone leaves the storage choice to the compiler.

Derived ordering and the default Bincode encoding still follow declaration order. Choose [`#[serde(repr)]`](../stdlib.md#numeric-enum-encoding) to transmit these codes. See [integer enums at the Go boundary](../ffi/bind-go.md#integer-enums) for native calls.

<a id="payload-storage"></a>

### Payload storage

By default the compiler chooses storage for each concrete enum type. Use `#[layout(inline)]` to keep payload fields in the enum value even when they are large. Use `#[boxed]` on a variant with one or more fields to store its entire payload behind one pointer.

```goml
#[layout(inline)]
enum Expr {
    Number(i64),
    #[boxed]
    Add { left: Expr, right: Expr },
}
```

An `Expr` stores a number directly or points to the pair of operands. Construction and matching still use `Add { left, right }`. Constructing the boxed variant requires the [`alloc` effect](effects.md). Matching it adds no allocation effect. A boxed variant also selects inline storage for the outer enum when the layout attribute is omitted. Every recursive cycle of inline values must cross an indirection. This includes cycles through structs, arrays and tuples.

`#[layout(interface)]` selects a Go interface for the entire enum. It cannot be combined with `#[boxed]` or `#[repr(T)]`. Layout choices affect [raw Go map keys](../ffi/bind-go.md#raw-go-maps). They give no guarantee of exact field offsets or heap allocation counts.

<a id="functions-and-generics"></a>

## Functions and generics

<a id="function-effects"></a>

### Function effects

Each function arrow can carry its own [effect set](effects.md). For example, the first call to a value of type `() -> {alloc} () -> {io} ()` can allocate storage and return a closure. Calling that closure permits I/O. The `alloc` label describes a potential request for dynamic storage in source operations. Its absence cannot guarantee zero heap allocation in generated Go.

Higher-order functions can declare effect parameters after type and const parameters.

```goml
fn invoke[T, effect E](body: () -> {E} T) -> {E} T {
    body()
}

fn answer() -> {} i32 {
    invoke::[i32](|| 42)
}
```

The call supplies only the type argument `i32`. The checker infers `E = {}` from the callback. Each effect parameter must appear in an input type. It can occur on a nested callback arrow and in unions such as `-> {io, E} T`. A trait can declare an [associated effect](effects.md#traits-and-hidden-calls) that each implementation defines. Only functions and methods can declare effect parameters. Local function values still follow [local monomorphism](basics.md#no-let-polymorphism).

<a id="opaque-return-types"></a>

### Opaque return types

A function can expose trait bounds while hiding the concrete return type with `-> impl Trait`. Bounds may contain generic arguments, associated type bindings, and `+`:

```goml
trait Source {
    type Item;
    fn get(self) -> Self::Item;
}

struct Stored[T] {
    value: T,
}

impl[T] Source for Stored[T] {
    type Item = T;

    fn get(self) -> T {
        self.value
    }
}

fn source[T](value: T) -> impl Source[Item = T] {
    Stored { value }
}

let number = source(42);
let value: isize = number.get();
```

Every return path of one function must produce the same concrete type for a given generic instantiation, and that type must satisfy all declared bounds. Different generic instantiations may use different concrete types. A public function may hide a private type, including across package boundaries. Callers can use the declared trait bounds and associated type bindings, but cannot access the hidden type's fields or additional inherent methods. Each function defines its own opaque type even if two functions return the same concrete type. When a subtrait redeclares a supertrait method, method calls select the subtrait declaration. Same-named methods from unrelated bounds remain ambiguous and require an explicitly qualified trait call.

Associated type bindings must name a type declared by the bound or a unique supertrait. Each name may appear only once per bound. When several supertraits declare the same name, specify the binding on its declaring trait, such as `impl Child + A[Item = i32] + B[Item = string]`.

Methods from blanket implementations are also available when their requirements follow from the exposed bounds and associated type bindings. Dispatch remains static and participates in monomorphization; `impl Trait` does not create a trait object or require dyn-safe bounds. Use an explicit `as dyn Trait` conversion when a trait object is needed. `impl Trait` is supported only as the complete return type of a top-level function or inherent method. It cannot appear in parameters, type aliases, local type annotations, nested return types such as `Option[impl Trait]`, or trait method declarations.

Opaque bounds currently accept positional type arguments and associated type bindings, but not integer const arguments such as `impl Fixed[4]`.

<a id="generic-functions"></a>

### Generic functions

```goml
fn identity[T](value: T) -> T {
    value
}

fn render[T: ToString + Eq](value: T) -> string {
    value.to_string()
}
```

Constraints can also be placed in a `where` clause:

```goml
use std::iter;

fn collect_items[T, I: Iterator](iterator: I) -> Vec[T] where I::Item = T {
    iter::collect(iterator)
}
```

Trait-bound checking uses bounded search. Recursive requirements that keep expanding to larger types, or other proofs that exceed the search limits, report a type diagnostic. An exhausted search is not treated as a successful proof or as evidence that an implementation cannot apply. Finite recursive requirements remain supported.

There are currently two types of `where` predicates:

```text
Type: TraitA + TraitB
TypeA = TypeB
```

A type equality exposes the operations of the equal type inside the function. For example, `where T = Vec[i32]` permits indexing a `T` value, and `where T = (i32, bool)` permits `.0` and `.1` access. A parameter constrained by `where F = (i32) -> i32` can be called as a function, with the usual argument count and type checks. Index assignments retain the underlying container restrictions: `Slice` remains read-only, arrays require a writable root, and `HashMap` indexing does not support compound assignment.

An equality such as `T = Vec[T::Item]` can describe a finite type when `T` has the bound that declares `Item`; referring to an associated type does not imply that the owner contains itself. Structural equalities such as `T = Vec[T]` remain invalid.

Equal dyn types also imply equality of corresponding trait arguments and associated type bindings. Trait bounds and associated bindings are matched by name, so reordering them does not change the inferred equality.

Ordinary generic function calls usually infer the type arguments from the argument and expected result types:

```goml
let number: i32 = identity(1);
let text: string = identity("text");
```

A trait bound can also determine a type argument. When a call requires `T: Tag[A]` and the caller has `T: Tag[i32]`, the call infers `A = i32` if that is the only matching argument. If both `Tag[i32]` and `Tag[bool]` match, supply the type arguments explicitly or constrain `A` through another argument or the result type.

Use GoML turbofish when explicit specification is required:

```goml
let number = identity::[i32](1);
let text = identity::[string]("text");
```

An explicit generic argument list must contain at least one argument and match the declared parameter count, including const parameters. Omit the whole list to use inference; `identity::[](1)` is rejected.

Don't write `identity[i32](1)` or Rust's `identity::<i32>(1)`. Generic arguments for an owner type or trait appear before the member name, while arguments owned by a method appear after it:

```goml
let inferred = value.convert(fallback);
let explicit = value.convert::[string](fallback);
let inherent = Box::[i32]::convert::[string](value, fallback);
let trait_call = Convert::[i32]::convert::[string](value, fallback);
```

Top-level functions and methods may introduce their own type parameters. A method's parameters are distinct from the parameters of its enclosing trait or impl and may have their own bounds and `where` predicates. Local named functions do not exist; use closures. Closures do not have generics. Structures, enumerations, traits, and impl blocks can also have type parameters.

An in-scope generic type parameter takes precedence over an unqualified package type or imported name. For example, in a package that also defines `struct T`, the parameter and return types of `fn identity[T](value: T) -> T { value }` refer to the generic parameter. A qualified path continues to refer to the package item.

A free function may use a type parameter only in its body, with no occurrence in its parameter or result types. Supply such arguments explicitly, for example `schema::[User]()`, including when taking a function value. Those arguments are retained across package interfaces and specialization; an unused generic definition does not generate an unspecialized executable body.

GoML monomorphizes generic calls. Recursive generic code must produce a limited number of concrete instances and cannot continually change to a new nested type with each recursive call. Constant arguments are subject to the same requirement. Specialization reports a diagnostic after 256 recursive instances of the same function along one call chain or 4096 total instances of one function. Calls that reuse an existing instance do not consume another instance.

<a id="const-generic-parameters"></a>

### Const generic parameters

Type declarations and top-level constants have separate namespaces. When both use the same name, type annotations select the type; a named generic argument selects the type or constant according to the declared parameter kind, including explicit function and method arguments.

Functions, structs, enums, aliases, traits and implementations can declare `const N: usize` alongside type parameters. Type and const parameter names share one namespace and must be unique within a generic parameter list. A const parameter is a value in an expression and an integer argument in a generic application; it cannot be used as an element type. Each concrete argument participates in monomorphization and nominal type identity. Array-length requirements inside struct and enum fields also apply to every concrete type application, including unused signatures, unselected enum payloads, and private fields imported from another package. A trait method implementation must preserve the number, order, and kind (type or const) of its method generic parameters; parameter names may differ.

```goml
struct Buffer[T, const N: usize] {
    values: [T; N],
}

fn first[T, const N: usize](values: [T; N]) -> T {
    values[0]
}

fn count[const N: usize](values: [i32; N]) -> usize {
    N
}

fn use_buffers() -> () {
    let buffer: Buffer[i32, 3] = Buffer { values: [4, 5, 6] };
    let first_value = first(buffer.values);
    let capacity = count::[3](buffer.values);
}
```

A direct length parameter can be inferred from an array argument, the expected type, or an array type equality such as `where [T; N] = [i32; 2]`. Inference does not solve arithmetic equations: for a length expression such as `N + 1`, provide `N` explicitly. Equal length expressions do not make their operands equal either; for example, equal `N * 0` and `M * 0` lengths do not force `N` and `M` to be equal.

Generic arguments are literals or names. Compound integer arguments use braces, such as `Buffer[i32, {2 + 1}]`. Const parameters currently have type `usize`, have no defaults, and take values in `0..=9223372036854775807`. Array repetition accepts them, as in `[value; N]`.

Trait constraints are checked again after generic substitution, including constraints an implementation requires. Negative const arguments and invalid constant arithmetic are rejected even when they do not appear in a function signature. Constant requirements from generic function bodies are kept at call and function-value boundaries, including unused local types, forwarded const arguments and APIs imported from another package. Type-dependent associated constants in array lengths are not supported.

<a id="patterns"></a>

## Patterns

Patterns can be used with `let`, `for`, `match`, `if let` and `while let`, in [match guards](basics.md#match), and as [function](basics.md#top-level-functions) and [closure](basics.md#closure-syntax) parameters. [Destructuring assignment](basics.md#mut-and-assignment) uses the same shapes on its left side.

| Pattern | Example |
| --- | --- |
| variable binding | `value` |
| Wildcard | `_` |
| empty tuple | `()` |
| bool/number/string/character | `true`, `42`, `"ok"`, `'x'` |
| Byte string | `b"GET"`, `br"\d"` |
| constant | `ANSWER`, `config::ANSWER` or `Limits::MAX` |
| Group | `(pattern)` |
| tuple | `(left, right)` |
| partial tuple | `(first, ..)`, `(first, .., last)` |
| Single element tuple | `(value,)` |
| exact structure | `Point { x, y: other }` |
| partial structure | `Point { x, .. }` |
| newtype | `UserId(inner)` |
| Enum unit variant | `Color::Red` or contextual `Red` |
| Enum tuple variant | `Some(value)` or qualified `Option::Some(value)` |
| partial enum tuple variant | `Rect(width, ..)` |
| Enum struct-like variant | `Message::Named { value }` or contextual `Named { value }` |
| Array, Vec, Slice or MutSlice | `[first, second]`, `[first, .., last]` |
| rest binding | `[first, middle @ .., last]` |
| Alias | `whole @ Some(value)` |
| or-pattern | `Color::Red \| Color::Blue` |
| Range | `0..10`, `'a'..='z'`, `..0`, `..=LIMIT`, `100..` |
| Nested pattern | `Ok((key, value))` |

<a id="refutability-and-binding"></a>

### Refutability and binding

`let`, `for`, parameters and destructuring assignments require that the pattern be irrefutable, that is, the type at that position must succeed. `match`, `if let` and `while let` can use refutable patterns:

```goml
let (left, right) = pair;
if let Some(value) = candidate {
    println(value);
}
```

Irrefutability depends on both the type and its subpatterns. Destructuring the only variant of an exhaustive enum with irrefutable subpatterns is irrefutable. Outside the defining module, `#[non_exhaustive]` makes the same pattern refutable. A complete pattern for a fixed-length array with irrefutable elements always matches. The pattern `[first, ..]` can fail on an empty `Vec[T]`.

Variables with the same name cannot be bound repeatedly in the same pattern branch. Each alternative of the or-pattern must be bound to exactly the same set of variables, and the corresponding variables must be of the same type:

```goml
match value {
    Left(shared) | Right(shared) => shared,
}
```

Pattern binding is only visible in the corresponding `let` subsequent scope, `for` / `while let` loop body, `if let` then branch, or `match` branch guard and branch body. In an `if` or `while` let chain, it is also visible to subsequent terms in that chain.

<a id="groups-tuples-structures-and-enumerations"></a>

### Groups, tuples, structures and enumerations

`(pattern)` groups a pattern; `(pattern,)` matches a single-element tuple:

```goml
let (only,) = one_tuple;
```

In a tuple pattern or a tuple-variant pattern, one `..` stands for any number of remaining elements, including none. It can appear at any position. A tuple pattern with `..` needs a type whose element count is already known:

```goml
let (first, ..) = triple;
match shape {
    Rect(width, ..) => width,
    Triangle(.., angle) => angle,
    _ => 0,
}
```

Structure field patterns support abbreviations with the same name:

```goml
let Point { x, y } = point;
```

Struct patterns are exact by default and must list all fields. Unlisted fields can be ignored using the trailing `..`:

```goml
let Point { x, .. } = point;
```

`..` appears at most once in the structure pattern and must be the last item. Duplicate fields, unknown fields, and missing fields without `..` are diagnosed.

The number of constructor parameters of the enumeration pattern must be consistent with the definition. An unqualified variant is resolved from the expected enum type rather than from global uniqueness. For example, `Shared` in a pattern for `First` means `First::Shared` even when `Second::Shared` also exists. If `First` has no `Shared` variant, the compiler reports that error instead of selecting `Second::Shared`. Type aliases and imported enum types participate after normalization. Nested variant payloads supply the expected type for nested patterns.

<a id="fixed-arrays-vec-slice-and-mutslice"></a>

### Fixed arrays, Vec, Slice and MutSlice

Fixed arrays `[T; N]`, `Vec[T]`, `Slice[T]` and `MutSlice[T]` share square-bracket pattern syntax. When a closure parameter has no annotation, later calls can determine the sequence kind and array length before pattern validation. Without `..`, the pattern requires the exact length; with `..`, the prefix and suffix only specify the minimum length:

```goml
match values {
    [] => "empty",
    [only] => "one",
    [first, .., last] => "many",
}
```

A sequence pattern allows at most one rest. It can appear at any position; `name @ ..` binds the elements between the explicit prefix and suffix:

```goml
let values: [i32; 4] = [1, 2, 3, 4];
let [first, middle @ .., last] = values;
```

For fixed arrays, the number of elements must be exactly equal to `N` when rest is omitted; when rest is included, the total number of elements of explicit prefixes and suffixes cannot exceed `N`. In the above example, the type of `middle` is `[i32; 2]`.

When `N` is a const generic parameter whose value is not yet known, array patterns check their required length at each concrete instantiation. A rest-only pattern such as `[rest @ ..]` is irrefutable and preserves `[T; N]`. Patterns requiring a particular length or a nonempty prefix or suffix need a fallback unless the length is known. A named rest remains an array; its length is the original length minus the explicit elements in a matching arm. Shorter instantiations take the fallback and do not evaluate the rest binding.

For `Vec[T]`, `Slice[T]` and `MutSlice[T]`, the binding type of `name @ ..` is read-only `Slice[T]`. For example, `[head, tail @ ..]` requires at least one element, and `tail` is a view rather than a copy in a new `Vec`. Since dynamic sequences may not be long enough, such patterns are usually placed inside a `match`, `if let` or `while let`.

<a id="alias-and-or-pattern"></a>

### Alias and or-pattern

`name @ pattern` binds the entire matched value to `name` while continuing to match the inner pattern:

```goml
match value {
    whole @ Some(inner) => use_both(whole, inner),
    None => fallback(),
}
```

`@` binds more tightly than `|`, so `whole @ A | B` parses as `(whole @ A) | B`. This is usually rejected because the alternatives bind different variables. Parenthesize the or-pattern to make the alias cover all of it:

```goml
whole @ (Left(value) | Right(value))
```

Or-pattern alternatives are tried from left to right and can be nested in tuple, struct, enum, and sequence patterns. A pattern can start with an extra `|`, which lets every alternative of a long or-pattern occupy its own line.

Only the first matching alternative of an or-pattern is selected. If the arm's guard then fails, matching continues with the next arm and the remaining alternatives are not retried:

```goml
match pair {
    (Some(x), _) | (_, Some(x)) if x == 2 => "found",
    _ => "not found",
}
```

When `pair` is `(Some(1), Some(2))`, the result is `"not found"` because the first alternative matches with `x = 1`. Write two arms when each alternative needs its own guard check.

<a id="constant-patterns"></a>

### Constant patterns

A constant pattern matches values equal to the constant. For tuple, array, struct and enum constants, it behaves as if the constant's value were written out as a pattern, so it contributes to exhaustiveness and needs no `PartialEq` implementation:

```goml
const ORIGIN: Point = Point { x: 0, y: 0 };

match point {
    ORIGIN => "origin",
    Point { x: 0, .. } => "vertical axis",
    _ => "elsewhere",
}
```

The value of such a composite constant must be known while the package is checked. Its initializer can use literals, constructors, operators, other constants and compile-time functions from other packages, but not compile-time functions from the same package. A composite constant from another package can be used only if all fields of its structs are visible.

An inherent associated constant with a concrete owner, such as `Limits::MAX`, can also be a pattern. An imported constant that has the same name as a variant of the matched enum is hidden by that variant; use its qualified name.

A byte string pattern matches `Vec[u8]`, `Slice[u8]`, `MutSlice[u8]` and `[u8; N]` values with exactly those bytes. Strings use string literal patterns.

<a id="range-patterns"></a>

### Range patterns

`start..end` does not contain an upper bound, `start..=end` contains an upper bound:

```goml
match character {
    'a'..='z' => "lowercase",
    'A'..='Z' => "uppercase",
    _ => "other",
}
```

Either endpoint can be omitted. `..end` and `..=end` start at the smallest value of the type, and `start..` extends to the largest one:

```goml
const LIMIT: i32 = 100;

match value {
    ..0 => "negative",
    0..LIMIT => "in range",
    LIMIT.. => "too large",
}
```

Both endpoints must be integer or character literals, or [constants](#constant-patterns) with a known value, of the same concrete type. Signed integer endpoints can be negative. The exclusive range requires the lower bound to be strictly less than the upper bound, and the inclusive range requires the lower bound to be less than or equal to the upper bound. Floating point ranges and string ranges are not supported. A standalone `..` in tuples, variants, sequences and structures is a rest, not a range. Write a space between `start..` and a following `=>`, because `..=` is a single token.

<a id="exhaustiveness-and-unreachable-branches"></a>

### Exhaustiveness and unreachable branches

The compiler checks whether `match` is exhaustive for the matched type and gives examples of missing patterns when it is not. The analysis covers bool, enumerations, tuples, structures, fixed arrays, Vec/Slice/MutSlice, integer and character ranges, aliases and or-patterns.

The compiler also warns about patterns that are probably mistakes:

- an arm that can never match, or an or-pattern alternative covered by earlier patterns;
- a range that shares exactly one endpoint value with an earlier range, such as `0..=10` and `10..=20`;
- an irrefutable pattern in an `if let`, `while let` or guard condition, unless later guard terms use the condition as a binding step;
- an unused binding that matches everything and differs from a variant of the matched enum only in case or underscores, such as `green` for `Green`.

Outside the defining module, include an unguarded catch-all for [`#[non_exhaustive]` enums or enums with hidden variants](packages.md#variant-visibility). This rule applies inside nested patterns as well. For example, an outer `Some(_)` can cover the remaining cases of a non-exhaustive payload.

An empty `match` is only valid for types that have no constructible value. Such an exhaustive match has type `never`, even without an expected result type, including matches on tuples, structs, or nonempty arrays containing an uninhabited type:

```goml
enum Never {}

fn absurd(value: Never) -> i32 {
    let unreachable = match value {};
}
```

For [indexed enums](#indexed-enums-gadts), coverage excludes variants whose results contradict the scrutinee type. An `Expr[i32]` in the evaluator above only needs the `Int` arm. A repeated index can rule out every variant. Here `Refl` requires both arguments to be the same type, so `Same[i32, bool]` has no values.

```goml
enum Same[A, B] {
    Refl[X] -> Same[X, X],
}

fn impossible(proof: Same[i32, bool]) -> never {
    match proof {}
}
```

Exhaustive analysis ignores enumeration variants with no value for the payload type and also identifies purely recursive enumerations with no base variant. For example, `enum MaybeNever { Empty, Filled(Never) }` requires only an `Empty` arm; `enum Loop { Next(Loop) }` has no constructible value. This also applies when recursive calls change type arguments, such as `enum Endless[T] { Next(Endless[Vec[T]]) }`.

Guarded arms do not count toward exhaustiveness because a guard may be false; an unguarded arm is usually required afterward. String and floating-point literals cannot enumerate the entire type, and `_` is also usually required when matching these types. In floating-point patterns, `-0.0` and `0.0` are the same value. A named constant whose value is unavailable to coverage analysis does not disable exhaustiveness checking; add a wildcard arm when the remaining patterns cannot prove full coverage.

There are no `ref` or `ref mut` patterns. `mut name` is supported for individual bindings, `dyn Trait` values support variable, wildcard, alias (`name @ _`), and or-patterns composed of these bindings, but cannot be destructured.

<a id="trait-and-impl"></a>

## Trait and impl

<a id="define-traits"></a>

### Define traits

Trait names must be unique within a package, including across source files. Redeclaring a trait cannot replace or erase its earlier methods or associated types. A user-defined trait named `Eq` has its own implementations, including in standalone files. `HashMap` keys still use the builtin `Eq` trait.

Trait method signatures must include parameter names. The first receiver can be written as `self`, which is short for `self: Self`:

```goml
trait Render {
    fn render(self) -> string;
}

trait Convert[T] {
    fn convert(self, fallback: T) -> T;
}
```

A trait may also declare an associated function without a receiver. `Self` is inferred from its arguments or the expected return type:

```goml
trait Decode {
    fn decode(input: string) -> Self;
}

trait Default {
    fn default() -> Self;
}

fn decode_value[T: Decode](input: string) -> T {
    Decode::decode(input)
}

fn default_value[T: Default]() -> T {
    Default::default()
}
```

An impl method must preserve whether the trait declaration has a `self: Self` receiver. Associated functions use static dispatch, cannot be called with method syntax, and do not participate in `dyn` dispatch. A concrete implementation whose first ordinary parameter happens to match its owner type is still an associated function; it does not compete with receiver methods during dot-call selection. If neither arguments nor the expected result determine `Self`, the call is rejected as ambiguous.

In supertrait arguments, `Self` denotes the type satisfying the child bound. For example, `T: Child` with `trait Child: Parent[Self]` implies `T: Parent[T]`. This substitution also applies inside nested arguments and associated type projections.

Traits can have supertraits, generic constraints, and associated types:

```goml
trait Provider: Render {
    type Item: ToString;
    fn get(self) -> Self::Item;
}
```

In a trait method declaration, `Self::Item` refers to that trait's own `Item` when it declares one, even if a supertrait declares the same name. This identity is preserved inside nested types, including `dyn` arguments, associated type bindings, and additional bounds. Bounds on another trait's same-named associated type do not apply.

Associated type projections may be chained when every step is constrained by its declaring trait. For example, `I::IntoIter::Item` projects `IntoIter` from `I`, then projects `Item` from that iterator type. Associated type bounds may be recursive, such as `trait Node { type Next: Node; }`; each finite chain of `Next` projections retains the `Node` bound. Chained projections can appear in signatures and `where` equalities:

```goml
trait IntoIterator where Self::Item = Self::IntoIter::Item {
    type Item;
    type IntoIter: Iterator;
}
```

Generic trait example:

```goml
trait Child[T: ToString]: Parent[T] + Render where T: Eq {
    fn child(self) -> string;
}
```

The standard comparison hierarchy follows the distinction between partial comparison and total equivalence:

```goml
trait PartialEq {
    fn eq(self: Self, other: Self) -> bool;
}

trait Eq: PartialEq {}

trait PartialOrd: PartialEq {
    fn partial_cmp(self: Self, other: Self) -> Option[Ordering];
}

trait Ord: Eq + PartialOrd {
    fn cmp(self: Self, other: Self) -> Ordering;
}
```

`Eq` is a marker trait and has no methods. Equality behavior belongs in `PartialEq`; a total-equivalence type implements `PartialEq` with `fn eq` and adds an empty `impl Eq`. `Eq::eq` and an `eq` method inside `impl Eq` are invalid.

A default method's generic parameters belong to its trait declaration and remain independent of the implementing type's parameters, even when their names match. This also applies to const parameters.

Explicit method generic arguments remain part of specialization even when they appear only in the method body. This applies to method values and default implementations as well as direct calls. Arguments that cannot be inferred from the receiver, arguments, result, or constraints must be supplied explicitly.

Trait methods may provide a default body. An impl may omit such a method and will inherit the default; an explicitly declared impl method overrides it. Default bodies are checked using the trait's generic parameters, predicates, associated types, and `Self`, and remain available across package boundaries:

```goml
trait Named {
    fn name(self) -> string;
    fn describe(self) -> string {
        "named:" + self.name()
    }
}

impl Named for Point {
    fn name(self) -> string {
        "point"
    }
}
```

Trait methods may also declare their own type parameters and constraints:

```goml
trait Convert {
    fn convert[U: ToString](self, fallback: U) -> string;
}
```

The corresponding impl method must have the same method-generic arity, signature, and constraints. Generic trait methods use static dispatch and make the trait unavailable as `dyn`.

<a id="trait-impl"></a>

### Trait impl

```goml
struct Point {
    x: i32,
    y: i32,
}

impl Render for Point {
    fn render(self: Point) -> string {
        self.x.to_string() + "," + self.y.to_string()
    }
}
```

The type parameters of generic impl are written after `impl`:

```goml
impl[T: ToString] Render for Box[T] {
    fn render(self: Box[T]) -> string {
        self.value.to_string()
    }
}
```

Different applications of generic traits are different impl:

```goml
impl Convert[i32] for Token {
    fn convert(self: Token, fallback: i32) -> i32 {
        7
    }
}

impl Convert[string] for Token {
    fn convert(self: Token, fallback: string) -> string {
        "seven"
    }
}
```

Associated types are bound in impl:

```goml
impl Iterator for Counter {
    type Item = i32;

    fn next(self: Counter) -> Option[i32] {
        next_value(self)
    }
}
```

When implementing a trait with supertraits, you also need to provide the impl of the target type for each supertrait. An invalid instantiated const argument cannot establish an overlap or select an implementation. The compiler rejects overlapping impls and enforces the orphan rule: at least one of the trait or the nominal type being implemented must belong to the current package. The target nominal type of inherent impl must belong to the current package.

Ownership follows the declaring package, including declarations in another file of that package, and not merely the module. A transparent alias does not establish ownership. For a generic target, only the outer nominal constructor counts: `Local[foreign::Value]` is local, while `foreign::Wrapper[Local]` is foreign. An `extern type` binding does not make the underlying Go type local; use a locally declared trait or a nominal wrapper.

<a id="inherent-impl"></a>

### Inherent impl

Inherent impls may define methods and constants. Associated type definitions are supported only in trait implementations.

A type may have multiple inherent impls. Members with the same name must have disjoint owner types or impl constraints; parameter and return types do not distinguish overlapping members. Methods and associated constants share the member namespace.

```goml
impl Point {
    fn new(x: i32, y: i32) -> Self {
        Point { x, y }
    }

    fn sum(self: Self) -> i32 {
        self.x + self.y
    }
}
```

A receiver is identified by the first parameter name `self`; an ordinary parameter with the owner type does not make an associated function callable with dot syntax. The associated function without a receiver is called with `Point::new(1, 2)`; the method whose first parameter is the receiver can be called with `point.sum()` or `Point::sum(point)`.

Inherent impl of generic types:

```goml
impl[T] Box[T] {
    fn get(self: Self) -> T {
        self.value
    }

    fn map[U](self: Self, map_fn: (T) -> U) -> Box[U] {
        Box { value: map_fn(self.value) }
    }
}
```

Method type arguments are normally inferred. Write `box_value.map::[string](convert)` when explicit arguments are needed, or `Box::[i32]::map::[string](box_value, convert)` in associated form.

Concrete and nested specializations also support associated constructors, for example `impl Box[f64]` and `impl[T] Box[Vec[T]]`. In `Box::[Vec[string]]::repeated("x")`, the owner argument denotes `Vec[string]`, while the implementation parameter `T` is `string`. Omitting owner arguments creates inference variables; an expected result such as `let value: Box[f64] = Box::empty();` can select a specialization. If several candidates remain, use explicit owner arguments; ambiguous lookup reports a diagnostic.

<a id="method-parsing-and-ufcs"></a>

### Method parsing and UFCS

For specific values, use:

```goml
value.render();
Render::render(value)
```

Cross-package method syntax requires that the trait be in the method scope of the current file:

```goml
use acme::render;
use render::Render;
```

If multiple visible traits define methods with the same name, an expected result type can filter incompatible candidates. For `dyn` results, this includes all trait arguments, associated type bindings, and additional bounds. A method returning `never` remains compatible with any expected result type. This expression conversion does not make nested types such as `Vec[never]` compatible with `Vec[i32]`. If multiple candidates remain, `value.render()` is ambiguous. Use UFCS to explicitly select:

```goml
let a = A::render(value);
let b = B::render(value);
```

Generic trait UFCS uses `::[...]` after the trait name to give the type parameters:

```goml
let number = Convert::[i32]::convert(token, 0);
let text = Convert::[string]::convert(token, "");
```

Trait methods implemented for tuples and function types are available through ordinary method calls as well as UFCS. Type aliases can name these receiver types in associated calls and method values.

Trait implementation and method candidate searches do not retain type bindings from rejected candidates. Reordering otherwise equivalent implementation declarations does not select a different inferred type.

Trait bounds make the corresponding methods available on generic values. Calls through generic bounds use argument types and the expected result to filter same-name candidates, including associated calls through a type parameter. A bound also permits associated calls and method values through the type parameter, such as `T::method()` and `T::method`; methods without receivers still cannot be called through a value. Imported short trait names, renamed imports, and public re-exports retain the defining trait identity in generic bounds and `where` predicates through specialization. Supertraits and associated type bounds also participate in method resolution as implied constraints.

<a id="associated-constants"></a>

### Associated constants

Traits can require constants or provide defaults. A trait cannot give a method and a constant the same name; associated type names belong to a separate namespace. Inherent constants follow method visibility rules; trait implementation constants inherit trait visibility. Read a constant through `Type::NAME`, `Type::[Arguments]::NAME`, or a bound parameter such as `T::NAME`.

```goml
trait Capacity {
    const LIMIT: usize;
    const LABEL: string = "buffer";
}

struct FixedBuffer {}

impl FixedBuffer {
    pub const HEADER: usize = 2;
}

impl Capacity for FixedBuffer {
    const LIMIT: usize = 16;
}

fn capacity[T: Capacity]() -> usize {
    T::LIMIT
}
```

Initializers support literals, constant paths, unary and binary operations, and composite constant construction. A numeric literal can take its type from the declared constant, as in `const LIMIT: u64 = 16;`. Initializers cannot call ordinary functions or methods, refer to runtime statics or contain function values.

Comparisons in initializers must use builtin scalar operations. Equality also allows fixed arrays and tuples whose elements follow that rule. User-defined comparison implementations are never allowed, even when written with operator syntax. Generic comparisons carry this requirement through function and method signatures and are checked after substitution, including across package interfaces. Replacing a trait constant's default also replaces its comparison requirements.

A generic implementation can use its const parameters in the initializer. Non-generic inherent integer constants can also supply array lengths. These forms are not supported:

- trait-associated constants in patterns, such as `FixedBuffer::LIMIT` or `T::LIMIT`; [inherent associated constants](#constant-patterns) are supported
- trait-associated constants in length expressions
- traits with associated constants as `dyn` traits

Constant dependencies are checked after aliases and concrete owner arguments are resolved, across all files in a package and through imported generic constant dependencies. Cycles are rejected; finite dependency chains have no depth cutoff. Trait-qualified access such as `Capacity::LIMIT` needs a context that determines `Self`. When the constant's type does not determine it, use a concrete owner.

<a id="dyn-trait"></a>

## `dyn Trait`

Use `as dyn Trait` to convert a concrete value that satisfies a dyn-safe trait into a trait object:

```goml
trait Display {
    fn show(self) -> string;
}

fn erase[T: Display](value: T) -> dyn Display {
    value as dyn Display
}

fn show_dynamic(value: dyn Display) -> string {
    value.show()
}
```

At conversion, the concrete source type must also satisfy the predicates of every exposed instance method, including inherited methods, so each generated dispatch entry is valid. Calls and method values use this validated evidence for the corresponding dispatch entry; the object does not gain additional trait bounds.

Concrete values are never boxed implicitly when a `dyn Trait` value is expected. Assignments, arguments, returns, branches, constructors, and collection operations must place `as dyn Trait` at the conversion site. Existing `dyn Trait` values can still flow through compatible typed contexts without another conversion. A source expression of type `never` diverges before conversion; the cast also has type `never` and does not require that type to implement the target trait.

Numeric conversion inference first uses type constraints from the complete function body, including uses after the conversion. An inferred numeric literal uses its default type (`isize` or `f64`) when that type satisfies all target bounds. Otherwise, there must be exactly one matching numeric type; multiple matches require an explicit type annotation and are not resolved by impl declaration order.

The `dyn` value supports method syntax, and UFCS can also be used; it can be seen that supertrait methods are also available:

```goml
value.show();
Display::show(value)
```

Associated types are fixed in square brackets and are available to dyn-dispatched method signatures:

```goml
trait Source {
    type Item;
    fn get(self: Self) -> Self::Item;
}

fn read(source: dyn Source[Item = isize]) -> isize {
    source.get()
}
```

Type inference rejects recursive types, including cycles through a trait object’s associated type bindings. A rejected cycle produces a type diagnostic instead of creating a self-referential inference variable. Generic substitution and inference resolution traverse nested type constructors, including trait-object arguments, associated type bindings, and additional bounds.

Generic traits accept positional type arguments before associated type bindings, such as `dyn Consumer[string, Error = IoError]`. Every required generic argument must be supplied, and every associated type must be bound exactly once. Positional arguments after the first `Name = Type` binding are rejected:

```goml
trait Consumer[T] {
    fn consume(self, value: T) -> string;
}

fn send(value: dyn Consumer[string]) -> string {
    value.consume("hello")
}
```

Combine dyn-safe traits with `+` to expose their methods through one object. The concrete value must implement every bound with the specified arguments and associated types:

```goml
trait Close {
    fn close(self) -> ();
}

fn erase[T: Consumer[string] + Close](value: T) -> dyn Consumer[string] + Close {
    value as dyn Consumer[string] + Close
}

fn finish(value: dyn Consumer[string] + Close) -> string {
    let result = value.consume("done");
    value.close();
    result
}
```

Supertrait methods remain available. A dyn type also satisfies generic constraints for its primary, additional, and inherited trait bounds, provided the trait arguments match. Calls from generic code preserve dynamic dispatch. Generic function values also retain associated type bindings when specialized with dyn arguments. Methods supplied by blanket implementations are also available when the object's exposed bounds satisfy the implementation requirements. If different component traits provide the same method name, use UFCS to choose the trait, for example `A::render(value)` or `B::render(value)`. For a generic trait, use `Consumer::[string]::consume(value, "hello")`.

The order of bounds does not change the object type: `dyn A + B` and `dyn B + A` are compatible. Repeating a trait name is rejected, even with different generic arguments. Supertrait paths must agree on a trait's generic arguments. A child trait's method takes precedence over a method inherited from its parent; unrelated methods with the same name require UFCS.

An inherited associated type with a unique name may be bound on the child, for example `dyn Child[Item = isize]`, or on its declaring trait with `dyn Child + Parent[Item = isize]`. When different parent traits declare the same associated type name, bind each on its declaring trait, such as `dyn Child + A[Item = isize] + B[Item = string]`.

Current dyn-safe conditions:

- Each method must have a first receiver parameter of exactly type `Self`;
- Direct `Self` cannot appear in other parameters or return types, including inside nested `dyn` arguments, associated type bindings, or additional bounds; a bound projection such as `Self::Item` is allowed;
- Methods cannot declare type or effect parameters.
- Traits cannot declare associated constants or associated effects.
- Supertrait arguments cannot contain `Self` directly; associated type projections such as `Self::Item` may use the object's bindings;
- Every component trait and supertrait must satisfy these rules.

Current limitations:

- Integer const arguments such as `dyn Fixed[4]` are not supported in dyn argument lists;
- Conversion from one dyn object type to another, including dropping a bound, is not supported;
- Destructuring patterns on `dyn Trait` are not supported; binding and wildcard patterns, including alias and or-pattern wrappers, are supported.
