<a id="compile-time-evaluation-and-derive"></a>

# Compile-time evaluation and derive

[English](metaprogramming.md) | [简体中文](metaprogramming.zh-CN.md)

[GoML language guide](../goml.md)

Language rules for compile-time evaluation, attributes, and programmable derive. Compiler implementation details are covered in [compile-time evaluation architecture](../comptime.md).

On this page: [Compile-time evaluation](#compile-time-evaluation), [Caller locations](#caller-locations), [Attributes and derive](#attributes-and-derive).

<a id="compile-time-evaluation"></a>

## Compile-time evaluation

`comptime { expression }` requires the expression to be evaluated while the current package is compiled. Its static type is the type of the inner expression, and the compiler replaces it with an equivalent ordinary value before Core lowering:

```goml
#[comptime]
fn factorial(value: isize) -> isize {
    if value < 2 {
        1
    } else {
        value * factorial(value - 1)
    }
}

const SIX: isize = factorial(3);

fn table() -> [isize; 4] {
    comptime {
        [factorial(1), factorial(2), factorial(3), factorial(4)]
    }
}
```

`#[comptime]` marks a non-generic free function or concrete implementation method as compile-time-capable. The function remains callable at runtime. A concrete implementation may apply a generic trait to fixed type or const arguments; each trait application retains its own method identity and compile-time capability. A compile-time call may call other `#[comptime]` free functions, the builtin operations listed below, or the `compile_error(string) -> never` intrinsic. The compiler validates the complete body of every marked function, including branches not taken by a particular invocation. Attributes with arguments, duplicate attributes, generic functions or implementations, extern functions, and other declarations are rejected.

A top-level constant initializer is an implicit compile-time context, so `const SIX: isize = factorial(3);` and an initializer wrapped in `comptime { ... }` are equivalent. A top-level constant may produce a recursively immutable tuple, fixed array, struct, or enum in addition to scalar values. A `comptime` expression in ordinary code supports the same reifiable value shapes.

Compile-time evaluation supports concrete [indexed enums](types.md#indexed-enums-gadts). Only variants whose result matches the concrete indices contribute to the layout. Each reachable variant must have a finite layout and all its type parameters must be recoverable from its result. This excludes reachable existential payloads. Here `Literal[i32]` has only the `Number` variant, and `ANSWER` evaluates to `42`.

```goml
enum Literal[T] {
    Flag(bool) -> Literal[bool],
    Number(i32) -> Literal[i32],
}

#[comptime]
fn get_number(value: Literal[i32]) -> i32 {
    match value {
        Number(n) => n,
    }
}

const ANSWER: i32 = get_number(Number(42));
```

Compile-time code may use:

- local bindings and assignment
- blocks, `if`, `match`, `while`, `loop` and a restricted `for`
- `break`, `continue` and `return`
- recursion and direct calls
- integer conversion methods, integer `to_string()` and the supported operators
- the deterministic string methods `len`, `byte_len`, `get`, `byte_get`, `byte_slice`, `is_char_boundary`, `starts_with`, `ends_with` and `contains`

A compile-time `for` accepts only a fixed array or the builtin `isize` ranges `start..end` and `start..=end`. Its source and range endpoints are evaluated once, and its pattern must be irrefutable.

String indexes and slices use byte offsets and reject positions that are not UTF-8 character boundaries.

Integer formatting accepts signed and unsigned 8-, 16-, 32- and 64-bit values, including `byte`, `isize` and `usize`, and produces decimal text that preserves the full range. Only the builtin `ToString` implementation is available; a user trait with the same short name does not become a compile-time intrinsic. For example, `const BITS: u64 = 18446744073709551615; const MASK: string = BITS.to_string();` evaluates without runtime formatting.

Compile-time code cannot capture a surrounding runtime parameter or local. Within one evaluation it supports closures, function parameters and indirect calls, including shared mutable captures.

**Methods and dynamic dispatch.** Concrete `#[comptime]` methods support static calls and dynamic dispatch through local implementations:

- Method values can be stored, passed and called inside one evaluation, with the same capability checks and trait selection as direct calls.
- Dynamic dispatch keeps all additional and inherited trait bounds, including their type arguments.
- Same-name methods stay distinct: method syntax prefers the child trait's method, and UFCS selects the named declaring trait.
- Every component implementation must be local, and its methods must be marked `#[comptime]`.

**References and vectors.** `Ref` supports `new`, `get` and `set`. `Vec` supports `new`, `with_capacity`, `from_array`, `get`, `set`, `push`, `len`, `is_empty`, `clear` and `truncate`. These operations keep the ordinary aliasing and bounds checks.

**Generic data.** Concrete instances of generic structs and enums substitute their field and payload types recursively, including nested references, vectors, callbacks and dynamic trait arguments. Function values, dynamic objects, references and vectors cannot escape as runtime constants.

**Not supported:** generic compile-time functions and implementations, general iterators, floating-point computation, `HashMap`, channels, goroutines, extern calls, host I/O, environment access, time, randomness, network access, general type reflection, arbitrary declaration generation and general type-level computation. The constrained programmable derive interface described below is the only reflection and code-generation facility.

Compile-time value types must have finite structural layouts. Recursive type layouts, including recursion through `Ref`, `Vec`, or function signatures, are not supported and produce a compile error. Finite nested instantiations of the same generic type are supported. Type expansion also has deterministic depth and visited-node limits; exceeding either limit produces a diagnostic instead of terminating the compiler.

`compile_error` is accepted only in a `#[comptime]` function, a `comptime` block, or a top-level constant initializer. The same context restriction applies when referring to it as a function value. Derive-only functions and intrinsics may likewise be referenced only from derive handlers; storing a callable in a local, tuple, or closure does not remove its restriction. Ordinary `#[comptime]` functions remain usable as runtime function values. It terminates compile-time evaluation with its message. If runtime execution of a `#[comptime]` function reaches it, the program traps:

```goml
#[comptime]
fn checked_size(value: isize) -> isize {
    if value < 0 {
        compile_error("size must be non-negative")
    } else {
        value
    }
}
```

A block that returns, breaks, or continues before reaching its end retains its `never` type during compile-time evaluation. Such a block may initialize a typed binding or appear in a branch or assignment; the initializer exits before pattern binding occurs. Unreachable code still undergoes compile-time capability checking.

Failures include the compile-time call stack and source locations. Evaluation uses deterministic instruction, call-depth, temporary-value-node, temporary-memory, and final-value-size limits. Exceeding a limit is a compile error; no wall-clock timeout participates in the language semantics. Successful direct calls are memoized within one evaluation. Memoization is not observable because compile-time code has no user-visible side effects.

Public `#[comptime]` functions can be called from another package. The defining package's interface contains verified compile-time IR for the public entry and the private compile-time helpers and constants it reaches. Public compile-time constant values are also exported. A compile-time body or value change affects the interface hash; source formatting, local names, and source locations do not. The exception is a location used as a value: when a public constant or an exported compile-time body contains a [caller location](#caller-locations), moving that call changes the hash. A downstream package needs only the dependency interface for checking and evaluation.

A compile-time function can receive a struct with hidden fields from another package, pass it to another function, and read or pattern-match fields visible to the caller. For example, `comptime { api::make().shown }` can produce the value of a public field. A final value containing hidden fields from another package cannot currently be reified.

Compile-time integer evaluation uses the same fixed-width, wrapping representation as generated runtime code. Division by zero, a negative shift count, and an out-of-bounds index fail compilation. Signed minimum divided by `-1` yields the signed minimum, and its remainder is zero. Narrowing conversions retain the low bits of the destination width; widening a signed source sign-extends before conversion to the destination signedness. The CTIR target specification is part of its semantic hash. `isize` and `usize` currently use the 64-bit Linux amd64 toolchain target width.

Compile-time indexing with `value[index]` supports fixed arrays and vectors. It evaluates the receiver before the index, exactly once each. Vector reads observe mutations through aliases. Invalid indexes produce compile-time diagnostics.

At runtime, integer addition, subtraction, and multiplication use the same fixed-width wrapping representation. Integer division or remainder by zero terminates the current process with the generated Go runtime failure. Integer conversion methods use the same narrowing, sign-extension, and signedness rules as compile-time evaluation.

<a id="caller-locations"></a>

## Caller locations

`#[track_caller]` lets a function read the source location of its caller. Inside such a function, [`std::location::current()`](../stdlib.md#source-locations) returns the location of the call instead of its own location:

```goml
use std::location;

#[track_caller]
fn require(condition: bool, message: string) -> () {
    if !condition {
        println(location::current().to_string() + ": " + message)
    }
}

#[track_caller]
fn require_positive(value: isize) -> () {
    require(value > 0, "expected a positive value")
}

fn main() -> () {
    require_positive(-1);
}
```

The program reports the call in `main`, because a tracked function that calls another tracked function forwards the location it received. A function without the attribute does not forward it: tracked calls in its body report their own position.

- The attribute does not change the function type, its arguments or its displayed signature.
- `f()` and `package::f()` report the start of the path. `value.method()` reports the start of `method`. Lines and columns start at one, and columns count Unicode scalar values.
- Closures inside a tracked function forward the location that function received.
- A tracked function used as a value keeps its declared type. Calls through that value report the place where the function was named.
- A tracked `#[comptime]` function follows the same rules in constants and `comptime` blocks. A `comptime` block inside a tracked runtime function reports its own position.

The attribute is valid on functions and inherent methods and takes no arguments. It is rejected on trait methods and their implementations, `extern` functions, `main` and functions marked with `#[test]`, `#[test_case]`, `#[comptime_derive]` or a Go export attribute.

<a id="attributes-and-derive"></a>

## Attributes and derive

User source code supports deriving `ToString`, `Debug`, `PartialEq`, `Eq`, `PartialOrd`, `Ord`, `Hash`, and `Default` for structures and enumerations, including generic types. `Serialize` and `Deserialize` are also available after importing them from `std::serde` or a re-exporting format package:

```goml
use std::cmp;
use cmp::{Ord, PartialOrd};

#[derive(ToString, Debug, PartialEq, Eq, PartialOrd, Ord, Hash, Default)]
struct Key {
    name: string,
    version: i32,
}

#[derive(ToString, Debug, PartialEq, Eq, PartialOrd, Ord, Hash, Default)]
enum Entry[T, Marker] {
    Empty,
    Value(Vec[T]),
}
```

All fields or variant payloads used by a derive must support that trait. A `ToString` variant template only uses the fields referenced by its placeholders. For a generic definition, the generated impl constrains each distinct participating field or payload type that mentions a type parameter. An unused phantom parameter receives no constraint. Compiler-owned runtime, intrinsic, and lang-item attributes remain unavailable to ordinary projects. User projects may use the `go_ffi`, `go_type`, `go_method` and `go_interface` attributes described in [Go FFI](../ffi/bind-go.md#go-ffi).

The prelude derives are supplied by verified handlers in the toolchain's builtin sources. They are not hard-coded code generators in the compiler. The `PartialOrd` and `Ord` traits themselves live in `std::cmp`; import that package when using their derives, and import the traits for unqualified bounds and method calls. Standard-library and third-party derives use the same handler and artifact mechanism, but they are not added to the prelude: import the trait or its package before using the derive name.

[Indexed enums](types.md#indexed-enums-gadts) support the builtin derives. A variant parameter that is a complete result argument translates to the corresponding enum parameter in generated bounds. For example, the `Custom` field below requires `T: ToString` in the generated implementation. The `Int` field has a concrete type.

```goml
#[derive(ToString)]
enum Value[T] {
    Int(i32) -> Value[i32],
    #[to_string("{value}")]
    Custom[X] { value: X } -> Value[X],
    Empty,
}

fn main() -> () {
    let v: Value[bool] = Custom { value: true };
    println(v.to_string());
}
```

The example prints `true`. Changing the binder to `Custom[X: ToString]` lets the method use the variant's bound inside the match arm. In that case the generated implementation also works for `Empty` at an index that does not implement `ToString`. A parameter nested inside an index or hidden by a variant cannot appear in an implementation bound. The generated method must be able to prove the required trait inside the arm.

The marker derive `Eq` requires field types expressible in the implementation scope. Comparing two hidden payloads also requires proof that their types agree. For `Default`, the first variant must be constructible for every index covered by the implementation. Custom and library derive handlers currently require implicit results on all variants.

Derived `ToString` formats an enum with its type name, variant name, and payload by default. A variant can replace its entire output with a string template:

```goml
#[derive(ToString, Debug)]
enum Status {
    #[to_string("ready")]
    Ready,
    #[to_string("retry after {0}s")]
    Retry(isize),
    #[to_string("failed: {message}")]
    Failed { code: isize, message: string },
    Unknown,
}
```

`Status::Ready.to_string()` returns `"ready"`, `Status::Retry(3).to_string()` returns `"retry after 3s"`, and `Status::Unknown.to_string()` retains `"Status::Unknown"`. Named payloads use `{field}`; tuple payloads use zero-based canonical decimal indexes such as `{0}`. `{{` and `}}` produce literal braces. Ordinary and raw string literals are accepted, including empty strings and Unicode text. A template may omit any or all payload fields. Referenced fields are converted once each, in declaration order, and repeated placeholders reuse the converted string. Only referenced fields require `ToString`; generic predicates also retain the requirements of every uncustomized variant. String payloads are inserted directly.

A `to_string` attribute requires exactly one positional string literal and may occur once per variant. Duplicate attributes, invalid arguments, unmatched braces, unknown fields, and out-of-range tuple indexes are compile-time errors located at the attribute or its template argument. When deriving `ToString`, placing this attribute on an enum, struct, or payload field is an error. Templates do not support implicit `{}` placeholders, expressions, format specifiers, callbacks, or automatic case conversion. They are interpreted by the `ToString` derive, independently of `Debug` and `serde(rename)`, and do not generate string parsing or require unique outputs. More complex formatting uses a handwritten `impl ToString`.

Derived `Debug` provides `Debug::debug(value)` and the `.debug()` method. It formats structs with their type and field names and enums with their type and variant names. Primitive field values use their ordinary textual representation, while nested values recursively use `Debug`. Every field type must implement `Debug`; see [output and string conversion](prelude.md#output-and-string-conversion) for the builtin implementations.

`PartialEq` compares struct fields in declaration order and compares enum variants and payloads structurally. `Eq` generates only the marker implementation and does not implicitly derive `PartialEq`. The usual total-equivalence spelling is therefore `#[derive(PartialEq, Eq)]`.

`PartialOrd` and `Ord` use lexicographic field order. Enum variants are ordered by declaration order, followed by their payload fields. `PartialOrd` immediately propagates `None`; `Ord` returns a definite `Ordering`. Neither derive implicitly generates its supertraits, so the usual total-order spelling is `#[derive(PartialEq, Eq, PartialOrd, Ord)]`.

`Hash` combines fields in declaration order and includes the position of the variant in the enum declaration. It can be derived independently, although hash-map keys still require both `Eq` and `Hash`.

<a id="enum-derives"></a>

### Enum derives

`Default` initializes each struct field with `Default::default()`. For an enum, mark the desired variant with `#[default]`. With no marker the first declared variant remains the default. Only the selected variant's fields need `Default`, including tuple and named fields. Empty enums, duplicate markers and arguments to the marker are rejected when deriving `Default`.

```goml
#[derive(Default, IsVariant, IntoVariant)]
enum Job[T] {
    Output(T),
    Progress { done: u64, total: u64 },
    #[default]
    Idle,
}

fn completed(job: Job[string]) -> Option[string] {
    job.into_output()
}

fn counters(job: Job[string]) -> Option[(u64, u64)] {
    job.into_progress()
}
```

`Default::default()` for `Job[T]` returns `Idle` for any `T`. `IsVariant` generates a public predicate such as `job.is_idle()` for each variant. `IntoVariant` generates public methods that return `None` on a mismatch. A match returns `Some(())` for an empty payload, `Some(value)` for one field or a tuple wrapped in `Some` for multiple fields. Tuple elements follow field declaration order even for named payloads. Method names use snake case, so `HTTPServer` yields `is_http_server` and `into_http_server`.

For enums with only unit variants, `EnumIter` generates `variants() -> [Self; N]` in declaration order and `EnumCount` generates `count() -> isize`. For a nonempty unit-only enum, `EnumValue` generates `value(self) -> T` and `from_value(value: T) -> Option[Self]`. Here `T` is the [discriminant type](types.md#discriminants-and-integer-conversion). Unknown codes produce `None`. `EnumIter` and `EnumValue` reject variants marked `pub(module)` or `#[construct(module)]`. `IsVariant` and `IntoVariant` also reject `pub(module)` variants. Generated names must be unique. For example, deriving `IsVariant` on both `HTTPServer` and `HttpServer` in the same enum would generate `is_http_server` twice.

<a id="programmable-derive"></a>

### Programmable derive

A dependency package may export a compile-time derive handler:

```goml
package labels;

pub trait Label {
    fn label(self: Self) -> string;
}

#[comptime_derive(Label)]
pub fn derive_label(input: DeriveInput) -> DeriveOutput {
    let output = derive_output_new(input, "Label");
    let params = meta_param_list_new();
    meta_param_list_push(params, "self", derive_target_type(input));
    let body = meta_expr_string(derive_item_name(input));
    let method = meta_method("label", params, meta_type_call_site("string"), body);
    derive_output_add_method(output, method);
    output
}
```

Another package applies the handler through an imported package path:

```goml
use alice::labels as labels;
use labels::Label;

#[derive(Label)]
struct User {
    name: string,
}

#[derive(labels::Label)]
struct Group {
    name: string,
}
```

A public `#[comptime_derive(Name)]` handler exports the derive name `Name`, independently of its implementation function name. Export names are unique within one package and cannot contain `::`. Private named handlers can be used in their own package; `pub` is required to import a handler from another package. Private unnamed `#[comptime_derive]` functions can remain implementation helpers. The unnamed public form remains available and exports the handler function's short name.

Derive names have their own namespace, but ordinary `use` declarations populate it alongside the type and trait namespaces. For example, after `use std::serde;`, `use serde::Serialize;` makes both the `Serialize` trait and a derive export named `Serialize` available as `Serialize`, so `#[derive(Serialize)]` works without another import form. An import alias applies to both namespaces: `use serde::Serialize as DataSerialize;` permits `#[derive(DataSerialize)]`. A package import permits the qualified spelling `#[derive(serde::Serialize)]`. Public re-exports preserve the derive handler's definition identity, so facade packages can use `pub use` to expose a standard-library or third-party derive without copying its implementation.

Handlers can also be defined and used in the same package, including across source files. The compiler prepares the package's compile-time functions before expanding derives. The preparation pass cannot use methods or types that depend on that expansion; such cycles produce a diagnostic. Local derive names take precedence over imported derive names.

The generation API includes:

| Capability | Builders |
| --- | --- |
| Closures and function types | `meta_expr_closure(params, body)`, `meta_type_function(params, result)`, `meta_expr_invoke(function, args)` |
| Qualified generic member calls | `meta_expr_type_member(owner_type, member, member_type_args, args)` |
| Multiple implementations | `derive_output_merge(output, additional_output)` |
| Associated items | `derive_output_add_associated_type(output, name, type)`, `derive_output_add_constant(output, name, type, value)` |
| Generated trait structure | `derive_output_add_trait_supertrait(trait, name)`, `derive_output_add_trait_associated_type(trait, name)`, `derive_output_add_trait_associated_type_bound(trait, name, bound)` |
| Trait parameters and equalities | `derive_output_set_trait_arguments(output, args)`, `derive_output_add_equality(output, lhs, rhs)` |
| Private helper declarations | `derive_output_add_function(output, method)`, `derive_output_add_struct(output, name, fields)`, `derive_output_add_type_alias(output, name, type)` |
| Structured attribute syntax | `meta_attribute_argument_type(attribute, index)`, `meta_attribute_argument_expr(attribute, index)` |
| Source locations | `derive_span(input)`, `derive_field_span(input, index)`, `derive_variant_field_span(input, variant, field)`, `meta_attribute_span(attribute)`, `meta_attribute_argument_span(attribute, index)` |
| Precise diagnostics | `derive_error_at(attribute, message)`, `derive_error_at_argument(attribute, index, message)`, `derive_error_span(span, message)` |

`meta_expr_closure` takes a `MetaParamList`; `meta_type_function` takes a `MetaTypeList`. Helper structs take a `MetaParamList` of field names and types. Use `derive_fresh_name` for helper names. Associated constants use the same expression restrictions as handwritten associated constants. `derive_set_span(span)` assigns the given location to subsequently generated syntax.

Generated trait supertraits and associated-type bounds resolve in the handler package. Use the corresponding `derive_output_add_trait_call_site_supertrait` or `derive_output_add_trait_call_site_associated_type_bound` form when the name belongs to the deriving file.

Structured attribute access preserves named and positional arguments, nested delimiters, and raw strings. Argument value kinds include `ident`, `path`, `string`, `bool`, `integer`, `float`, `char`, and `syntax`. Type and expression accessors validate a single type or expression and resolve names at the derive use site. For example, `#[config(priority = 10, extras = Option[State], callback = make_callback(2))]` has three arguments. Definition-site member builders qualify relative type owners such as `Rule::regex`; explicit call-site builders retain the deriving file's scope.

Static inherent methods can be used as function values: `let callback = Parser::parse;`. Their resolved signature supplies the function value's parameters and return type; generic method values still need enough context to infer their type arguments.

The standard library provides [serialization derives](../stdlib.md#serde-and-json) through `std::serde`. For tree traversal, `std::visit` provides three derives that can be used separately or together on the same type.

| Derive | Trait selection | Generated methods |
| --- | --- | --- |
| [`Visitor`](../stdlib.md#tree-visitors) | `#[visitor(AstVisitor)]` | `accept` and `walk` visit nodes |
| [`TryVisitor`](../stdlib.md#fallible-visitors) | `#[try_visitor(Check)]` | `try_accept` and `try_walk` propagate the first error |
| [`Mapper`](../stdlib.md#rewriting-trees-with-mapper) | `#[mapper(AstMapper)]` | `map` and `map_children` return rewritten nodes of the same type |
| [`Reducer`](../stdlib.md#reductions-folds-and-paired-traversals) | `#[reducer(Summary)]` | `reduce` and `reduce_children` combine child summaries |
| [`Folder`](../stdlib.md#reductions-folds-and-paired-traversals) | `#[folder(Summary)]` | `fold` and `fold_children` combine child summaries |
| [`TryMapper`](../stdlib.md#fallible-and-endomorphic-rewriting) | `#[try_mapper(Check)]` | `try_map` and `try_map_children` return `Result` rewrites |
| [`Endo`](../stdlib.md#fallible-and-endomorphic-rewriting) | `#[endo(Rewriter)]` | `endo` and `endo_children` perform optional replacements |
| [`MapReducer`](../stdlib.md#fallible-and-endomorphic-rewriting) | `#[map_reducer(Summary)]` | `map_reduce` returns a rewritten node and summary |
| [`Visitor2`](../stdlib.md#reductions-folds-and-paired-traversals) | `#[visitor2(Compare)]` | `accept2` and `walk2` compare two trees |
| [`Mapper2`](../stdlib.md#reductions-folds-and-paired-traversals) | `#[mapper2(Merge)]` | `map2` and `map2_children` rewrite two trees |
| [`Reducer2`](../stdlib.md#reductions-folds-and-paired-traversals) | `#[reducer2(Summary)]` | `reduce2` combines paired child summaries |
| [`MapReducer2`](../stdlib.md#reductions-folds-and-paired-traversals) | `#[mapreducer2(Summary)]` | `map_reduce2` rewrites and combines paired trees |
| [`Folder2`](../stdlib.md#reductions-folds-and-paired-traversals) | `#[folder2(Summary)]` | `fold2` combines paired child summaries |

A qualified custom derive must have the form `package_alias::export_name`, where `package_alias` is introduced by a `use` in the same source file. A bare library derive must be explicitly imported. Unimported canonical package paths and handlers visible only through a transitive dependency are rejected. If two explicit imports or a prelude derive and an explicit import provide the same bare name, the compiler reports ambiguity and requires a qualified name or import alias.

`#[comptime_derive]` and `#[comptime_derive(Name)]` are valid only on non-generic free functions. A public or named handler must have the exact signature `(DeriveInput) -> DeriveOutput`. Private functions with the unnamed attribute are compile-time-only helpers and are included in the interface when reachable from a public handler. A derive handler may call those helpers and ordinary `#[comptime]` functions, but it cannot be called from runtime code or ordinary value `comptime`. Derive handlers are not exported as runtime functions.

The compiler resolves imported handlers from already compiled dependency interfaces and prepares local handlers before expanding the current package. Reusable handlers and their generated traits may live in a separate package. The target may be a generic struct or enum; the generated impl inherits its type parameters. Explicit owner arguments also specialize static inherent methods whose parameter and return types do not mention those arguments, for example `Record::[string]::type_name()`. `derive_output_add_predicate` and `derive_output_add_call_site_predicate` add the bounds required by generated methods.

The input reflection operations are:

```text
derive_item_name(input) -> string
derive_item_kind(input) -> isize
derive_generic_count(input) -> isize
derive_generic_name(input, index) -> string
derive_generic_is_const(input, index) -> bool
derive_field_count/name/type(...)
derive_variant_count/name(...)
derive_variant_kind(input, variant) -> isize
derive_variant_field_count/name/type(...)
derive_attribute_count/name/text(...)
derive_field_attribute_count/name/text(...)
derive_variant_attribute_count/name/text(...)
derive_variant_field_attribute_count/name/text(...)
derive_attribute(input, index) -> MetaAttribute
derive_field_attribute(input, field, index) -> MetaAttribute
derive_variant_attribute(input, variant, index) -> MetaAttribute
derive_variant_field_attribute(input, variant, field, index) -> MetaAttribute
derive_target_type(input) -> MetaType
derive_fresh_name(input, prefix) -> string
```

`derive_item_kind` returns zero for a struct and one for an enum. `derive_variant_kind` returns zero for a unit variant, one for a tuple variant, and two for a struct-like variant. The count operation for a nested attribute takes the owner indexes; its name and text operations take one additional attribute index. Field operations require a struct, while variant operations require an enum. Invalid kinds and indexes are compile-time errors at the `#[derive(...)]` site. Attributes may be attached to struct fields, enum variants, and tuple or named variant fields. `name` returns the attribute name and `text` returns its complete source spelling.

The structured attribute handle exposes `meta_attribute_name`, `meta_attribute_text`, `meta_attribute_has_argument_list`, `meta_attribute_argument_count`, `meta_attribute_argument_kind`, `meta_attribute_argument_name`, `meta_attribute_argument_value_kind`, and `meta_attribute_argument_text`. Argument kind is a literal or syntax kind listed above, or `named`. Named arguments use `name = value`, where the value may also be a number, boolean, nested type, or expression. `argument_name` returns the left-hand name, `argument_value_kind` describes the right-hand value, and `argument_text` returns its decoded value.

The structured output API provides opaque `MetaSpan`, `MetaAttribute`, `MetaType`, `MetaExpr`, `MetaPattern`, `MetaArm`, `MetaBlock`, `MetaParamList`, `MetaGenericList`, `MetaMethod`, and list handles. Constructors use the `meta_type_*`, `meta_expr_*`, `meta_pattern_*`, `meta_arm*`, `meta_block_*`, `meta_param_list_*`, and `meta_generic_list_*` families. `meta_method` creates a concrete method; `meta_method_generic` creates a method with explicit type parameters and bounds. A handler starts with one trait impl with `derive_output_new` or `derive_output_new_call_site`, or one inherent impl with `derive_output_inherent`. It then adds predicates and methods and returns that output. `derive_output_add_method` preserves private visibility for inherent methods and normal trait visibility for trait implementations. `derive_output_add_public_method` exports an inherent method and rejects trait output.

For example, a handler in a separate package can generate a public static method:

```goml
#[comptime_derive(TypeName)]
pub fn type_name(input: DeriveInput) -> DeriveOutput {
    let output = derive_output_inherent(input);
    derive_output_add_public_method(
        output,
        meta_method(
            "type_name",
            meta_param_list_new(),
            meta_type_call_site("string"),
            meta_expr_string(derive_item_name(input)),
        ),
    );
    output
}
```

The builder operations are:

```text
meta_type_named(input, name) -> MetaType
meta_type_call_site(name) -> MetaType
meta_type_list_new() -> MetaTypeList
meta_type_list_push(list, type) -> ()
meta_type_tuple(list) -> MetaType
meta_type_apply(type, arguments) -> MetaType
meta_type_array(element, length) -> MetaType
meta_type_projection(type, associated_name) -> MetaType
meta_type_kind/name(type) -> string
meta_type_argument_count/argument(type, index...) -> isize | MetaType
meta_type_tuple_count/tuple_item(type, index...) -> isize | MetaType
meta_type_array_length/array_element(type) -> isize | MetaType
meta_type_function_parameter_count/parameter(type, index...) -> isize | MetaType
meta_type_function_return(type) -> MetaType
meta_type_contains_generic(input, type) -> bool
meta_type_equal(left, right) -> bool

meta_expr_var(name) -> MetaExpr
meta_expr_unit/bool/isize/string/char(value...) -> MetaExpr
meta_expr_integer(text, type) -> MetaExpr
meta_expr_variant_discriminant(input, variant) -> MetaExpr
meta_expr_field(value, name) -> MetaExpr
meta_expr_index(value, index) -> MetaExpr
meta_expr_unary(operator, value) -> MetaExpr
meta_expr_binary(operator, left, right) -> MetaExpr
meta_expr_call(input, name, arguments) -> MetaExpr
meta_expr_call_site(name, arguments) -> MetaExpr
meta_expr_trait_call(input, trait_name, method_name, arguments) -> MetaExpr
meta_expr_method_call(receiver, name, arguments) -> MetaExpr
meta_expr_constructor(name, arguments) -> MetaExpr
meta_expr_target_constructor(input, variant, arguments) -> MetaExpr
meta_expr_tuple/array(elements) -> MetaExpr
meta_expr_field_list_new() -> MetaExprFieldList
meta_expr_field_list_push(list, name, value) -> ()
meta_expr_struct(input, name, fields) -> MetaExpr
meta_expr_struct_call_site(name, fields) -> MetaExpr
meta_expr_target_struct(input, fields) -> MetaExpr
meta_expr_if(condition, then, else) -> MetaExpr
meta_expr_while(condition, body) -> MetaExpr
meta_expr_match(value, arms) -> MetaExpr
meta_expr_cast(value, type) -> MetaExpr
meta_expr_return(value) -> MetaExpr
meta_expr_try(value) -> MetaExpr
meta_expr_list_new() -> MetaExprList
meta_expr_list_push(list, expression) -> ()

meta_pattern_wild() -> MetaPattern
meta_pattern_bind(name) -> MetaPattern
meta_pattern_unit/bool/isize/string/char(value...) -> MetaPattern
meta_pattern_tuple/array(patterns) -> MetaPattern
meta_pattern_constructor(name, patterns) -> MetaPattern
meta_pattern_target_constructor(input, variant, patterns) -> MetaPattern
meta_pattern_field_list_new() -> MetaPatternFieldList
meta_pattern_field_list_push(list, name, pattern) -> ()
meta_pattern_struct(name, fields, has_rest) -> MetaPattern
meta_pattern_target_struct(input, fields, has_rest) -> MetaPattern
meta_pattern_alias(name, pattern) -> MetaPattern
meta_pattern_or(patterns) -> MetaPattern
meta_pattern_range(start, end, inclusive) -> MetaPattern
meta_pattern_list_new() -> MetaPatternList
meta_pattern_list_push(list, pattern) -> ()
meta_arm(pattern, expression) -> MetaArm
meta_arm_guarded(pattern, guard, expression) -> MetaArm
meta_arm_list_new() -> MetaArmList
meta_arm_list_push(list, arm) -> ()

meta_block_new() -> MetaBlock
meta_block_let(block, name, value) -> ()
meta_block_let_mut(block, name, value) -> ()
meta_block_let_mut_typed(block, name, type, value) -> ()
meta_block_let_typed(block, name, type, value) -> ()
meta_block_let_pattern(block, pattern, value) -> ()
meta_block_assign(block, target, value) -> ()
meta_block_expr(block, expression) -> ()
meta_block_finish(block, tail) -> MetaExpr
meta_block_finish_unit(block) -> MetaExpr
meta_param_list_new() -> MetaParamList
meta_param_list_push(list, name, type) -> ()
meta_generic_list_new() -> MetaGenericList
meta_generic_list_push(list, name) -> ()
meta_generic_list_add_bound(input, list, name, trait_name) -> ()
meta_generic_list_add_call_site_bound(list, name, trait_name) -> ()
meta_method(name, parameters, return_type, body) -> MetaMethod
meta_method_generic(name, generics, parameters, return_type, body) -> MetaMethod

derive_output_new(input, trait_name) -> DeriveOutput
derive_output_new_call_site(input, trait_name) -> DeriveOutput
derive_output_inherent(input) -> DeriveOutput
derive_output_add_predicate(output, type, trait_name) -> ()
derive_output_add_call_site_predicate(output, type, trait_name) -> ()
derive_output_add_method(output, method) -> ()
derive_output_add_public_method(output, method) -> ()
```

`meta_expr_variant_discriminant(input, variant)` builds the integer expression for a variant’s explicit or implicit discriminant. Its index argument follows declaration order.

Expression builders:

- `meta_expr_unary` uses operator numbers `0..=2` for `-`, `!` and `~`.
- `meta_expr_binary` uses operator numbers `0..=17` for `+`, `-`, `*`, `/`, `%`, `&`, `|`, `^`, `<<`, `>>`, `&&`, `||`, `<`, `>`, `<=`, `>=`, `==` and `!=`, in that order.
- `meta_expr_integer` takes a normalized integer literal string plus its exact integer type, so builders can represent values outside the host `isize` range.
- `meta_expr_cast` accepts only a `dyn` target type; generated numeric conversions should use `meta_expr_method_call`.
- `meta_expr_trait_call` resolves the trait in the handler's defining package and builds a static trait method call.

Type inspection:

- `meta_type_equal` compares structural type identity.
- `meta_type_kind` returns `primitive`, `named`, `tuple`, `application`, `array`, `function` or `dyn`. Accessors for a specific shape reject the other kinds.

List handles can be mutated only through their matching `push` operation, and stay local to one derive evaluation.

Unqualified names passed to `derive_output_new`, `derive_output_add_predicate`, `meta_type_named`, `meta_expr_call`, and `meta_generic_list_add_bound` resolve in the handler's defining package. Their `_call_site` variants resolve in the deriving file's scope. For example, after `meta_generic_list_push(list, "V")`, use `meta_generic_list_add_call_site_bound(list, "V", "AstVisitor")` to generate a method parameter `V: AstVisitor` using a trait declared or imported there. Both bound builders require a parameter already in the list.

Use `derive_fresh_name` for generated local bindings that must not collide with user names. The `*_target_*` builders construct or match the annotated item by compiler identity and should be preferred over spelling its name manually.

The result may contain several trait or inherent implementations for the annotated type, associated types and constants, and private helper functions, structs, and aliases. It cannot create traits, modules, imports, extern declarations, attributes, or raw tokens. Generated method type parameters and trait bounds are supported. The generated impl is processed by ordinary name resolution, orphan and coherence checks, type checking, monomorphization, and backend lowering. Duplicate or invalid generated implementations are regular compiler diagnostics.

Handlers are deterministic and have no host access. Imported derive CTIR is verified as untrusted artifact data. Evaluation uses the ordinary compile-time limits plus a limit of 100,000 metadata and syntax-builder operations. Failures default to the requesting derive attribute; span-aware error operations can select a field or attribute argument. Diagnostics include the compile-time derive call stack.
