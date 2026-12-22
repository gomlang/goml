<a id="types-patterns-and-traits"></a>

# 类型、模式与 trait

[English](types.md) | [简体中文](types.zh-CN.md)

[GoML 语言指南](../goml.zh-CN.md)

类型、结构体、枚举、泛型参数、模式匹配、trait 和动态分派。函数声明、表达式和控制流见[语言基础](basics.zh-CN.md)。

本页内容：[类型](#type)、[结构体](#structs)、[枚举](#enums)、[函数与泛型](#functions-and-generics)、[模式](#patterns)、[Trait 与 impl](#trait-and-impl)、[`dyn Trait`](#dyn-trait)。

<a id="type"></a>

## 类型

<a id="basic-types-and-composite-types"></a>

### 基本类型和复合类型

| 类型 | 示例 | 说明 |
| --- | --- | --- |
| 空元组 | `()` | 唯一的值是 `()` |
| never | `never` | 没有值；标注 `-> never` 的函数不能正常返回 |
| 布尔值 | `bool` | `true`、`false` |
| 平台宽度整数 | `isize` | 对应目标 Go 平台的 `int`，也是整数的默认类型。 |
| 有符号整数 | `i8`、`i16`、`i32`、`i64` | 固定宽度 |
| 无符号整数 | `usize`、`u8`、`u16`、`u32`、`u64` | `usize` 对应目标 Go 平台的 `uint`；其余为固定宽度 |
| 字节 | `byte` | `u8` 的透明内置别名 |
| 浮点数 | `f32`、`f64` | IEEE 浮点数 |
| SIMD 向量和掩码 | `simd::u8x16`、`simd::i32x8`、`simd::f32x4`、`simd::f64x4` 及匹配的掩码 | 从 `std::simd` 导入的固定 128/256 位整数和浮点向量 |
| 字符串 | `string` | 使用 Go string 后端 |
| 字符 | `char` | 编译为 Go `rune` |
| 元组 | `(i32, string)` | 类型语法中的非空元组至少有两个元素 |
| 定长数组 | `[i32; 4]` | 长度是类型的一部分 |
| 函数 | `(i32, string) -> bool` | 从参数类型列表到返回类型 |
| 泛型应用 | `Option[i32]`、`pkg::Box[string]` | 使用方括号 |
| 通道 | `Channel[isize]`、`Sender[isize]`、`Receiver[isize]` | 双向和单向 Go 通道后端 |
| trait 对象 | `dyn Render`、`dyn Consumer[string] + Close` | 一个或多个 dyn 安全的 trait 约束；关联类型必须绑定 |
| 不透明返回类型 | `impl Iterator[Item = isize]` | 函数唯一的隐藏具体返回类型，通过 trait 约束暴露能力 |
| 关联类型投影 | `I::Item`、`Self::Output`、`I::IntoIter::Item` | 必须有相应 trait 约束；投影可链式连接 |

函数类型示例：

```goml
let predicate: (i32) -> bool = |value: i32| value > 0;
let combine: (i32, i32) -> i32 = |a, b| a + b;
let action: () -> () = || println("run");
let accepts_empty: (()) -> () = |value: ()| value;
```

`()` 是空元组类型。在 `->` 左侧，`() -> T` 表示零参数函数类型，`(()) -> T` 表示接收一个 `()` 参数的函数。

`never` 类型的表达式不产生值，因此可以出现在预期任何其他值类型的位置。容器和函数类型不会隐式转换：`Vec[never]` 不是 `Vec[isize]`，`() -> never` 也不是 `() -> isize`。要把不返回的函数适配为其他返回类型的回调，请将它包装在具有该预期回调类型的闭包中。普通值和正常返回的回调不能满足 `never` 标注。

若某个必须先求值的输入具有 `never` 类型，整个表达式也具有 `never` 类型：

- `if` 或 `while` 的条件
- `match` 的被匹配表达式
- `select` 的通道、发送值或守卫
- 索引表达式的接收者或索引
- 字段访问或元组投影的接收者

分支体仍按普通的预期结果类型进行类型检查。外层的 `never` 标注不要求这些不可达的分支体本身也发散。`match` 分支守卫是有条件执行的，因此它本身不会使整个匹配发散。

元组、数组和名义类型构造，以及函数调用，在必须求值的输入发散时也具有 `never` 类型。输入按顺序求值到发散输入为止，后续输入和外层操作不会执行。数组重复表达式即使长度为零也会求值元素。创建闭包或启动 goroutine 不会同步执行函数体，`&&` 或 `||` 的右操作数仍按条件执行。所有提供的输入仍接受类型检查。

元组或数组模式匹配 `never` 时，其分量和剩余部分绑定也具有 `never` 类型。名义构造器模式保留已声明的字段类型，不可达分支体仍接受普通类型检查。

值和模式中的 `(value)` 是分组，`(value,)` 是单元素元组。当前类型语法无法直接标注单元素元组：`(T,)` 仍会规范化为 `T`，因此此类值的类型必须从局部上下文推断。

`A -> B -> C` 按右结合解析。建议始终给函数参数列表加括号，尤其是高阶函数：`(A) -> (B) -> C`。

数组长度是非负整数常量表达式。它接受常见进制的整数字面量、具名整数常量、常量泛型参数、括号、一元 `-`、`~`，以及二元 `+`、`-`、`*`、`/`、`%`、`<<`、`>>`、`&`、`|`、`^`。

整数溢出、除零、无效移位、负长度和循环常量引用均产生诊断。负的最小值字面量 `-9223372036854775808` 可用于常量表达式，但最终长度必须非负。对于最小的有符号索引值，`% -1` 的结果为零，而 `/ -1` 会溢出。长度须在目标的有符号索引范围内。具名常量使用按声明类型求值得到的值，包括数值转换和整数位宽回绕；不会把其初始化器文本重新解释为无类型长度表达式。这些表达式不执行函数调用：

```goml
const WIDTH: usize = 2;
let pair: [string; WIDTH] = ["left", "right"];
let bytes: [byte; WIDTH * 2] = [1, 2, 3, 4];
```

数组字面量的元素数量必须匹配数组类型。空数组和空泛型容器通常需要类型标注。

`[value; N]` 对 `value` 求值一次，再将结果复制到每个元素，构造定长数组。长度遵循与数组类型相同的整数常量表达式规则，也可以是常量泛型参数：

```goml
let zeros: [byte; 16] = [0; 16];
let labels = ["ready"; WIDTH * 2];

fn filled[T, const N: usize](value: T) -> [T; N] {
    [value; N]
}
```

即使 `N` 为零，也会对值求值。重复使用普通值复制，因此重复 `Ref`、`Vec` 或其他共享句柄会保留共享存储，不会克隆存储或为每个元素调用一次初始化器。值受支持时，数组重复也可用于 `comptime` 和常量初始化器。

<a id="type-aliases"></a>

### 类型别名

顶层别名是透明的，可以带类型参数：

```goml
type UserId = u64;

type Pair[T] = (T, T);

pub type Names = Vec[string];
```

别名不会创建名义上不同的类型，递归别名循环会被拒绝。公开别名可以跨包引用。别名也可以指定 trait 或固有实现的目标；这些实现属于底层类型，不会创建新的类型身份。通过别名进行的关联方法调用和方法值引用使用底层类型的方法；泛型别名的实参可以显式提供，也可以从调用和预期类型中推断。

枚举构造器调用、构造器值和限定模式也接受枚举类型的别名。特化别名保留其固定实参：

```goml
type Maybe[T] = Option[T];
type Flag = Maybe[bool];
let present = Maybe::[i32]::Some(1);
let flag = Flag::Some(true);
```

结构体字面量、结构体更新、newtype 构造器及其模式也接受别名。别名的固定实参和底层字段的可见性仍然生效。

需要独立的名义类型而非别名时，使用单字段元组结构体：

```goml
struct UserId(u64);

struct Box[T](T);
```

这种形式是 newtype 模式。用 `UserId(value)` 构造，用 `value.0` 访问字段，用 `let UserId(inner) = value;` 解构。字段默认私有。可跨包构造和解包的公开 newtype 必须将类型和字段都标为公开：`pub struct UserId(pub u64);`。

具名结构体中声明的 `_0` 是普通字段名。用 `value._0` 访问它，用 `Record { _0 }` 这样的具名模式解构。

<a id="type-syntax-not-currently-available"></a>

### 当前不支持的类型语法

GoML 没有 Rust 引用或生命周期语法、指针算术、切片字面量或联合类型。共享可变存储使用 `Ref[T]`，可选值使用 `Option[T]`，只读或可变连续视图使用 `Slice[T]` 或 `MutSlice[T]`。`std::ffi::Ptr[T]` 承载可空 Go 指针，与 `Ref[T]` 及数值类型不同。`ffi::null()` 和 `ffi::is_nil()` 操作此显式指针类型。用 `extern type` 声明的类型即使在 Go 中是指针别名，也仍然不透明，不会自动获得这些指针操作。

在 Linux amd64 上，`std::os::linux::syscall` 接受数值机器字、限定作用域的字节缓冲区参数，以及字节缓冲区之间的显式指针字段，用于底层内核调用。它不向语言添加指针转换、指针算术或原生结构体布局。

`A + B` 在泛型约束、父 trait 列表、`dyn A + B` 对象和 `impl A + B` 返回类型中组合 trait 约束。它不是具体值的通用交叉类型。

`Self` 在 trait 签名和 impl 中表示实现类型；普通顶层函数不能将 `Self` 用作隐式类型参数。在所有者已知为结构体或枚举的 impl 中，结构体构造和模式可使用 `Self { ... }` 或 `Self(value)`，枚举可使用 `Self::Variant(...)` 和 `Self::Variant { ... }`。这些形式保留所有者的泛型实参。通过相等约束确定为该名义类型的类型参数也可使用相同的构造和模式形式；无约束的类型参数不能选择构造器。

[Go 具名整数](../ffi/bind-go.zh-CN.md#external-integers-and-constants)保留 Go 类型身份。例如在 `#[go_type("time", "Duration")]` 后声明 `extern type Duration: i64;`，可以用 `d as i64` 取得底层整数，用 `n as Duration` 转回。整数的 `as` 转换要求至少一侧是声明了底层整数类型的外部类型。两个不同的 Go 具名类型即使宽度相同也不能隐式混用。

Go 具名整数可以直接用作数组、`Vec`、`Slice`、`MutSlice` 和字符串的索引。例如，即使 `v.ID` 和 `r` 属于不同的具名整数类型，`rows[v.ID][r]` 也会保留两个索引各自的整数宽度。可写目标还支持 `regs[r] |= 1 << r` 这样的更新。原有的边界检查和可变性规则仍然适用。映射的键仍须匹配声明的键类型。

[Go 结构体视图](../ffi/bind-go.zh-CN.md#external-structs-and-methods)只提供当前包显式列出的字段。除非声明了 `mut`，否则不能替换字段值。字段引用的对象能否修改取决于它的类型。

<a id="structs"></a>

## 结构体

```goml
struct Point {
    x: i32,
    y: i32,
}

struct Box[T] {
    value: T,
}
```

newtype 是恰有一个未命名字段的名义结构体：

```goml
struct UserId(u64);

fn increment(value: UserId) -> UserId {
    UserId(value.0 + 1)
}
```

与 `type UserId = u64;` 不同，newtype 不能与 `u64` 互换，必须显式构造或解构。newtype 可为泛型，字段默认私有，括号内允许尾逗号。此语法要求恰好一个字段；不支持零字段或多字段元组结构体。

结构体和枚举的类型参数列表不接受约束。约束应放在使用该类型的函数、trait 或 impl 上。字段不能引用 `T::Item` 这样没有约束的关联类型。应改用载荷类型参数，例如 `struct Holder[Item] { value: Item }`，并在 `T` 具有所需 trait 约束的位置实例化 `Holder[T::Item]`。

构造时写出字段，允许字段简写：

```goml
fn make_point(x: i32, y: i32) -> Point {
    Point { x, y }
}
```

结构体和结构体式枚举变体按照字面量中的书写顺序对各字段表达式求值一次，即使字段声明顺序不同。

具名字段字面量不接受 turbofish 实参。字段值不能提供预期泛型类型时，请添加类型标注，例如 `let value: Box[bool] = Box { value: true };`。结构体更新也遵循此规则。

字段访问使用点号：

```goml
let x = point.x;
```

结构体更新从同类型基值复制省略的字段。`..base` 必须放在最后。先从左到右求值显式字段表达式，再求值基值表达式，每个表达式只求值一次：

```goml
let moved = Point { x: point.x + 1, ..point };
```

跨包构造时，如果不可访问的字段阻止构造，结构体更新会被拒绝。

直接递归的结构体会有无限大小，必须通过 `Ref`、`Vec` 等间接层递归：

```goml
struct Node {
    value: i32,
    next: Option[Ref[Node]],
}
```

<a id="enums"></a>

## 枚举

要调整枚举和各个变体的行为，见[判别值与整数转换](#discriminants-and-integer-conversion)、[载荷存储](#payload-storage)、[变体可见性](packages.zh-CN.md#variant-visibility)和[派生方法](metaprogramming.zh-CN.md#enum-derives)。

```goml
enum Message[T] {
    Quit,
    Value(T),
    Pair(T, T),
    Named { value: T },
}
```

无载荷变体是值，元组变体使用函数调用语法，结构体式变体使用具名字段：

```goml
let quit: Message[i32] = Message::Quit;
let value: Message[i32] = Message::Value(42);
let pair = Message::Pair("left", "right");
let named = Message::Named { value: 42 };
```

无载荷变体没有可供推断泛型实参的载荷，因此通常需要预期类型：

```goml
let none: Option[i32] = Option::None;
```

元组变体构造器也可以作为一等函数值使用：

```goml
let some: (i32) -> Option[i32] = Option::Some;
```

显式泛型实参属于枚举本身，放在变体名之前。对于直接构造和构造器函数值，它们都会约束载荷和结果类型：

```goml
let value = Message::[i32]::Value(42);
let quit = Message::[string]::Quit;
let make = Message::[bool]::Value;
let ready = make(true);
```

带常量参数的枚举在同一列表中包含常量实参，例如 `Storage::[i32, 2]::Values([1, 2])`。提供的实参数量和种类必须与枚举参数匹配。显式实参必须与预期类型及载荷类型一致。构造器表达式在变体名之后不接受第二个泛型实参列表。

结构体式变体使用预期类型而非 turbofish 实参：写作 `let value: Message[bool] = Message::Named { value: true };`。`Message::[bool]::Named { value: true }` 会被拒绝。

预期枚举类型也允许在表达式中使用未限定构造器：

```goml
let none: Option[i32] = None;
let nested: Option[Result[i32, string]] = Some(Ok(42));
let message: Message[string] = Named { value: "ready" };
let some: (i32) -> Option[i32] = Some;

fn success(value: i32) -> Result[i32, string] {
    Ok(value)
}
```

类型标注、函数参数、返回类型和外层构造器载荷都可以提供此上下文。在 `value == Empty` 和 `Empty != value` 等比较表达式中，任意一侧的枚举类型都可以为另一侧的构造器提供上下文。它适用于无载荷、元组式和结构体式变体，包括导入枚举的公开变体及经类型别名访问的枚举。预期构造器函数类型通过返回类型选择枚举。普通名称解析优先；已有局部值或结构体不会被枚举构造器替代。当前包中唯一的变体即使没有预期类型信息也仍可使用。当普通名称解析和预期类型都无法选择变体时，使用 `Enum::Variant` 限定。

结构体式变体使用字段构造和字段模式：

```goml
match named {
    Message::Named { value } => value,
    _ => 0,
}
```

模式可省略枚举限定。预期模式类型为 `Option[T]` 时，`Some(value)` 和 `None` 解析为 `Option::Some(value)` 和 `Option::None`。相同规则适用于用户枚举的无载荷、元组式和结构体式变体，包括从其他包导入及经类型别名访问的枚举。无关枚举中的同名变体不会产生歧义，因为预期枚举类型会选定所有者。嵌套模式递归解析，因此 `Some(Ok(value))` 用 `Some` 的载荷类型解析 `Ok`。

<a id="indexed-enums-gadts"></a>

### 带索引的枚举（GADT）

广义代数数据类型（GADT）允许枚举变体各自指定结果类型。受结果约束的类型实参称为索引。在下面的例子中，调用方通过 `Expr[T]` 的索引就能知道 `eval` 的返回类型。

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

`Int(42)` 构造的值具有类型 `Expr[i32]`，将它赋给 `Expr[bool]` 会产生类型错误。在 `Int` 分支中，模式匹配证明了 `T = i32`，因此返回 `n` 符合声明的返回类型。在 `Pair` 分支中，`T = (A, B)`，两次递归调用分别返回 `A` 和 `B`。每条等式仅在对应分支中成立。程序分两行输出 `42` 和 `false`。

未标注结果的变体仍使用枚举自身的参数。例如，给 `Expr[T]` 添加 `Value(T)` 后，`Value` 可以用于任意索引。显式标注结果的变体在变体名后声明自己的类型参数。这些参数只在该变体的约束、载荷和结果中可见。在使用处，`Expr::[(i32, bool)]::Pair` 指定了 `Expr` 的完整索引，编译器据此推断 `A` 和 `B`。

结果必须直接写出所属枚举的名称和全部类型实参。显式签名要求枚举或变体至少有一个类型参数，不接受常量参数。结果索引可以使用变体参数、标量类型、单元类型、元组以及 GoML 名义结构体或枚举。索引内部的透明类型别名会在检查前展开。这些限制适用于声明中写出的结果类型。类型参数仍可代表任意合法的值类型。

模式匹配成功后，类型细化在 `match` 分支的守卫和分支体、`if let` 或 `while let` 的后续条件和成功分支、`for` 的循环体内生效。不可反驳的 `let` 或匹配成功的 `let ... else` 所建立的等式在当前块的剩余部分生效。`else` 分支使用原来的类型。如果或模式的候选会建立不同的等式，请拆成独立分支。

检查带索引的模式之前，编译器会为尚未受约束的数字字面量索引应用常规数值默认类型。如果仍有未确定的索引，请标注被匹配值的类型。如果各分支都返回相同且在外层有效的类型，编译器可以推断结果。例如 `let is_int = match expr { Int(_) => true, _ => false };` 的结果是 `bool`。如果分支返回不同类型，结果依赖索引，则需要提供预期类型。上例中 `eval` 的返回类型提供了这一上下文。局部绑定可以写成 `let result: T = match expr { ... };`。

<a id="variant-bounds-and-existential-types"></a>

### 变体约束与存在类型

变体参数可以带一个或多个 trait 约束，如 `X: ToString + Debug`。构造值或取得构造器函数时，调用方要满足这些约束。匹配成功后，守卫和分支体可以使用这些 trait 及其父 trait。其余分支不获得这些能力。

结果没有暴露的类型参数称为存在类型参数。它必须能从载荷类型中确定。下面的 `AnyPrintable` 可以把三种不同类型的值放进同一个向量，程序依次输出 `42`、`true` 和 `hello`。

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

每次解包都会引入独立的抽象类型。在 `Pack(x)` 内可以调用 `x.to_string()`，也可以把 `x` 重新封装。不能让隐藏类型通过返回值、闭包签名或外层变量逸出。同一载荷内的字段可以共享参数，例如 `Task[X](X, (X) -> bool) -> Job` 中的函数可以接收同一份载荷中的值。

编译器在链接时按程序中出现的具体隐藏类型组合生成不同的变体布局。相同组合复用布局。无界增长的特化会触发编译错误。含有可达存在类型载荷的枚举不能用作原始 Go 映射的键，也不能用于编译期求值。具体索引的有限布局可以用于 [`comptime` 和内置派生](metaprogramming.zh-CN.md)，但派生生成的代码仍须满足各分支的类型和 trait 要求。

约束写在变体参数上。不支持变体级 `where` 子句，也不能在字段中直接存储 `X::Item` 这样的局部参数关联类型投影。载荷不能引入依赖变体局部类型参数的 Go 映射键、原始 Go 函数或常量约束。例如，`Table[X](GoMap[X, bool]) -> Expr[X]` 要求 `X` 是可比较的 Go 映射键，因此会被拒绝。

<a id="discriminants-and-integer-conversion"></a>

### 判别值与整数转换

每个变体都有一个整数判别值。如果调整声明顺序后仍需保持编码稳定，应显式指定各变体的值。首个变体省略赋值时取零，以后每次省略都在前一个值上加一，显式赋值后也遵循此规则。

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

这里 `Created` 的值为 `201`，`Status::from_value(202)` 返回 `None`。`Status::variants()` 按声明顺序返回全部三个变体，`Status::count()` 返回 `3`。这些方法由[枚举派生](metaprogramming.zh-CN.md#enum-derives)生成。枚举仍是独立类型。模式匹配使用 `Created`，需要整数时调用 `.value()`。

无载荷、元组式和具名变体均可显式指定整数判别值。请使用判别值类型的[常量表达式](basics.zh-CN.md#constants)。编译器会拒绝重复值，并检查字面量、算术运算、移位和自动递增是否溢出。例如，`A = 255 + 1` 和 `A = 255, B` 都会导致 `u8` 溢出。被调用的 `#[comptime]` 函数内部仍遵循普通算术运算规则。判别值类型默认为 `isize`。如果枚举非空且仅含无载荷变体，可以用 `#[repr(T)]` 同时指定判别值类型和整数存储类型。可选类型为 `i8`、`i16`、`i32`、`i64`、`isize`、`u8`、`u16`、`u32`、`u64` 和 `usize`。仅指定判别值时，存储方式仍由编译器决定。

派生的排序和默认 Bincode 编码仍遵循声明顺序。要传输这些编码，请使用 [`#[serde(repr)]`](../stdlib.zh-CN.md#numeric-enum-encoding)。原生调用见 [Go 边界的整数枚举](../ffi/bind-go.zh-CN.md#integer-enums)。

<a id="payload-storage"></a>

### 载荷存储

默认情况下，编译器为每个具体枚举类型选择存储方式。使用 `#[layout(inline)]` 可以将载荷字段直接存在枚举值中，即使字段很大也如此。对包含一个或多个字段的变体使用 `#[boxed]` 时，枚举值通过一个指针指向该变体的整个载荷。

```goml
#[layout(inline)]
enum Expr {
    Number(i64),
    #[boxed]
    Add { left: Expr, right: Expr },
}
```

`Expr` 直接存储数值，或指向一对操作数。构造和匹配仍写作 `Add { left, right }`。构造装箱变体需要 [`alloc` 效应](effects.zh-CN.md)，匹配它本身不增加分配效应。省略布局属性时，标有 `#[boxed]` 的变体也会让外层枚举采用内联存储。每条内联值递归路径都必须经过间接引用才能形成环，包括经过结构体、数组和元组的路径。

`#[layout(interface)]` 为整个枚举选择 Go 接口表示，不能与 `#[boxed]` 或 `#[repr(T)]` 组合。布局选择影响[原始 Go 映射键](../ffi/bind-go.zh-CN.md#raw-go-maps)，不保证精确的字段偏移或堆分配次数。

<a id="functions-and-generics"></a>

## 函数与泛型

<a id="function-effects"></a>

### 函数效应

每个函数箭头可以独立标注[效应集](effects.zh-CN.md)。例如，`() -> {alloc} () -> {io} ()` 的第一次调用可以分配存储并返回一个闭包，调用这个闭包时才允许执行 I/O。`alloc` 描述源码操作可能请求动态存储。即使省去这个标签，也不能据此保证生成的 Go 代码不会在堆上分配内存。

高阶函数可在类型参数和 const 参数之后声明效应参数。

```goml
fn invoke[T, effect E](body: () -> {E} T) -> {E} T {
    body()
}

fn answer() -> {} i32 {
    invoke::[i32](|| 42)
}
```

调用时只显式传入类型实参 `i32`，检查器从回调推导出 `E = {}`。每个效应参数都必须出现在输入类型中。它可以出现在嵌套回调的箭头上，也可以参与并集，例如 `-> {io, E} T`。trait 可以声明由各个实现定义的[关联效应](effects.zh-CN.md#traits-and-hidden-calls)。效应参数只能在函数和方法上声明。局部函数值仍遵守[局部单态规则](basics.zh-CN.md#no-let-polymorphism)。

<a id="opaque-return-types"></a>

### 不透明返回类型

函数可以通过 `-> impl Trait` 暴露 trait 约束，同时隐藏具体返回类型。约束可包含泛型实参、关联类型绑定和 `+`：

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

对于给定泛型实例，同一函数的所有返回路径必须产生相同具体类型，且满足全部声明约束。不同泛型实例可以使用不同具体类型。公开函数可以隐藏私有类型，包括跨包隐藏。调用者可使用声明的 trait 约束和关联类型绑定，但不能访问隐藏类型的字段或额外固有方法。即使两个函数返回同一具体类型，每个函数仍定义自己的不透明类型。子 trait 重新声明父 trait 方法时，方法调用选择子 trait 的声明。无关约束中的同名方法仍存在歧义，需要显式限定 trait 调用。

关联类型绑定必须引用该约束或唯一父 trait 声明的类型。每个约束内，同一名称只能绑定一次。若多个父 trait 声明同名关联类型，应在声明它的 trait 上指定绑定，例如 `impl Child + A[Item = i32] + B[Item = string]`。

当 blanket 实现的要求可由公开约束和关联类型绑定证明时，也可以调用该实现的方法。分派仍是静态的，并参与单态化；`impl Trait` 不创建 trait 对象，也不要求约束 dyn 安全。需要 trait 对象时，请显式转换为 `as dyn Trait`。`impl Trait` 只支持作为顶层函数或固有方法的完整返回类型。不能出现在参数、类型别名、局部类型标注、`Option[impl Trait]` 这样的嵌套返回类型或 trait 方法声明中。

不透明约束当前接受位置类型实参和关联类型绑定，不接受 `impl Fixed[4]` 这样的整数常量实参。

<a id="generic-functions"></a>

### 泛型函数

```goml
fn identity[T](value: T) -> T {
    value
}

fn render[T: ToString + Eq](value: T) -> string {
    value.to_string()
}
```

约束也可以放在 `where` 子句中：

```goml
use std::iter;

fn collect_items[T, I: Iterator](iterator: I) -> Vec[T] where I::Item = T {
    iter::collect(iterator)
}
```

Trait 约束检查采用有界搜索。递归要求持续展开为更大的类型，或其他证明超过搜索限制时，会报告类型诊断。搜索耗尽不会被当作证明成功，也不会被当作某个实现不适用的证据。仍支持有限的递归约束。

当前支持两种 `where` 谓词：

```text
Type: TraitA + TraitB
TypeA = TypeB
```

类型等式允许在函数内使用相等类型支持的操作。例如，`where T = Vec[i32]` 允许对 `T` 值使用索引，`where T = (i32, bool)` 允许访问 `.0` 和 `.1`。受 `where F = (i32) -> i32` 约束的参数可以作为函数调用，仍检查参数数量和类型。索引赋值仍遵循底层容器限制：`Slice` 保持只读，数组要求可写根，`HashMap` 索引不支持复合赋值。

当 `T` 具有声明 `Item` 的 trait 约束时，`T = Vec[T::Item]` 这样的等式可以描述有限类型；引用关联类型并不意味着其所有者类型包含自身。`T = Vec[T]` 这样的结构递归等式仍然无效。

相等的 dyn 类型也意味着对应的 trait 实参和关联类型绑定相等。trait 约束和关联类型绑定按名称匹配，因此重排它们不会改变推导出的等式。

普通泛型函数调用通常从实参和预期结果类型推断类型实参：

```goml
let number: i32 = identity(1);
let text: string = identity("text");
```

trait 约束也可以确定类型实参。如果调用要求 `T: Tag[A]`，而调用方具有 `T: Tag[i32]` 约束，且 `i32` 是唯一匹配的实参，就会推断出 `A = i32`。如果 `Tag[i32]` 和 `Tag[bool]` 都匹配，请显式指定类型实参，或通过另一个实参或结果类型约束 `A`。

需要显式指定时，使用 GoML turbofish：

```goml
let number = identity::[i32](1);
let text = identity::[string]("text");
```

显式泛型实参列表至少要有一个实参，且数量必须与声明的参数数量一致，包括常量参数。使用推断时省略整个列表；`identity::[](1)` 会被拒绝。

不要写 `identity[i32](1)` 或 Rust 的 `identity::<i32>(1)`。所有者类型或 trait 的泛型实参放在成员名之前，方法自己的实参放在成员名之后：

```goml
let inferred = value.convert(fallback);
let explicit = value.convert::[string](fallback);
let inherent = Box::[i32]::convert::[string](value, fallback);
let trait_call = Convert::[i32]::convert::[string](value, fallback);
```

顶层函数和方法可以引入自己的类型参数。方法参数不同于外层 trait 或 impl 的参数，可有自己的约束和 `where` 谓词。没有局部具名函数；请使用闭包。闭包没有泛型。结构体、枚举、trait 和 impl 块也可有类型参数。

作用域内的泛型类型参数优先于未限定的包类型或导入名。例如，包中同时定义了 `struct T` 时，`fn identity[T](value: T) -> T { value }` 的参数和返回类型引用泛型参数。限定路径仍引用包项。

自由函数可以仅在函数体中使用类型参数，而不在参数或结果类型中出现。此类实参需要显式提供，例如 `schema::[User]()`，取得函数值时也一样。这些实参在跨包接口和特化中保留；未使用的泛型定义不会生成未特化的可执行函数体。

GoML 对泛型调用进行单态化。递归泛型代码必须只产生有限个具体实例，不能每次递归都不断变为新的嵌套类型。常量实参也受此要求约束。同一调用链上同一函数的递归实例达到 256 个，或一个函数的实例总数达到 4096 个后，继续特化会报告诊断。复用已有实例的调用不会消耗新的实例名额。

<a id="const-generic-parameters"></a>

### 常量泛型参数

类型声明与顶层常量使用独立的命名空间。两者同名时，类型标注选择类型；具名泛型实参根据声明的参数种类选择类型或常量，显式函数和方法实参也遵循此规则。

函数、结构体、枚举、别名、trait 和实现都可以在类型参数旁声明 `const N: usize`。类型参数与常量参数的名称共享命名空间，同一泛型参数列表中的名称必须唯一。常量参数在表达式中是值，在泛型应用中是整数实参；不能用作元素类型。每个具体实参都参与单态化和名义类型身份。结构体和枚举字段中的数组长度要求也适用于每个具体类型应用，包括未使用的签名、未选择的枚举载荷，以及从其他包导入的私有字段。trait 方法实现必须保持方法泛型参数的数量、顺序和种类（类型或常量）；参数名可以不同。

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

直接的长度参数可以从数组实参、预期类型或 `where [T; N] = [i32; 2]` 这样的数组类型等式推断。推断不求解算术方程：对于 `N + 1` 这样的长度表达式，请显式提供 `N`。长度表达式相等也不意味着其操作数相等；例如，`N * 0` 与 `M * 0` 的长度相等，并不要求 `N` 与 `M` 相等。

泛型实参是字面量或名称。复合整数实参使用花括号，例如 `Buffer[i32, {2 + 1}]`。常量参数目前的类型为 `usize`，没有默认值，取值范围为 `0..=9223372036854775807`。数组重复也接受这些参数，例如 `[value; N]`。

泛型替换后会再次检查 trait 约束，包括实现所需的约束。即使常量实参没有出现在函数签名中，负数实参和无效的常量运算也会被拒绝。泛型函数体中的常量要求会保留到调用和函数值的边界，包括未使用的局部类型、转发的常量实参以及从其他包导入的 API。不支持数组长度中依赖类型的关联常量。

<a id="patterns"></a>

## 模式

模式可用于 `let`、`for`、`match`、`if let` 和 `while let`，也可用于 [match 守卫](basics.zh-CN.md#match)、[函数参数](basics.zh-CN.md#top-level-functions)和[闭包参数](basics.zh-CN.md#closure-syntax)。[解构赋值](basics.zh-CN.md#mut-and-assignment)的左侧采用相同的形状。

| 模式 | 示例 |
| --- | --- |
| 变量绑定 | `value` |
| 通配符 | `_` |
| 空元组 | `()` |
| 布尔值/数字/字符串/字符 | `true`、`42`、`"ok"`、`'x'` |
| 字节字符串 | `b"GET"`、`br"\d"` |
| 常量 | `ANSWER`、`config::ANSWER` 或 `Limits::MAX` |
| 分组 | `(pattern)` |
| 元组 | `(left, right)` |
| 部分元组 | `(first, ..)`、`(first, .., last)` |
| 单元素元组 | `(value,)` |
| 精确结构体 | `Point { x, y: other }` |
| 部分结构体 | `Point { x, .. }` |
| newtype | `UserId(inner)` |
| 枚举无载荷变体 | `Color::Red` 或上下文形式 `Red` |
| 枚举元组变体 | `Some(value)` 或限定形式 `Option::Some(value)` |
| 部分枚举元组变体 | `Rect(width, ..)` |
| 枚举结构体式变体 | `Message::Named { value }` 或上下文形式 `Named { value }` |
| 数组、Vec、Slice 或 MutSlice | `[first, second]`、`[first, .., last]` |
| 剩余部分绑定 | `[first, middle @ .., last]` |
| 别名 | `whole @ Some(value)` |
| 或模式 | `Color::Red \| Color::Blue` |
| 范围 | `0..10`、`'a'..='z'`、`..0`、`..=LIMIT`、`100..` |
| 嵌套模式 | `Ok((key, value))` |

<a id="refutability-and-binding"></a>

### 可反驳性与绑定

`let`、`for`、参数和解构赋值要求模式不可反驳，即对该位置的类型必须匹配成功。`match`、`if let` 和 `while let` 可以使用可反驳模式：

```goml
let (left, right) = pair;
if let Some(value) = candidate {
    println(value);
}
```

不可反驳性由类型和子模式共同决定。若穷尽枚举只有一个变体且子模式都不可反驳，解构该变体的模式也不可反驳。在定义模块之外，`#[non_exhaustive]` 会让相同的模式变得可反驳。定长数组的完整模式在各元素模式都不可反驳时总能匹配。模式 `[first, ..]` 在 `Vec[T]` 为空时可能失败。

同一模式分支中不能重复绑定同名变量。或模式的每个候选必须绑定完全相同的变量集合，对应变量类型也必须相同：

```goml
match value {
    Left(shared) | Right(shared) => shared,
}
```

模式绑定仅在对应 `let` 的后续作用域、`for` / `while let` 循环体、`if let` 的 then 分支或 `match` 分支守卫和分支体中可见。在 `if` 或 `while` 的 let 链中，也对后续项可见。

<a id="groups-tuples-structures-and-enumerations"></a>

### 分组、元组、结构体和枚举

`(pattern)` 对模式分组；`(pattern,)` 匹配单元素元组：

```goml
let (only,) = one_tuple;
```

在元组模式或元组变体模式中，一个 `..` 表示任意数量的剩余元素，也可以是零个。它可以出现在任意位置。带 `..` 的元组模式要求类型的元素个数已知：

```goml
let (first, ..) = triple;
match shape {
    Rect(width, ..) => width,
    Triangle(.., angle) => angle,
    _ => 0,
}
```

结构体字段模式支持同名简写：

```goml
let Point { x, y } = point;
```

结构体模式默认精确匹配，必须列出所有字段。可用末尾的 `..` 忽略未列出字段：

```goml
let Point { x, .. } = point;
```

结构体模式中的 `..` 最多出现一次，且必须在最后。重复字段、未知字段，以及未写 `..` 时缺少字段，都会产生诊断。

枚举模式的构造器参数数量必须与定义一致。未限定变体由预期枚举类型解析，而非由全局唯一性决定。例如，匹配 `First` 的模式中，`Shared` 表示 `First::Shared`，即使也存在 `Second::Shared`。若 `First` 没有 `Shared`，编译器报告该错误，不会选择 `Second::Shared`。类型别名和导入枚举类型在规范化后参与。嵌套变体的载荷为嵌套模式提供预期类型。

<a id="fixed-arrays-vec-slice-and-mutslice"></a>

### 定长数组、Vec、Slice 和 MutSlice

定长数组 `[T; N]`、`Vec[T]`、`Slice[T]` 和 `MutSlice[T]` 共用方括号模式语法。闭包参数没有类型标注时，后续调用可以在模式校验之前确定序列种类和数组长度。没有 `..` 时要求精确长度；有 `..` 时，前缀和后缀仅指定最小长度：

```goml
match values {
    [] => "empty",
    [only] => "one",
    [first, .., last] => "many",
}
```

序列模式最多允许一个剩余部分。它可出现在任意位置；`name @ ..` 绑定显式前缀和后缀之间的元素：

```goml
let values: [i32; 4] = [1, 2, 3, 4];
let [first, middle @ .., last] = values;
```

对于定长数组，省略剩余部分时元素数必须恰等于 `N`；包含剩余部分时，显式前缀和后缀的总元素数不能超过 `N`。上例中 `middle` 的类型为 `[i32; 2]`。

当 `N` 是尚未确定值的 const 泛型参数时，数组模式会在各个具体实例中检查所需长度。`[rest @ ..]` 这样的仅含剩余绑定的模式是不可反驳的，并保留 `[T; N]` 类型。要求特定长度或非空前缀、后缀的模式需要后备分支，除非长度已知。具名剩余绑定仍是数组；在匹配的分支中，其长度等于原长度减去显式元素数量。更短的实例会进入后备分支，不会求值剩余绑定。

对于 `Vec[T]`、`Slice[T]` 和 `MutSlice[T]`，`name @ ..` 的绑定类型为只读 `Slice[T]`。例如 `[head, tail @ ..]` 要求至少一个元素，`tail` 是一个视图，而不是复制到新 `Vec` 中的副本。动态序列可能长度不足，因此此类模式通常放在 `match`、`if let` 或 `while let` 中。

<a id="alias-and-or-pattern"></a>

### 别名与或模式

`name @ pattern` 将整个匹配值绑定到 `name`，同时继续匹配内部模式：

```goml
match value {
    whole @ Some(inner) => use_both(whole, inner),
    None => fallback(),
}
```

`@` 比 `|` 结合更紧。因此 `whole @ A | B` 解析为 `(whole @ A) | B`，通常会因两个候选绑定的变量不同而报错。要让别名覆盖整个或模式，必须加括号：

```goml
whole @ (Left(value) | Right(value))
```

或模式候选从左到右尝试，可嵌套在元组、结构体、枚举和序列模式中。模式开头可以多写一个 `|`，这样较长的或模式可以让每个候选独占一行。

或模式只选中第一个匹配的候选。如果该分支的守卫随后失败，会继续匹配下一个分支，不再重试其余候选：

```goml
match pair {
    (Some(x), _) | (_, Some(x)) if x == 2 => "found",
    _ => "not found",
}
```

当 `pair` 为 `(Some(1), Some(2))` 时，结果是 `"not found"`，因为第一个候选以 `x = 1` 匹配成功。如果每个候选都需要单独检查守卫，请写成两个分支。

<a id="constant-patterns"></a>

### 常量模式

常量模式匹配与该常量相等的值。对于元组、数组、结构体和枚举常量，效果等同于把常量的值写成模式，因此会参与穷尽性分析，也不需要实现 `PartialEq`：

```goml
const ORIGIN: Point = Point { x: 0, y: 0 };

match point {
    ORIGIN => "origin",
    Point { x: 0, .. } => "vertical axis",
    _ => "elsewhere",
}
```

这类复合常量的值必须在检查该包时已知。其初始化器可以使用字面量、构造器、运算符、其他常量和其他包的编译期函数，但不能使用同一个包的编译期函数。来自其他包的复合常量，只有在其中结构体的所有字段都可见时才能用作模式。

所有者为具体类型的固有关联常量也可用作模式，例如 `Limits::MAX`。如果导入的常量与被匹配枚举的某个变体同名，该变体会遮蔽常量，此时请使用限定名。

字节字符串模式匹配内容恰好为这些字节的 `Vec[u8]`、`Slice[u8]`、`MutSlice[u8]` 和 `[u8; N]` 值。字符串使用字符串字面量模式。

<a id="range-patterns"></a>

### 范围模式

`start..end` 不包含上界，`start..=end` 包含上界：

```goml
match character {
    'a'..='z' => "lowercase",
    'A'..='Z' => "uppercase",
    _ => "other",
}
```

任一端点都可以省略。`..end` 和 `..=end` 从该类型的最小值开始，`start..` 延伸到最大值：

```goml
const LIMIT: i32 = 100;

match value {
    ..0 => "negative",
    0..LIMIT => "in range",
    LIMIT.. => "too large",
}
```

两端必须是相同具体类型的整数或字符字面量，或值已知的[常量](#constant-patterns)。有符号整数端点可以为负。开上界范围要求下界严格小于上界，闭上界范围要求下界小于等于上界。不支持浮点范围和字符串范围。元组、变体、序列和结构体中单独的 `..` 表示剩余部分，不是范围。`start..` 与后面的 `=>` 之间要留空格，因为 `..=` 是一个完整的词法单元。

<a id="exhaustiveness-and-unreachable-branches"></a>

### 穷尽性与不可达分支

编译器检查 `match` 是否穷尽被匹配类型，未穷尽时给出缺失模式示例。分析覆盖 bool、枚举、元组、结构体、定长数组、Vec/Slice/MutSlice、整数和字符范围、别名与或模式。

编译器还会对可能写错的模式发出警告：

- 永远无法匹配的分支，或已被先前模式覆盖的或模式候选；
- 与先前范围恰好共用一个端点值的范围，例如 `0..=10` 和 `10..=20`；
- `if let`、`while let` 或守卫条件中的不可反驳模式；守卫中后面还有条件、只借它引入绑定时除外；
- 未使用且匹配一切值的绑定，其名称与被匹配枚举的某个变体仅有大小写或下划线差异，例如把 `Green` 写成 `green`。

在定义模块之外，匹配[标有 `#[non_exhaustive]` 或含有隐藏变体的枚举](packages.zh-CN.md#variant-visibility)时需要无守卫的兜底分支。这条规则也适用于嵌套模式。例如，外层的 `Some(_)` 可以覆盖非穷尽载荷剩余的情况。

空 `match` 仅适用于没有可构造值的类型。这种穷尽匹配的类型为 `never`，即使没有预期结果类型也能推断；包含不可构造类型的元组、结构体或非空定长数组也适用：

```goml
enum Never {}

fn absurd(value: Never) -> i32 {
    let unreachable = match value {};
}
```

对于[带索引的枚举](#indexed-enums-gadts)，穷尽性分析会排除结果与被匹配类型矛盾的变体。上文求值器中的 `Expr[i32]` 只需覆盖 `Int` 分支。重复出现的索引也可能排除全部变体。下例中的 `Refl` 要求两个实参是相同的类型，因此 `Same[i32, bool]` 没有可构造值。

```goml
enum Same[A, B] {
    Refl[X] -> Same[X, X],
}

fn impossible(proof: Same[i32, bool]) -> never {
    match proof {}
}
```

穷尽分析忽略载荷类型没有值的枚举变体，也识别没有基础变体的纯递归枚举。例如，`enum MaybeNever { Empty, Filled(Never) }` 只需 `Empty` 分支；`enum Loop { Next(Loop) }` 没有可构造值。递归调用改变类型实参时也适用，例如 `enum Endless[T] { Next(Endless[Vec[T]]) }`。

普通守卫可能为假，因此带普通守卫的分支不提供穷尽覆盖；通常需要后续无守卫分支。字符串和浮点字面量无法枚举整个类型，匹配时通常也需要 `_`。浮点模式中，`-0.0` 和 `0.0` 视为相同值。覆盖分析无法取得具名常量的值时，不会禁用穷尽性检查；如果其余模式不足以证明完整覆盖，需要添加通配符分支。

没有 `ref` 或 `ref mut` 模式。支持对单个绑定使用 `mut name`。`dyn Trait` 值支持变量、通配符、别名（`name @ _`）以及由这些绑定组成的或模式，但不支持解构。

<a id="trait-and-impl"></a>

## Trait 与 impl

<a id="define-traits"></a>

### 定义 trait

同一包内的 trait 名称必须唯一，包括分布在不同源文件中的声明。重复声明不能替换或抹除先前的 trait 方法或关联类型。即使在独立文件中，用户声明的 `Eq` 也有自己的一组实现。`HashMap` 的键仍使用内置 `Eq` trait。

Trait 方法签名必须包含参数名。第一个接收者可写作 `self`，是 `self: Self` 的简写：

```goml
trait Render {
    fn render(self) -> string;
}

trait Convert[T] {
    fn convert(self, fallback: T) -> T;
}
```

Trait 也可声明无接收者的关联函数。`Self` 从实参或预期返回类型推断：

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

impl 方法必须保持 trait 声明是否具有 `self: Self` 接收者这一特征。关联函数使用静态分派，不能用方法语法调用，也不参与 `dyn` 分派。具体实现的第一个普通参数即使恰好与所有者类型相同，也仍然是关联函数；它不会在点调用选择中与接收者方法竞争。若实参和预期结果都不能确定 `Self`，调用因歧义被拒绝。

父 trait 参数中的 `Self` 表示满足子 trait 约束的类型。例如，声明 `trait Child: Parent[Self]` 后，`T: Child` 蕴含 `T: Parent[T]`。这一替换也适用于嵌套参数和关联类型投影。

Trait 可以有父 trait、泛型约束和关联类型：

```goml
trait Provider: Render {
    type Item: ToString;
    fn get(self) -> Self::Item;
}
```

在 trait 方法声明中，如果该 trait 声明了 `Item`，`Self::Item` 就指向它自己的 `Item`，即使父 trait 声明了同名类型。嵌套类型也保留这一身份，包括 `dyn` 实参、关联类型绑定和附加约束。其他 trait 同名关联类型的约束不适用于它。

每一步都有其声明 trait 的约束时，关联类型投影可链式连接。例如，`I::IntoIter::Item` 先从 `I` 投影 `IntoIter`，再从迭代器类型投影 `Item`。关联类型约束可以递归，例如 `trait Node { type Next: Node; }`；任意有限的 `Next` 投影链都保留 `Node` 约束。链式投影可出现在签名和 `where` 等式中：

```goml
trait IntoIterator where Self::Item = Self::IntoIter::Item {
    type Item;
    type IntoIter: Iterator;
}
```

泛型 trait 示例：

```goml
trait Child[T: ToString]: Parent[T] + Render where T: Eq {
    fn child(self) -> string;
}
```

标准比较层次区分偏比较和全等价：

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

`Eq` 是无方法的标记 trait。相等行为属于 `PartialEq`；全等价类型通过 `fn eq` 实现 `PartialEq`，再添加空的 `impl Eq`。`Eq::eq` 和 `impl Eq` 内的 `eq` 方法均无效。

默认方法的泛型参数属于其 trait 声明，与实现类型的参数保持独立，即使名称相同也不会混淆。const 参数也遵循此规则。

即使显式方法泛型实参只用于方法体，它们也参与特化。此规则同样适用于方法值、默认实现和直接调用。无法从接收者、实参、结果或约束推断的泛型实参必须显式提供。

Trait 方法可以提供默认方法体。impl 可省略该方法并继承默认实现；显式声明的 impl 方法会覆盖它。默认方法体使用 trait 的泛型参数、谓词、关联类型和 `Self` 检查，且跨包仍可用：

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

Trait 方法也可声明自己的类型参数和约束：

```goml
trait Convert {
    fn convert[U: ToString](self, fallback: U) -> string;
}
```

对应 impl 方法必须具有相同的方法泛型参数数量、签名和约束。泛型 trait 方法使用静态分派，并使该 trait 不能用作 `dyn`。

<a id="trait-impl"></a>

### Trait 实现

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

泛型 impl 的类型参数写在 `impl` 之后：

```goml
impl[T: ToString] Render for Box[T] {
    fn render(self: Box[T]) -> string {
        self.value.to_string()
    }
}
```

泛型 trait 的不同应用属于不同 impl：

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

关联类型在 impl 中绑定：

```goml
impl Iterator for Counter {
    type Item = i32;

    fn next(self: Counter) -> Option[i32] {
        next_value(self)
    }
}
```

实现有父 trait 的 trait 时，还必须为目标类型提供每个父 trait 的 impl。实例化后无效的常量实参不能用于证明 impl 重叠，也不能用于选择实现。编译器拒绝重叠 impl，并实施孤儿规则：trait 或被实现的名义类型至少一个属于当前包。固有 impl 的目标名义类型必须属于当前包。

归属以声明所在的包为准，包括该包其他文件中的声明，而不是只要求属于同一模块。透明别名不会建立本地归属。对于泛型目标，只看最外层名义类型构造器：`Local[foreign::Value]` 属于本地，`foreign::Wrapper[Local]` 属于外部。`extern type` 绑定不会使底层 Go 类型变成本地类型；应使用本地声明的 trait 或名义包装类型。

<a id="inherent-impl"></a>

### 固有 impl

固有 impl 可定义方法和常量。关联类型定义仅支持用于 trait 实现。

同一类型可有多个固有 impl。同名成员的所有者类型或 impl 约束必须互斥；参数和返回类型不能区分重叠成员。方法与关联常量共用成员名称空间。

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

接收者由第一个参数名 `self` 标识；普通参数即使具有所有者类型，也不会使关联函数可以使用点语法调用。无接收者的关联函数通过 `Point::new(1, 2)` 调用；第一个参数为接收者的方法可通过 `point.sum()` 或 `Point::sum(point)` 调用。

泛型类型的固有 impl：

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

方法类型实参通常自动推断。需要显式实参时写 `box_value.map::[string](convert)`，关联形式写 `Box::[i32]::map::[string](box_value, convert)`。

具体和嵌套特化也支持关联构造器，例如 `impl Box[f64]` 和 `impl[T] Box[Vec[T]]`。在 `Box::[Vec[string]]::repeated("x")` 中，所有者类型实参为 `Vec[string]`，实现参数 `T` 则为 `string`。省略所有者类型实参会创建推断变量；`let value: Box[f64] = Box::empty();` 这样的预期结果可选择特化。若仍有多个候选，使用显式所有者类型实参；歧义查找会报告诊断。

<a id="method-parsing-and-ufcs"></a>

### 方法解析与 UFCS

对于具体值，使用：

```goml
value.render();
Render::render(value)
```

跨包方法语法要求 trait 位于当前文件的方法作用域：

```goml
use acme::render;
use render::Render;
```

多个可见 trait 定义同名方法时，预期结果类型可过滤不兼容的候选。对于 `dyn` 结果，这包括所有 trait 实参、关联类型绑定和附加约束。返回 `never` 的方法与任意预期结果类型兼容。这种表达式转换不会使 `Vec[never]` 等嵌套类型与 `Vec[i32]` 兼容。如果仍有多个候选，`value.render()` 会有歧义。使用 UFCS 显式选择：

```goml
let a = A::render(value);
let b = B::render(value);
```

泛型 trait 的 UFCS 在 trait 名后使用 `::[...]` 提供类型参数：

```goml
let number = Convert::[i32]::convert(token, 0);
let text = Convert::[string]::convert(token, "");
```

为元组和函数类型实现的 trait 方法，既可以通过普通方法调用使用，也可以通过 UFCS 使用。类型别名可以在关联调用和方法值中指定这些接收者类型。

trait 实现和方法候选搜索不会保留被拒候选的类型绑定。调整其他方面等价的实现声明顺序，不会选择不同的推断类型。

Trait 约束使相应方法可用于泛型值。通过泛型约束调用时，会使用实参类型和预期结果筛选同名候选，包括通过类型参数进行的关联调用。约束也允许通过类型参数使用关联调用和方法值，例如 `T::method()` 和 `T::method`；没有接收者的方法仍不能通过值调用。导入的 trait 短名、重命名导入和公开重新导出，在特化过程中保留泛型约束及 `where` 谓词中定义 trait 的身份。父 trait 和关联类型约束也以隐含约束参与方法解析。

<a id="associated-constants"></a>

### 关联常量

Trait 可要求常量或提供默认值。同一 trait 的方法和常量不能同名；关联类型名称属于独立的名称空间。固有常量遵循方法可见性规则；trait 实现常量继承 trait 可见性。通过 `Type::NAME`、`Type::[Arguments]::NAME` 或 `T::NAME` 这样的受约束参数读取常量。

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

初始化器支持字面量、常量路径、一元和二元运算以及复合常量构造。数值字面量可以从常量声明获得类型，例如 `const LIMIT: u64 = 16;`。初始化器不能调用普通函数或方法，不能引用运行时静态变量，也不能包含函数值。

初始化器中的比较必须使用内置标量操作。相等比较还允许元素满足该规则的定长数组和元组。即使使用运算符语法，也绝不允许调用用户定义的比较实现。泛型比较会通过函数和方法签名保留这一要求，并在类型替换后检查，包括跨包接口的情况。覆盖 trait 常量的默认值时，其比较要求也随之替换。

泛型实现可以在初始化器中使用其常量参数。非泛型的固有整数常量也可以提供数组长度。以下形式不受支持：

- 把 trait 关联常量用作模式，例如 `FixedBuffer::LIMIT` 或 `T::LIMIT`；[固有关联常量](#constant-patterns)可以使用
- 长度表达式中的 trait 关联常量
- 将带关联常量的 trait 用作 `dyn` trait

常量依赖在解析类型别名和具体的所有者类型实参之后检查，范围覆盖包内所有文件，并沿导入的泛型常量依赖继续检查。循环依赖会被拒绝；有限的依赖链没有深度阈值。`Capacity::LIMIT` 这样的 trait 限定访问需要能确定 `Self` 的上下文。常量类型无法确定它时，请使用具体的所有者类型。

<a id="dyn-trait"></a>

## `dyn Trait`

使用 `as dyn Trait` 将满足 dyn 安全 trait 的具体值转换为 trait 对象：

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

转换时，具体源类型还必须满足所有暴露实例方法的约束，包括继承的方法，以确保每个生成的分派入口都有效。方法调用和方法值使用对应分派入口已验证的约束证据；对象本身不会因此获得额外的 trait 约束。

预期 `dyn Trait` 值时，具体值不会隐式装箱。赋值、实参、返回、分支、构造器和集合操作都必须在转换处写 `as dyn Trait`。已有 `dyn Trait` 值仍可在兼容类型上下文间传递，无需再次转换。类型为 `never` 的源表达式会在转换前发散；转换表达式也具有 `never` 类型，不要求该类型实现目标 trait。

数值转换推断首先使用整个函数体的类型约束，包括转换之后的使用位置。推断中的数值字面量在默认类型（`isize` 或 `f64`）满足全部目标约束时使用默认类型。否则必须只有一个匹配的数值类型；多个匹配需要显式类型标注，不能按 impl 声明顺序选择。

`dyn` 值支持方法语法，也可使用 UFCS；父 trait 方法同样可用：

```goml
value.show();
Display::show(value)
```

关联类型在方括号中固定，可用于 dyn 分派的方法签名：

```goml
trait Source {
    type Item;
    fn get(self: Self) -> Self::Item;
}

fn read(source: dyn Source[Item = isize]) -> isize {
    source.get()
}
```

类型推断拒绝递归类型，包括经 trait 对象关联类型绑定形成的循环。拒绝循环时产生类型诊断，不会创建自引用推断变量。泛型替换和推断解析会遍历嵌套类型构造器，包括 trait 对象实参、关联类型绑定和附加约束。

泛型 trait 在关联类型绑定前接受位置类型实参，例如 `dyn Consumer[string, Error = IoError]`。每个必需泛型实参都须提供，每个关联类型必须且只能绑定一次。首个 `Name = Type` 绑定后的位置实参会被拒绝：

```goml
trait Consumer[T] {
    fn consume(self, value: T) -> string;
}

fn send(value: dyn Consumer[string]) -> string {
    value.consume("hello")
}
```

用 `+` 组合 dyn 安全 trait，通过一个对象暴露其方法。具体值必须以指定实参和关联类型实现每项约束：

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

父 trait 方法仍可用。只要 trait 实参匹配，dyn 类型也满足其主 trait、附加 trait 和父 trait 对应的泛型约束。泛型代码中的调用仍使用动态分派。泛型函数值使用 dyn 实参特化时，也保留其关联类型绑定。当对象公开的约束满足 blanket 实现的要求时，也可以调用该实现提供的方法。不同组成 trait 提供同名方法时，使用 UFCS 选择 trait，例如 `A::render(value)` 或 `B::render(value)`。泛型 trait 使用 `Consumer::[string]::consume(value, "hello")`。

约束顺序不改变对象类型：`dyn A + B` 与 `dyn B + A` 兼容。重复 trait 名会被拒绝，即使泛型实参不同。父 trait 路径对同一 trait 的泛型实参必须一致。子 trait 方法优先于从父 trait 继承的方法；无关同名方法需要 UFCS。

唯一名称的继承关联类型可在子 trait 上绑定，例如 `dyn Child[Item = isize]`，或在声明它的 trait 上绑定，如 `dyn Child + Parent[Item = isize]`。不同父 trait 声明同名关联类型时，分别在声明 trait 上绑定，如 `dyn Child + A[Item = isize] + B[Item = string]`。

当前 dyn 安全条件：

- 每个方法的第一个接收者参数必须恰为 `Self` 类型；
- 其他参数或返回类型不能直接出现 `Self`，包括嵌套 `dyn` 的实参、关联类型绑定和附加约束内部；允许 `Self::Item` 这样的已绑定投影；
- 方法不能声明类型参数或效应参数；
- Trait 不能声明关联常量或关联效应；
- 父 trait 参数不能直接包含 `Self`；由对象绑定解析的 `Self::Item` 等关联类型投影可以使用；
- 每个组成 trait 和父 trait 都必须满足这些规则。

当前限制：

- dyn 实参列表不支持 `dyn Fixed[4]` 这样的整数常量实参；
- 不支持从一种 dyn 对象类型转换为另一种，包括删除约束；
- 不支持解构 `dyn Trait`；支持绑定和通配符模式，包括别名和或模式包装。
