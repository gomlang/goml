<a id="go-interoperability"></a>

# Go 互操作

[English](bind-go.md) | [简体中文](bind-go.zh-CN.md)

[GoML 语言指南](../goml.zh-CN.md)

GoML 通过显式外部声明调用 Go。编译器检查声明的 GoML 类型，并信任绑定作者提供的签名。最终 Go 构建检查原生符号是否存在、可赋值性、方法集和泛型约束。`goml check` 和编辑器分析不加载 Go 包元数据。

```goml
use std::ffi;

#[go_type("os", "File")]
extern type File;

#[go_ffi("os", "Open")]
extern fn open_file(name: ffi::String) -> (ffi::Ptr[File], ffi::Error);

#[go_method("Close")]
extern fn close_file(file: ffi::Ptr[File]) -> ffi::Error;
```

外部类型默认不透明，其导入路径、Go 名称和声明的类型实参共同标识该类型。可以按需声明字段、方法或底层[整数](#external-integers-and-constants)、[切片、映射或字符串](#external-containers)表示。普通分析依据这些声明，不会自动发现成员、规范化 Go 别名或推导接口结构。`#[go_interface]` 接受显式原始类型、trait 签名和方法映射，Go 编译器会对照真实接口检查生成的适配器。

本地 Go 适配层和 Go 依赖使用模块根目录的 `go.mod`。普通项目构建禁用 Go 工作区模式，根据是否存在 `go.mod` 选择模块模式，其他依赖和工具链行为沿用用户的 Go 环境。Go 库导出和原生 SIMD 构建仍采用只读、离线的模块处理方式，要求提前准备依赖。Unicode 有效性、所有权、可变性和并发保证仍属于显式适配器契约；Go 编译成功并不能证明这些性质。

最终 Go 构建检查可达的使用处。要同时验证未使用的声明，请运行 [`goml check --verify-go`](#declaring-go-bindings)。要在现有 Go 包内调用 GoML，请参阅[同包生成](#in-package-go)。

完整边界规则见 [Go FFI](#go-ffi)，显式指针和方法绑定见[文件读取示例](../../goml/testdata/ffi/file-read/README.zh-CN.md)，反向调用见[导出 Go 库](#exporting-a-go-library)。

<a id="go-ffi"></a>

## Go FFI

可运行的[文件读取夹具](../../goml/testdata/ffi/file-read/README.zh-CN.md)综合展示原始指针、方法、共享字节缓冲区、部分读取、错误身份、显式 Close 和 Go↔GoML 结果传输。

类型化 Go FFI 将顶层 GoML 声明绑定到导出的包级 Go 函数：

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

属性第一个实参是 Go 导入路径，第二个是导出的 ASCII Go 标识符。GoML 函数名是本地名，可不同于 Go 符号。在 `extern fn` 前加 `pub` 可通过其他 GoML 包暴露绑定；接口和 Core 产物保留 Go 导入路径及符号。对于 Go 泛型函数，还可以指定[显式 Go 类型实参](#external-structs-and-methods)。

使用 `#[go_type("time", "Duration")] pub extern type Duration;` 绑定不透明 Go 类型。GoML 名可不同于 Go 对象名。声明不能有主体或 `= Type` 目标。导入路径、Go 名和类型实参共同标识类型：`Duration` 不同于 `i64`，而两个 GoML 包绑定的 `time.Duration` 共享类型。值可通过普通 GoML 函数和显式类型的外部调用传递；生成的 Go 使用原始 Go 类型。如需读取所选字段，请声明[外部结构体](#external-structs-and-methods)。

```goml
#[go_type("time", "Duration")]
extern type Duration;

#[go_ffi("time", "Sleep")]
extern fn sleep(duration: Duration) -> ();

fn wait(duration: Duration) -> () {
    sleep(duration)
}
```

对于不透明的 Go `type Point struct { X, Y int64 }`，可以绑定所在 Go 包中的 `NewPoint` 和 `PointX` 等辅助函数。

```goml
#[go_type("example.com/geometry", "Point")]
extern type Point;

#[go_ffi("example.com/geometry", "NewPoint")]
extern fn point(x: i64, y: i64) -> Point;

#[go_ffi("example.com/geometry", "PointX")]
extern fn point_x(value: Point) -> i64;
```

`use std::ffi;` 暴露 `ffi::Ptr[T]`，它是指向 `T` 的原始 Go 指针的透明写法。源码中没有 `*T` 类型语法。

- `ffi::null()` 构造一个类型由上下文推断的 nil 指针，`ffi::is_nil(value)` 检查是否为 nil。例如，`let empty: ffi::Ptr[Cell] = ffi::null();` 声明一个 nil 指针。两者也都是普通函数值。
- 非空指针只能通过显式 Go 绑定进入。GoML 不能从整数或 `Ref` 构造指针。
- 在函数、闭包或容器之间传递指针，从不复制所指向的对象。
- 包含 nil 的 `Option::Some` 仍不同于 `Option::None`。

单独声明的 Go 别名（如 `extern type Handle`）保持不透明，不会被规范化为 `ffi::Ptr[Cell]`。它不能传给 `ffi::is_nil()`，也不能接收 `ffi::null()` 的值。请在绑定签名中使用显式的指针表示，或为不透明类型绑定 Go 辅助函数。

通过 `#[go_method("Method")] extern fn` 绑定 Go 方法；第一个参数为接收者。声明必须单态，且恰好有一个 ABI 属性。方法名必须为导出的 ASCII Go 标识符。最终 Go 构建检查接收者实际方法集：仅指针方法要求适当的指针接收者，值方法也可通过指针调用。不会对复制的值隐式取地址。接口和提升方法遵循相同 Go 规则。绑定可公开、跨包导入或作为普通函数值传递，且始终仅限运行时，即使从产物加载也一样。

```goml
use std::ffi;

#[go_type("example.com/shim", "Cell")]
extern type Cell;

#[go_method("Read")]
extern fn read(cell: ffi::Ptr[Cell]) -> i64;

#[go_method("Write")]
extern fn write(cell: ffi::Ptr[Cell], value: i64) -> ();
```

这些绑定生成 `(*shim.Cell).Read(cell)` 等 Go 方法表达式。nil 接收者原样传给 Go 方法，包括该方法定义的 panic 或特殊 nil 行为。方法不会自动分配对象、关闭资源或将错误转换为 `Result`。取得非空值仍需显式 Go 绑定。

`ffi::Error` 是原始的可空 Go `error` 接口。`ffi::nil_error()` 构造 nil 接口；`ffi::error_is_nil(value)` 检查接口是否为 nil。持有带类型 nil 指针的接口不是 nil。错误在函数、闭包和产物间保留原对象及错误链。原始 `(T, error)` 返回仍是元组；包含 nil 错误的 `Option::Some` 仍不同于 `None`。

`ffi::NonNilError::from_error(error)` 对 nil 接口返回 `None`，对非 nil 接口（含带类型 nil 错误）返回 `Some`。其私有存储不能直接构造；`as_error()` 返回原错误。因此 `Result[T, ffi::NonNilError]` 不能接受 `Err(ffi::nil_error())`。此包装器不调用 `Error()`，也不检查具体错误载荷。

`ffi::Outcome::new(value, error)` 在公开 `value` 和 `error` 字段中保留两个结果，包括失败时同时返回的部分值。显式命名的 `into_result_discarding_value_on_error()` 适配器返回 `Result[T, ffi::NonNilError]`：仅成功时保留值，失败时丢弃值。此转换不会自动发生。例如：

```goml
let (count, error) = read(buffer);
let outcome = ffi::Outcome::new(count, error);
let partial_count = outcome.value;
let result = outcome.into_result_discarding_value_on_error();
```

反向转换也需显式进行。`ffi::Outcome::from_raw_result(result, failure_value)` 接受 `Result[T, ffi::Error]`，返回 `Result[ffi::Outcome[T], ffi::BoundaryError]`。`Ok(value)` 产生该值和 nil Go 错误。`Err(error)` 使用调用者提供的失败值并保留错误。若错误是真正的 nil 接口，转换以 `BoundaryError::NilError` 失败，消息为 `Go FFI boundary rejected Err(nil)`。带类型 nil 错误仍是失败。即使输入为 `Ok`，失败值实参也正常求值。

`ffi::Outcome::from_result(result, failure_value)` 接受 `Result[T, ffi::NonNilError]` 并应用相同边界检查。`outcome.into_tuple()` 返回用于显式 Go 调用的精确 `(value, error)` 对；不会规范化部分结果或 nil 值。这些适配器都不臆造默认失败值，也不会隐式将契约错误变成 Go 成功。

`ffi::error_matches(value, target)` 使用 Go `errors.Is`，包括包装链、自定义 `Is` 方法和 Go 的 nil 匹配语义。`NonNilError::matches(target)` 为已检查包装器提供相同操作。匹配比较原始错误对象和错误链，从不比较消息字符串。

`NonNilError::message_bytes()` 调用原始 Go `Error()` 方法，返回其字节的新 `std::bytes::Bytes` 副本。`message()` 返回 `Result[string, std::utf8::Utf8Error]`，接受有效 UTF-8，拒绝无效字节而不替换。访问消息不替换存储的错误。带类型 nil 接口可进入已检查包装器，因此底层 Go 方法的 nil 处理、副作用和 panic 仍由其自身决定。这些 API 不捕获 Go panic，也不隐式将错误转为字符串。

泛型外部声明如 `#[go_type("example.com/shim", "Box")] extern type Box[T];` 接受 `Box[i64]`，以及泛型 GoML 代码中的符号形式 `Box[T]`。每个形参都写成 `T` 这样的类型名称。GoML 检查声明参数数量，并跨包和产物保留外部身份及实参。不查询 Go 声明、不检查约束、不展开别名。最终 Go 编译检查特化后可达的具体实例，包括实际类型和实参能否作为合法运行时值。未使用的泛型函数可能不产生 Go 实例。查询和 LSP 分析使用相同的已声明不透明类型。

外部调用 ABI 支持生成的 Go 表示可直接赋值的值。原始边界类型和适配器详见后续各节：

| GoML 类型 | Go 表示 |
| --- | --- |
| `bool`、数值基本类型、`string` | 对应 Go 基本类型 |
| 带具体实参的外部具名类型 | 原始 Go 包类型，不创建新的定义类型 |
| `ffi::Ptr[T]` | 可空 Go 指针 `*T` |
| `ffi::Error` | 可空 Go `error` 接口 |
| `ffi::String` | 保留任意字节的 Go `string` |
| `ffi::Rune` | 不做标量验证的 Go `rune` / `int32` |
| `ffi::RawSlice[T]` | 可空 Go 切片 `[]T` |
| `ffi::RawMap[K, V]` | 键可比较的可空 Go 映射 `map[K]V` |
| `char` | `rune` / `int32` |
| `byte` | `byte` / `uint8` |
| 直接作为参数或返回值的 [`#[repr(T)]` 枚举](#integer-enums) | `T` 对应的 Go 整数 |
| `[T; N]` | `[N]T` |
| `Slice[T]` | `[]T` |
| `MutSlice[T]` | `[]T` |
| `ffi::Func[F]` | 签名为 F 的可空 Go 函数；空元组/扁平元组结果对应零个/多个 Go 结果 |
| `Channel[T]` | `chan T` |
| `Sender[T]` | `chan<- T` |
| `Receiver[T]` | `<-chan T` |
| 直接 `dyn Marker` 参数或单个返回值 | 通过 trait 对象 `data` 字段传递 Go `any` |
| `()` 返回 | 无结果的 Go 函数 |
| `(A, B, ...)` 返回 | 同顺序的多个 Go 结果 |

元组类型仅支持作为完整返回类型。元组元素及数组、切片、通道元素本身也必须满足 FFI 安全。参数不能是 `()`。

`dyn Marker` 仅支持直接参数或完整的单返回类型。`Marker` 必须严格为空：不能声明泛型参数、谓词、父 trait、关联类型或方法，`dyn` 类型不能有实参、关联类型绑定或附加约束。产物验证在声明函数的包内解析本地未限定标记名，包括私有标记。包装器将对象的 `data` 字段作为 Go `any` 传递，再将返回 Go 值包装回空标记对象。空标记对象暂不支持嵌套在元组、数组、切片或通道内。

声明必须单态。GoML 检查声明的边界形态，并信任显式签名。`goml check` 和编辑器分析不检查原生包。最终 Go 构建根据实际符号、接收者方法集、可赋值性和泛型约束验证生成调用。错误声明在该构建步骤失败；未使用的绑定可能不会生成代码，因此也可能不会被检查。即使底层表示匹配，`time.Duration` 这样的 Go 具名类型仍不同于 GoML `i64`。

最终可执行文件构建使用选定的 Go 可执行程序、目标、标志、模块策略和生成的调用方目录。Go 检查导入合法性，包括 `internal` 限制。普通构建禁用 Go 工作区模式，并根据模块根是否存在 `go.mod` 选择模块模式；其他 Go 依赖和工具链行为遵循用户 Go 环境。不会额外实施 FFI 专用只读或离线策略。Go 库导出和原生 SIMD 构建保留只读、离线模块处理，请单独准备依赖。Go 构建成功不能证明 Unicode、可变性、生命周期或并发契约。返回空元组的旧绑定可能丢弃 Go 结果；普通调用保留 Go 泛型推断和可变参数调用规则。

此 ABI 不支持 `Vec`、`Ref`、`HashMap`、`Option`、`Result`、用户结构体、没有整数表示的枚举、非空 trait 对象、普通 GoML 函数值、嵌套元组、泛型函数声明、隐式回调转换、自动 Go 对象生命周期管理和自动 `error` 转换。适配此类 API 时，编写带导出函数和 FFI 安全参数的小型 Go shim：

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

GoML 模块根包含 `go.mod` 时，`goml build`、`goml run` 和测试链接以模块模式调用 Go，从而可导入本地 shim 包及声明的 Go 模块依赖。Go 工作区模式仍禁用。无 `go.mod` 时保留现有关闭模块的行为。模块模式 Go 构建始终执行，并将依赖和源码新鲜度交给 Go 自身构建缓存，因此会观察到 `go.mod`、`go.sum` 和本地 `.go` shim 的变化。

调用方法可选用显式 `go_method` 绑定，也可声明 `extern impl` 块。动态符号查找和 C ABI 互操作需要独立机制。

<a id="integer-enums"></a>

### 整数枚举

非空且仅含无载荷变体的枚举标注 [`#[repr(T)]`](../language/types.zh-CN.md#discriminants-and-integer-conversion) 后，可以在 `extern fn` 或 `go_export` 边界映射为 `T` 对应的 Go 整数。每个变体映射到自身的判别值。枚举可以直接作为参数、单个返回值或多个顶层返回值之一。这一映射不适用于嵌套位置，例如数组元素、切片元素、指针目标或回调签名。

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

导出的 Go 签名为 `func Reverse(uint8) uint8`。将 `1` 的二进制位顺序反转会得到 `128`，反之亦然。**未声明的编码进入 GoML 时会触发 panic**，无论它来自外部函数的返回值还是导出函数的参数。如果需要可恢复的处理方式，可以接收原始整数，派生 `EnumValue`，并处理 `Bits::from_value(code)` 返回的 `None`。入站映射还需遵循[构造器可见性](../language/packages.zh-CN.md#variant-visibility)规则。

<a id="external-structs-and-methods"></a>

### 外部结构体和方法

`extern struct` 列出当前 GoML 包使用的 Go 字段。保留字段原名和原类型。生成的代码直接选择原对象上的字段，无需指定字段偏移、创建替代 Go 结构体或断言布局。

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

视图支持值和指针。通过 nil 指针访问字段遵循 Go 的 panic 语义。字段默认只读，标有 `mut` 才能写入。通过嵌套值字段写入时，各层包含该字段的值也需要可写权限。字段视图仅在声明它的 GoML 包内授权访问。公开外部类型可跨包传递，但不会赋予使用者字段访问权。省略的字段不可访问。结构化匹配需要另建 GoML 表示。

在非泛型 `extern struct` 上加 `#[go_construct]`，即可在声明它的 GoML 包里用具名字段构造值。字面量使用带该属性的视图名，必须为视图中的每个字段（包括只读字段）恰好提供一个初始值。GoML 按源码顺序求值。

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

生成的 Go 字面量 `image.Point{X: x}` 让 `Y` 保持零值。只有所有省略字段都允许使用 Go 零值时，才适合用视图构造值。使用私有字段名时，代码必须生成到该字段所属的 Go 包里。字面量构造的是值。需要指针、自定义初始化或维护类型不变量时，请绑定 Go 构造函数。外部视图不支持 `..base` 更新。

只读字段禁止替换字段本身。字段声明的类型决定可以对其内容执行的操作。这里的 `Slice` 禁止直接替换参数槽，指向的节点仍可变化，底层数组也可经其他别名修改。需要同步维护计数等不变量时，请调用原生 Go 方法。

使用 `extern impl` 显式选择方法。请把指针方法绑定到指针类型或其别名上。Go 构建会检查实际方法集。对于 Go 泛型函数，每次绑定一个具体签名。显式类型实参支持 Go 标量名称、`error`、`any`、指针和切片。

```goml
#[go_ffi("slices", "Clone[[]int32]")]
extern fn clone_values(xs: Slice[i32]) -> Slice[i32];
```

<a id="external-containers"></a>
<a id="named-slices-maps-and-strings"></a>

### 命名切片、映射和字符串

非泛型 Go 类型可以声明其底层切片、映射或字符串表示。生成的 Go 签名保留原始类型名。使用 `as` 在命名类型与声明的准确表示之间双向转换。两个不同的命名类型仍需分别转换。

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

- `Slice[T]` 支持索引、迭代和切片方法。允许修改元素时，声明为 `ffi::RawSlice[T]` 或 `MutSlice[T]`。转换保留 nil、长度、容量和共享底层数组。
- `ffi::RawMap[K, V]` 保留原始 Go 映射。索引不存在的键得到零值。使用 `counts.lookup(name)` 可得到 `(value, present)`。命名映射也支持 `len()`、`is_nil()`、`set(key, value)` 和 `delete(key)`。向 nil 映射写入时会像 Go 一样 panic。已知底层表示为切片或映射的类型不能作为键。
- `ffi::String` 保留任意字节。使用 `ffi::string_text(name as ffi::String)` 校验并转换为文本。只有输入保证为 UTF-8 时才声明为 `string`。两种形式都支持相同命名类型的值之间的拼接与比较。文本形式还支持 GoML 字符串方法。

显式绑定的 Go 方法优先于底层表示的方法。使用 `goml check --verify-go` 对照 Go 检查声明，也会检查程序未使用的类型。

<a id="external-integers-and-constants"></a>
<a id="named-integers-and-constants"></a>

### 命名整数和常量

为非泛型 Go 整数类型声明准确的底层整数表示。上下文整数字面量、算术、比较、移位和位运算会在适用时保留命名类型。使用 `as` 显式转换整数。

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

`extern const` 引用原始 Go 符号。匹配时保留后备分支。普通检查无法获取原生常量值用于编译期求值或穷尽性分析。同一 Go 类型的两个绑定共享类型身份。若要区分一个 Go ID 类型的两种用途，请用不同的 GoML 类型包装这个 ID。

<a id="go-interface-wrappers"></a>

### Go 接口包装器

模块编译中，顶层 trait 上的 `go_interface` 生成持有显式绑定的原生 Go 接口并转发方法的包装器：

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

第一个实参是原始类型路径，可指向导入的外部类型。第二个是未限定包装器名，其可见性随 trait。具名字符串实参将每个声明的 trait 方法映射到恰好一个导出 Go 方法。GoML 检查 trait 映射完整性、重复/未导出名称和声明的原始边界类型。生成类型/辅助名称及保留包装器成员不能与用户声明冲突。最终 Go 构建检查真实原生接口和方法签名；GoML 不发现其方法集。

`ReaderAdapter::from_go(raw)` 将原接口值存入私有字段；`wrapper.into_go()` 返回它。二者保留 nil 接口、带类型 nil 接收者及所引用 Go 对象身份。转发调用保留 Go 接收者行为，包括 nil 处理和 panic。不替换接收者，也不自动关闭。原始 Go 接口仍不同于 `dyn Reader`；用 `wrapper as dyn Reader` 显式转换为 GoML trait。

方法签名使用显式原始边界：文本使用 `ffi::String`/`ffi::Rune`，切片使用 `ffi::RawSlice`。在调用方显式应用复制/共享适配器。所有 Go 结果均保留：`()` 表示无结果，`(isize, ffi::Error)` 同时保留部分计数和原错误。普通 GoML 文本、只读切片、隐式闭包和运行时容器不会自动转换成接口方法边界。

`ReaderAdapter::from_trait(value: dyn Reader)` 创建由生成的 Go 桥接支撑的包装器。用 `ReaderAdapter::from_trait(implementation as dyn Reader).into_go()` 将 GoML 实现传给 Go。类型化转发闭包在创建函数返回后仍保留所提供 trait 对象。Go 调用保留共享捕获状态和每个返回分量；panic 在同一 goroutine 传播。生成的桥接包含编译期 Go 接口满足性断言。结果接口非 nil，即使提供的 trait 对象包装 nil 原始接口也如此。`from_go`、`into_go` 和 `from_trait` 是包装器保留方法名。取消订阅和关闭资源仍由调用者显式负责。

适配器要求原始外部类型和带实例方法的非泛型 GoML trait，不能有父 trait、关联类型或额外方法谓词。显式签名和映射提供生成桥接所需信息。最终 Go 构建检查原始类型是否为可用接口，以及生成桥接是否满足它，包括嵌入方法和签名兼容性。仅约束用途的接口不能用作 Go 运行时值。

<a id="raw-go-function-values"></a>

### 原始 Go 函数值

`ffi::Func[F]` 是可为空的原始 Go 函数值，与签名为 `F` 的 GoML 闭包不同。例如，`ffi::Func[(i64) -> (i64, ffi::Error)]` 表示 Go 的 `func(int64) (int64, error)`，`ffi::Func[() -> ()]` 表示 `func()`。`F` 必须解析为参数和结果均 FFI 安全的函数签名。函数不能作为原始映射的键。

这些要求在整个程序范围内强制检查：

- 泛型结构体和枚举实例化之后同样适用，包括未使用的签名以及从其他包导入的私有字段。
- 即使公开签名中没有出现原始类型，泛型函数体也会推断原始函数的 ABI 要求。这些要求通过调用和函数值传播，并保留在包接口中。
- 默认 trait 方法体保留自身的要求。使用默认实现的实现必须满足这些要求；显式覆盖的方法不继承未使用的默认方法体的要求。

`ffi::func_nil()` 构造签名从上下文推断的 nil，`ffi::func_is_nil(value)` 检查它。Go 返回的值可通过包、泛型函数、容器和捕获它的 GoML 闭包传递，不丢失 Go 闭包环境。包含 nil 函数的 `Option::Some` 仍不同于 `Option::None`。Go 绑定可接收这些原始值并在 Go 中调用。不能用 GoML 调用语法直接调用原始函数，不支持隐式闭包转换或结构体构造。

```goml
use std::ffi;

fn empty_callback() -> ffi::Func[(i64) -> i64] {
    ffi::func_nil()
}
```

`ffi::func_from_closure(value)` 显式将 GoML 函数或闭包转为非 nil 原始 Go 函数。`ffi::func_to_closure(value)` 对 nil 返回 `None`，否则返回可调用 GoML 闭包 `Some(closure)`。两个方向都保留捕获状态；转换同签名的两个闭包时仍保留各自环境。捕获的 `Ref` 单元保持普通共享行为。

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

转换会生成一个类型化的 Go 方法值，它保留原函数及其环境。GoML 闭包仍会经过闭包提升。空元组结果和扁平元组结果会在 GoML 存储与 Go 的零个或多个结果之间显式转换。原始错误和其他受支持的原始值原样传递。

回调的文本值必须使用 `ffi::String` 或 `ffi::Rune`。普通的 GoML `string` 和 `char`（包括位于数组、切片、通道或原始映射中的）会在对转换调用和转换函数值进行类型检查时被拒绝。请在回调内部进行带检查的 Unicode 转换，并为失败结果显式选择一种形态。

泛型转换要求通过调用和包接口传播。默认 trait 方法单独保留这些要求，因此显式覆盖不会继承未使用的转换要求。

只有转换调用才会执行转换。存储原始函数、检查它是否为 nil 或经原生绑定传递它，都不会执行转换。原始指针、外部不透明类型和嵌套的原始函数值按句柄传递，不检查其内部内容。

适配器不添加同步、全局注册表、反射或隐式的 panic 恢复。

**panic。** panic 沿同一 goroutine 传播，可穿过两个转换方向，栈展开时 Go 和 GoML 的 defer 都会运行。panic 绝不会自动变成错误结果。要恢复，需使用显式的 `std::panic::catch` 边界，或由调用方提供、在该 goroutine 中使用 `defer`/`recover` 的 Go 适配器。两者都无法恢复其他 goroutine 中的 panic，也无法拦截进程退出。`panic::resume` 在内部运行时包装器中保留所捕获 panic 的诊断信息，因此 Go 调用方在 resume 之后 recover 时看到的是该包装器，而不是原载荷的动态类型。

**生命周期与并发。** 注册回调的 GoML 调用返回后，Go 仍可保留转换后的回调，在另一个 goroutine 中调用它，或递归重入 GoML。捕获的状态通过 Go 函数值保持可达。并发修改需要普通的同步；转换不会让 `Ref` 变得线程安全。

可运行的[回调订阅夹具](../../goml/testdata/ffi/callbacks/README.zh-CN.md)覆盖显式注销、受控异步分派、并发原子更新、递归重入和注册压力。注销会移除其回调引用；已选中的调用仍可能执行，因此调用方在释放捕获资源前等待相应批次。GC 可达性和注册生命周期是不同概念。夹具及其生成的 Go 程序使用竞态检测器测试。Go 库导出支持符合签名限制的原始 `ffi::Func` 值。请显式转换 GoML 闭包。

可执行文件、测试和库模块链接在生成的 Go 字符串常量 `_goml_source_origins` 中嵌入带版本 JSON 索引，将保留的函数及回调适配器关联到外层 GoML 声明。共享适配器可有多个源码条目。外部调用包装器还标识实际使用的 extern 声明，包括 `go_method`；同一原生目标的未使用别名被排除。索引记录规范符号、源包、包相对源文件和声明名称位置，包括显式定义的 impl 方法；它不是表达式级栈追踪行号表。

索引具有 `version: 1`、`scope: "enclosing-declaration"` 和 `entries` 数组。条目包含 `generated_symbol`、`source_symbol`、`source_package`、`source_file`、`start`、`end`、`line` 和 `column`；回调方法用 `ReceiverType.Apply` 作为生成符号。解析 JSON 前先解码 Go 字符串字面量。

<a id="raw-go-strings"></a>

### 原始 Go 字符串

`std::ffi::String` 表示任意 Go 字符串字节，不同于 GoML Unicode `string`。跨外部调用、包接口、泛型函数和捕获闭包传递时字节不变。不支持隐式转换或直接构造。

| 显式适配器 | 结果与策略 |
| --- | --- |
| `ffi::string_from_bytes(bytes::Bytes)` | `ffi::String`；复制字节，包括无效 UTF-8 和 NUL |
| `ffi::string_from_text(string)` | `ffi::String`；保留已验证文本 |
| `ffi::string_bytes(ffi::String)` | `bytes::Bytes`；返回独立可变字节副本 |
| `ffi::string_text(ffi::String)` | `Result[string, utf8::Utf8Error]`；验证 UTF-8，不替换无效字节 |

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

用 GoML `string` 声明的旧外部绑定保留现有受信文本契约。Go 生产者可能返回任意字节时，使用 `ffi::String`。GoLibrary 导出可用 `ffi::String` 选择原始字节策略。公开的 `go_export` 签名拒绝普通 GoML `string` 和 `char`。请在边界使用显式带检查适配器。

<a id="raw-go-runes"></a>

### 原始 Go rune

`ffi::Rune` 是 `i32` 的透明别名，与 Go `rune` 一致。原始值可以为负、代理码点或超出 Unicode 标量范围。`ffi::rune_from_char(char) -> ffi::Rune` 保留有效字符。`ffi::rune_char(ffi::Rune) -> Result[char, ffi::BoundaryError]` 检查标量范围，无效输入返回 `InvalidRune(original_value)`，从不替换成替换字符。这些适配器使用普通类型别名和函数语法。

<a id="raw-go-slices"></a>

### 原始 Go 切片

`ffi::RawSlice[T]` 是 `MutSlice[T]` 的别名，直接表示 Go `[]T` 头。头赋值复制长度、容量和底层存储引用，不复制元素。现有带检查索引和子切片方法仍可用。

| 适配器或操作 | 策略 |
| --- | --- |
| `ffi::slice_nil::[T]()` / `ffi::slice_is_nil(value)` | 保留并区分 nil 与非 nil 空切片 |
| `ffi::slice_capacity(value)` | 返回原始头的容量 |
| `ffi::slice_append(value, item)` | 返回 Go append 的新头；保留它才能观察新长度 |
| `ffi::slice_shared(vector)` | 共享可变元素存储，使用 Vec 头的快照 |
| `ffi::slice_from_vec_copy(vector)` / `ffi::slice_copy(value)` | 将元素复制到独立存储 |
| `ffi::slice_to_vec_copy(value)` | 将元素复制到新 Vec |
| `ffi::slice_trusted_readonly(value)` | 在绑定作者承诺下，通过只读 `Slice[T]` 视图共享存储 |

复制为浅复制：复制指针切片会隔离元素槽，但所指对象仍共享。空输入的复制适配器生成非 nil 空分配，不保留 nil 身份或剩余容量。追加可能复用底层存储，也可能分配新底层数组；Go append 和 Vec append 都不更新先前复制的头。Go 写入通过共享底层存储的别名可见。所有适配器都不添加同步。

`trusted_readonly` 是作者对存储适合只读使用的显式承诺，包括协调其他写入者；Go 签名无法证明此承诺。转换不冻结原切片，也不递归冻结引用对象。需要独立元素存储时先复制。Vec 和 HashMap 仍无隐式外部转换。

```goml
use std::ffi;

fn append_header() -> bool {
    let original: ffi::RawSlice[i64] = ffi::slice_nil();
    let updated = ffi::slice_append(original, 7);
    ffi::slice_is_nil(original) && updated.len() == 1
}
```

Go 导出直接传递切片头。只读视图使用 `Slice[T]`，原始可变 Go 切片头使用 `ffi::RawSlice[T]`。两者都共享底层存储。

<a id="raw-go-maps"></a>

### 原始 Go 映射

`ffi::RawMap[K, V]` 直接表示 Go `map[K]V`，不同于 GoML `HashMap[K, V]`。在赋值、外部调用、包接口、泛型和捕获闭包间保留 nil 和共享存储。对别名的 Go 操作观察到相同条目。索引沿用 Go 语义。键不存在时，`m[k]` 返回零值，`m[k] = v` 会写入共享映射。需要区分键是否存在时，请使用 `ffi::map_get(m, k)`。

含有可达存在类型载荷的枚举不能用作原始映射的键，因为具体布局取决于程序构造的隐藏类型。如果映射值是[带索引的枚举](../language/types.zh-CN.md#indexed-enums-gadts)，或是按值包含此类枚举的复合类型，请使用 `ffi::map_get(m, k)` 读取。编译器拒绝 `m[k]` 这样的原始查找，因为键缺失时的零值可能无法由任何变体构造。泛型函数特化时也会进行这项检查。写入仍可使用 `m[k] = v`。

`ffi::map_nil::[K, V]()` 产生 nil `ffi::RawMap[K, V]`。`ffi::map_is_nil(value) -> bool` 区分 nil 和已分配空映射。包含 nil 的 `Option::Some` 仍不同于 `None`。原始类型没有公开结构体构造器，也不能与 `HashMap` 隐式互转；二者的存储、哈希和相等契约不同。原始映射语法使用普通限定泛型别名和函数。

| 操作 | 语义 |
| --- | --- |
| `ffi::map_new::[K, V]()` | 分配非 nil 空原始映射 |
| `ffi::map_len(value)` | 条目数；nil 长度为零 |
| `ffi::map_get(value, key)` | `Option[V]`；区分缺失与存在的零值或 nil 值 |
| `ffi::map_set(value, key, item)` | 使用 Go 相等规则插入或替换；写入 nil 映射保留 Go 的 panic |
| `ffi::map_delete(value, key)` | 存在则删除；缺失键和 nil 映射不做操作 |
| `ffi::map_copy(value)` | 独立条目存储，值为浅复制；保留 nil |

赋值和传参共享条目存储。需要独立条目时用 `map_copy`。副本中的指针值仍引用原对象。复制直接遍历键值对，因此即使 NaN 不能通过相等查找，以 NaN 为键的条目仍保留值。这些操作均不冻结存储、不引入同步，也不转换 HashMap 哈希语义。

```goml
use std::ffi;

#[go_ffi("example.com/myapp/goshim", "Entries")]
extern fn entries() -> ffi::RawMap[i64, i64];

fn available() -> bool {
    !ffi::map_is_nil(entries())
}
```

对于含有 [`#[boxed]` 载荷](../language/types.zh-CN.md#payload-storage)的枚举，原始 Go 映射键按指针身份比较载荷。字段相等但分别构造的值可以是不同的键。需要结构化比较时，请使用 GoML `HashMap` 并派生 `PartialEq`、`Eq` 和 `Hash`。

原始映射的键必须满足 Go 的可比较规则。最终的 Go 编译器会实施这些规则，GoML 则尽可能提前检查，使错误在 Go 构建之前就出现。

**被拒绝的键类型。** GoML 拒绝已知不可比较的键：切片、原始映射、包含它们的数组或元组，以及含有此类字段的本地结构体。它也拒绝声明为切片或映射表示的命名键。指向不可比较类型的指针仍是合法的键。推断出的泛型应用在推断完成后检查。重复的本地泛型包装器在每个具体实例上检查：若 `Key[T]` 直接存储 `T`，则 `Key[Key[RawSlice[i64]]]` 会被拒绝；只存储指向 `T` 的指针的包装器仍可比较。递归的结构体布局，以及超过 64 层嵌套结构体实例的结构检查，会产生可恢复的诊断。

**枚举键。** GoML 使用与生成 Go 代码相同的表示规划器检查枚举键：

- 以紧凑结构体存储的枚举，若存储的载荷字段不可比较，会被拒绝。
- 以接口存储的枚举和以指针存储的递归枚举遵循 Go 的静态可比较规则。若动态载荷不可比较，以接口表示的键仍可能在 Go 哈希运算中 panic，因此接受其静态类型并不意味着每个值都能用作键。
- 泛型枚举的键要求在特化后检查。依赖接口保留私有布局形状，但不导出私有名称或字段。

**隐藏类型。** 对于不透明返回背后编译器已知的隐藏类型，按其隐藏表示检查。泛型不透明返回类型保留其要求，直到实参确定。公开 GoML 结构体的接口携带私有字段的可比较性摘要，因此下游检查可以遵循这些限制，而看不到字段名或类型。摘要可能依赖泛型实参；未知的隐藏结构绝不能证明可比较。产物解码器也会拒绝直接不可比较的键形态。对于其他外部键，由最终的 Go 构建检查实际字段和具体类型实参；GoML 分析不导入任何原生字段结构或约束。

**推断出的要求。** 模块检查会从泛型函数体推断可比较性要求，包括经由函数值和嵌套闭包到达的要求：

- 包检查跨文件传播这些要求，直到签名稳定，设有可恢复的 256 轮限制。
- 导出函数的接口保留推断出的要求，因此下游模块可以在构建 Go 之前拒绝无效的键。
- 私有的结构化键包装器被归约为它所需要的类型参数或关联类型投影。
- 这些谓词没有供用户书写的约束语法，也不引入 let 泛化。
- 仅源码的依赖分析会检查依赖的函数体（包括未保存的源码覆盖），并在检查调用方之前保留其推断要求。
- 结构体和枚举的接口还会保留存储在字段或变体载荷中的映射的键要求，包括私有存储和别名。这些要求在名义声明之间传播，设有可恢复的 256 轮限制，并在具体类型应用处替换。
- 每项推断出的键要求最多包含 4096 个类型节点和 128 层嵌套。编译器在构造替换结果之前检查其大小，因此递归增长的泛型要求会产生诊断，而不会耗尽内存。递归类型应用通过其声明的要求检查，不会反复展开布局。
- 默认 trait 方法单独保留推断出的映射键要求，与方法声明的约束分开。使用默认方法体的实现，必须在替换接收者和关联类型之后满足这些要求。显式覆盖的方法不继承未使用的默认方法体的要求。

Go 导出保留原始映射，包括 nil。原始映射不添加同步，也不自动深复制。

<a id="declaring-go-bindings"></a>

### 声明 Go 绑定

可手写声明，也可用 `goml bind-go` 生成可审查的源码。例如，要选择[宿主包](#in-package-go)中的一个私有类型，请将以下表加到 GoML 清单中。

```toml
[bindings.graph]
package = "example.com/graph"

[bindings.graph.node]
fields = ["weight"]
methods = ["scaled"]
```

为生成的声明保留独立文件。删除等价的手写声明，并在调用处使用生成的名称。此选择下，指针类型为 `ffi::Ptr[Node]`，方法调用写作 `n.scaled(2)`。在 GoML 模块内执行以下命令。

```sh
goml bind-go --in-package --output bindings.goml
goml bind-go --in-package --output bindings.goml --check
goml check --verify-go
```

`--check` 比较预期源码与磁盘文件。`--verify-go` 请求原生验证所声明的绑定，包括未使用的声明。验证涵盖精确的 Go 类型、底层整数表示、所选字段、方法集、常量和接口适配器。这两项检查都无法证明只读、生命周期或同步承诺。参见[工具选项与依赖要求](../tooling.zh-CN.md#go-package-integration)。

<a id="c-compatible-strings"></a>

### C 兼容字符串

`std::c` 通过普通 GoML 类型和调用提供 `CString`、带检查的 C 字符串字面量及边界错误。API 和编译期验证见 [C 兼容字符串](../stdlib.zh-CN.md#c-compatible-strings)。这些 API 不添加指针算术、原生布局或 `extern "C"` 语法。

<a id="exporting-a-go-library"></a>

### 导出 Go 库

前端识别 `#[go_export("Add")] pub fn add(x: i64, y: i64) -> i64 { x + y }`。检查声明必须为普通顶层公开函数，不带泛型、comptime/derive 能力或测试属性。Go 名以 ASCII 大写字母开头，仅含 ASCII 字母、数字或下划线；所选 GoML 包内名称必须唯一。重复属性及方法、extern、类型、字段和其他非函数项上的属性会被拒绝。

公开的 `go_export` 签名接受布尔值、数值基本类型、`ffi::String`、`ffi::Error`、已导出的 Go 命名类型及其具体实例、数组、`Slice`、`MutSlice`、通道、`ffi::Ptr`、`ffi::RawMap` 和 `ffi::Func`。元素、键、值和原始回调类型也必须遵守相同规则。检查前会展开 `ffi::RawSlice` 等透明别名。返回值还允许单元类型 `()`，或由允许的非 `()` 值组成的扁平元组。[整数枚举](#integer-enums)也可以直接用作参数和返回值。GoML `string`、`char`、普通闭包、GoML 结构体、其他枚举、元组参数及嵌套元组返回仍在此边界之外。

文本边界策略在 GoML 类型和适配器体中显式体现：

| 导出的 GoML 类型 | Go 签名 | 边界策略 |
| --- | --- | --- |
| `ffi::String` | `string` | 保留任意字节，包括无效 UTF-8 和 NUL；无隐式 Unicode 转换 |
| `ffi::Rune`（`i32` 的别名） | `int32` / `rune` | 保留原始整数；无隐式标量验证 |
| 普通 `string` / `char` | 拒绝 | 选择原始类型并编写显式带检查适配器 |

在导出函数内用 `ffi::string_text` 或 `ffi::rune_char` 验证值后再视为 Unicode。失败须通过适配器支持的返回签名或有意选择的边界失败策略表达。以下适配器对无效 UTF-8 返回原字节和 `false`，否则返回已验证文本和 `true`，从不静默替换为替换字符：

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

返回 `ffi::String` 的原始回显可不经解码保留字节。rune 适配器同样可返回 `(ffi::Rune, bool)`。定长数组和扁平元组返回保留这些元素策略。`Result` 本身不是 Go 导出 ABI 类型；选择并记录失败形态由适配器作者负责。

接口和 Core 产物保留所选的 Go 导出名、稳定的包和函数身份、解析后的签名以及相对源码来源。导出名和签名参与接口语义哈希；源码位置不参与。

内部库流水线的工作方式如下：

- 在死代码消除和单态化之前，链接器只把所选包声明的导出作为函数根。可达的私有辅助函数和跨包辅助函数会被保留，不需要 `main`。
- Go 库后端为这些签名生成可调用的包装器。空元组映射为没有 Go 结果，扁平元组映射为多个 Go 结果。
- 库包装器使用包级的 `OnceCell` 初始化，并保留 panic。
- 生成的内部包声明都是私有的 Go 标识符。只有显式选定的导出名才成为公开 API；仅有 `pub` 并不会请求 Go 导出。

使用 `goml export-go` 从当前 GoML 模块中的一个包生成库：

```text
goml export-go [PACKAGE_DIR] --import-path example.com/host/gen/calclib --out ./gen/calclib
```

默认源为 GoML 模块根。显式源路径和输出路径相对于当前工作目录。源必须是当前模块中的包，且不能声明 `package main`。仅其 `go_export` 声明成为 Go API；依赖导出仅在可达时保留。输出目录基本名是 Go 包名，必须是非 main 的 ASCII Go 标识符。

GoML 模块根必须已有 `go.mod`。输出必须位于该 Go 模块内、嵌套 Go 模块外，提供的导入路径必须等于 Go 模块路径加规范相对输出路径。拒绝父目录穿越，检查边界前解析符号链接。命令从不创建或修复 `go.mod` / `go.sum`，也不下载缺失依赖。

输出包含 `goml_generated.go` 和 `goml_exports.json`。清单记录公开签名、生成版本、Go 构建先决条件和所有权摘要。先决条件包括 Go 工具链、目标、cgo 设置、标志和构建标签。保留手写 Go 文件，并与候选生成源码一起检查。发布前通过 Go overlay 检查新输出；无效 Go、重复符号和导入循环会失败，不发布候选。已修改或不归生成器所有的文件不会被覆盖。同一输出的并发生成会被拒绝。发布会回滚已报告的文件替换错误；断电或强制终止进程时，两文件发布不具有崩溃原子性。

发布前，Go 编译检查候选生成包和每个已生成外部调用。GoML 分析仍信任外部声明；未使用声明不必出现在候选中。支持 `--compiler`、`--target-dir`、`--jobs` 和 `--dry-run`。生成的纯 Go 库仅需 Go 工具链即可构建。完整双向示例（含 Go 可执行程序和 Go 测试）见[互操作夹具](../../tools/release/testdata/go-export)。

<a id="in-package-go"></a>
<a id="generating-code-in-an-existing-go-package"></a>

### 在现有 Go 包中生成代码

假设模块 `example.com/graph` 的根包定义了以下 Go 类型。

```go
package graph

type node struct {
    weight int64
}

func (n *node) scaled(factor int64) int64 {
    return n.weight * factor
}
```

将 [GoML 清单](../tooling.zh-CN.md#go-package-integration)放在 `_goml/goml.toml`。在 `_goml/score.goml` 中声明局部视图、方法和两个入口。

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

在 `_goml` 中执行 `goml export-go --in-package`。宿主包可调用 `score(n)`，同包测试还可调用 `readWeight(n)`。仅测试专用声明进入测试文件。生产和测试调用方共用同一份生成类型和辅助函数，无需占位 `main`。

用 `go_local_type`、`go_local_ffi`、`go_local_method` 和 `go_local_const` 绑定目标 Go 包的私有声明。跨包访问仍遵守 Go 的可见性规则。后端只对配置的导入路径省略包限定名。

`go_local` 和 `go_local_test` 选择普通、单态的顶层函数。两者都允许私有 GoML 函数，并要求使用互不重复且不是 `_` 或 `init` 的 Go 标识符。Go 名称首字母大小写决定对其他 Go 包的可见性。同包入口可在同一生成包的函数间传递受信的 GoML `string` 和具体 GoML 类型的句柄。任意字节使用 `ffi::String`。生成的句柄属于内部实现细节，应避免依赖其生成名称或布局。编译器将同包入口元数据保留在 Core 产物中，不纳入 GoML 公开 API。

[同包示例](../../goml/testdata/ffi/in-package/README.zh-CN.md)展示私有路由类型、代价相同时的处理规则和测试专用的 Go 辅助函数。
