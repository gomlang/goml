<a id="effect-types-for-goml"></a>

# GoML 效应类型系统

[English](effects.md) | [简体中文](effects.zh-CN.md)

[GoML 语言指南](../goml.zh-CN.md)

<a id="what-a-caller-can-rely-on"></a>

## 调用方能获得哪些保证

*效应行*（effect row）限定调用函数可能引发的操作，写在函数箭头之后。检查器要求函数体的效应不超出这个上界。调用方按声明或推导出的上界检查，跨包导入的函数也遵循这一规则。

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

`quiet()` 返回 `12`。将 `inc` 换成 `trace` 后，调用需要 `{io}`，超出 `quiet` 声明的空效应集。调用回调两次，它的效应也只计一次。效应行描述哪些操作可能发生。执行顺序和次数由常规求值规则决定。

<a id="syntax-and-defaults"></a>

## 语法与默认值

| 写法 | 调用时的含义 |
| --- | --- |
| `() -> {} T` | 不发生受跟踪的操作 |
| `() -> {read, alloc} T` | 至多读取共享状态和分配存储 |
| `() -> {io, E} T` | I/O 与传入的 `E` 的并集 |
| `() -> {*} T` 或 `() -> T` | 不限制效应，允许未知操作 |
| `fn f() -> T { ... }` | 从函数体推导效应 |
| `pub(module) fn f() -> T { ... }` | 推导效应，供同一模块的其他包使用 |
| `pub fn f() -> T { ... }` | 不限制效应，同包调用也一样 |

[函数类型](types.zh-CN.md#function-effects)按右结合解析，每个箭头都有独立的效应行。标签无需导入，顺序不影响含义。未知标签、重复项、未绑定的效应参数以及将 `*` 与其他项混用都会报错。详见[文法](grammar.zh-CN.md#informal-grammar-quick-facts)。

函数和固有方法遵循相同的默认规则，省略返回类型 `()` 时也一样。编译器在包内跨文件沿调用关系传播效应，直到递归函数组的效应稳定。显式写出 `{*}` 可以关闭推导。[trait 方法的实现](#traits-and-hidden-calls)可以继承声明的上界。

例如，`scores/first.goml` 中的辅助函数会读取向量，输入为空时可能引发 panic。

```goml
package scores;

pub(module) fn first(values: Vec[i32]) -> i32 {
    values[0]
}
```

包接口保留推导出的效应行 `{read, panic}`。[同一模块](packages.zh-CN.md#visibility)中的其他包可以依赖这个上界。

```goml
package report;

use module::scores;

pub fn leader(values: Vec[i32]) -> {read, panic} i32 {
    scores::first(values)
}
```

如果在 `first` 中调用 `string_println`，推导出的效应行就会增加 `io`。这时，`leader` 中的调用会超出声明的上界。若希望直接在 `first` 中发现这个问题，可以为它显式标注 `{read, panic}`。

运行 [`goml check --warn-missing-effects`](../tooling.zh-CN.md#check-and-run-tests) 可以找出未标注效应上界的 `pub` 函数和固有方法。这项可选的 `missing_effects` 检查接受任何显式上界，包括 `{*}`。

<a id="aliases-and-lexical-handlers"></a>

## 别名与词法处理器

`effect State = {read, write};` 为效应集声明别名。`effect Log;` 引入一个独立的标签。两者都可以用 `pub` 导出。编译器在别名的声明作用域中展开别名，并检查导入项的可见性。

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

处理器表达式只求值一次。在块内，`perform Log("begin")` 调用绑定的函数，`perform Log` 把它作为值传递。普通调用的参数、返回值和效应检查仍然适用。示例中的处理器会打印，因此 `announce` 需要 `io`。嵌套处理器会遮蔽外层绑定。在处理器外，唯一一个显式携带 `Log` 的回调形参也可以提供该操作。如果找不到对应的操作，或存在歧义，编译器会报错。处理器遵循词法作用域，执行普通函数调用。它无法拦截动态调用栈中任意位置的效应，也无法去掉原语效应。

<a id="which-operations-count"></a>

## 哪些操作产生效应

多种效应取并集。下列示例假设操作数已求值。

| 标签 | 示例 |
| --- | --- |
| `read` | `Ref.get()`、`Vec.len()`、通过 `Slice` 读取数据、读取被捕获的可变绑定 |
| `write` | `Ref.set()`、修改共享存储、写入被捕获的可变绑定 |
| `alloc` | 用 `+` 拼接字符串、创建带捕获的闭包、把值装箱为 `dyn Trait`、构造[标有 `#[boxed]` 的变体](types.zh-CN.md#payload-storage)、创建向量或为其扩容 |
| `io` | 与宿主交互的 I/O 操作，如 `string_println` |
| `sync` | 创建、发送、接收和关闭通道，以及 `select` |
| `spawn` | 用 `go` 启动 goroutine |
| `panic` | 索引、整数除法和取余、移位量为有符号类型的移位、向通道发送数据、关闭通道、显式触发 panic |

**共享存储。** 对未捕获的局部变量重新赋值不增加共享访问效应。对于局部的 `Ref` 和 `Vec`，如果别名可追踪且存储没有逃逸，检查器也可以去掉 `read` 和 `write`。返回存储、捕获存储或将其传给未知操作都会阻止这一证明。分配效应仍然保留。读取外部向量的 `v[i]` 需要 `{read, panic}`，替换该元素需要 `{write, panic}`，对整数元素执行 `v[i] += 1` 需要 `{read, write, panic}`。只读切片可能与可写视图指向同一存储。它的 `get_checked` 需要 `{read}`。`FrozenVec` 的外层存储不可变，因此它的 `get` 只需要 `{panic}`。

**内存分配。** `alloc` 跟踪 GoML 操作可能发起的动态存储请求。例如，即使向量仍有剩余容量，`Vec.push` 也需要 `{write, alloc}`。构造普通标量、元组和定长数组本身不增加分配效应。Go 的逃逸分析、运行时内部操作和优化都可能影响实际堆使用量。闭合效应集中不含 `alloc` 也不能保证零堆分配。

**错误处理。** `Result` 和 `Option` 携带普通值。[用 `?` 传播](basics.zh-CN.md#try-operator)时只计入操作数的效应。即使效应集为空，函数也能返回 `Err`。

```goml
fn increment(input: Result[i32, string]) -> {} Result[i32, string] {
    Ok(input? + 1)
}
```

如果携带的值是回调，回调保留自己的效应上界。例如，`Ok(|| string_println("done"))` 的类型可以是 `Result[() -> {io} (), string]`。用 `?` 取出这个回调不会执行 I/O，调用它时才需要 `io`。

检查器可以证明部分操作安全，包括定长数组中范围内的常量索引，以及在 `if d != 0` 保护下以不可变的 `d` 为除数的整数除法。无法证明时，操作仍保留 `panic`。`std::panic::raise` 和 `std::panic::resume` 都需要 `{panic}`。[捕获 panic](../stdlib.zh-CN.md#panic-boundaries)不会回滚写入。`std::panic::catch` 的效应为 `{read, write, alloc, panic}` 和回调效应的并集。

`never` 表示无法正常返回。无限循环的效应集可以为空。

<a id="evaluation-and-delayed-work"></a>

## 求值与延迟执行

调用的效应包括求值被调表达式、接收者和实参的效应，以及所调用箭头上的效应。创建无捕获的闭包时，即时效应集为空。捕获局部变量会在创建闭包时引入 `alloc`。捕获可变绑定还需要 `write` 来初始化共享存储。内外作用域中对该绑定的访问都遵循共享读写规则。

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

在语言层面，`later("hello")` 为捕获环境分配存储，`later("hello")()` 还会打印。[`go f`](basics.zh-CN.md#go) 计入求值 `f` 的效应、`spawn` 和调用 `f` 的全部效应。现有的 `unstructured_go` lint 仍然适用。

所有受检查的分支和守卫的效应取并集，包括按条件执行的工作。即使提前返回，[`defer`](basics.zh-CN.md#block-values-and-semicolons) 也会将完整延迟表达式的效应计入所在块。实际求值仍在离开块时进行。

<a id="higher-order-functions-and-inference"></a>

## 高阶函数与推导

在函数或方法的普通类型参数和 const 参数之后声明 `effect E`。每个效应参数都必须出现在输入类型中。允许使用 `() -> {} () -> {E} ()` 这样的嵌套箭头和 `{read, E, F}` 这样的并集。调用时，回调的实际效应必须包含在标注的效应行内。存储值内部的嵌套函数类型仍然保持不变性。

```goml
fn logged[effect E](f: () -> {E} i32) -> {io, E} i32 {
    defer string_println("done");
    f()
}
```

函数体必须对 `E` 的所有取值成立。如果只声明 `{E}`，代入 `E = {}` 就会失败。调用时从回调推导效应实参。`invoke::[i32]` 这样的显式实参语法只传入类型和 const 实参。

<a id="value-compatibility"></a>

### 值的兼容性

形参和返回类型相等时，函数值的最外层效应上界可以放宽。例如，`let f = inc;` 保留 `{}`，而 `let f: (i32) -> i32 = inc;` 把上界放宽到 `{*}`。在 `inc` 和 `trace` 之间选择，需要两者的并集 `{io}`。嵌套箭头的效应必须相同。假如能把 `Ref[() -> {} ()]` 放宽成 `Ref[() -> {io} ()]`，就能通过一个别名存入打印函数，再通过另一个别名在空效应约束下调用它。

<a id="constraint-solving"></a>

### 约束求解

每次引用泛型函数时都会实例化它的效应参数。局部绑定 `let run = twice;` 的所有用法共享一次实例化，遵循[局部单态规则](basics.zh-CN.md#no-let-polymorphism)。[检查器](../../gomlc/checker/effect_constraints.goml)将所需效应传播到待推导的效应行中，直到集合不再增长，再检查上界。`effect_mismatch` 诊断报告违反上界的操作或存在歧义的效应实参。遇到歧义时，可为回调显式标注函数类型。将 `quiet` 改为使用 `trace` 会产生以下诊断。

```text
error[typer/effect_mismatch]: effect mismatch: call to twice requires {io}, allowed {}
```

<a id="traits-and-hidden-calls"></a>

## trait 与隐式调用

默认方法体和具体实现必须满足 trait 方法声明的上界。实现可以省略效应行以继承上界，也可以声明更小的上界。通过 trait 调用时使用声明的上界，即使接收者的具体类型已知也一样。固有方法使用自己的签名。带有效应参数的方法不符合 [dyn 安全条件](types.zh-CN.md#dyn-trait)。

关联效应允许 trait 的不同实现指定不同的上界。下例中 `read(true)` 的效应集为空，另一个实现可以把 `Access` 绑定到 `{io}`。带有关联效应的 trait 不能用作 `dyn Trait`。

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

`for` 循环会检查选中的迭代器操作。遍历定长数组本身不增加效应。重载比较采用解析得到的 trait 方法。`Result.map` 和 `Option.and_then` 通过[内置库方法签名](../../lib/builtin/impls.goml)传递回调效应。检查器单独追踪[惰性迭代器适配器](../../gomlc/checker/effect_iterators.goml)。创建迭代器和推进迭代器可以产生不同效应。即使允许全部七种内置标签，未知调用仍需要 `{*}`。例如，泛型 `println` 可以调用任意 `ToString` 实现。若需要明确的 `{io}` 上界，可用 `string_println`。

<a id="allocation-and-resource-checks"></a>

## 分配与资源检查

- `#[noalloc]` 拒绝可能请求存储的操作，包括效应不受限的调用。即使公开签名省略效应行，检查器也会检查函数体。
- `#[noheap]` 进一步要求函数体只包含可验证的标量操作，且效应集为空。支持算术、局部变量、分支、循环以及对标量值的模式匹配，拒绝调用、捕获和聚合值。这是源码级限制，无法测量或保证 Go 运行时的堆行为。
- `#[check_resources]` 为具有无参数固有方法 `.close()` 的局部句柄开启 `unclosed_resource` 警告。检查器能识别直接别名、延迟清理和通过返回值转移资源。这项检查局限在函数内部，对所有权转移和 panic 路径的分析有限。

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

<a id="runtime-and-package-boundaries"></a>

## 运行时与包边界

- [Go FFI](../ffi/bind-go.zh-CN.md) 调用和原始 Go 函数签名要求不限制效应。Go ABI 不携带效应信息。
- [编译期求值](metaprogramming.zh-CN.md#compile-time-evaluation)保留自己的能力检查和逃逸检查。成功物化为值的 `comptime` 表达式不增加运行时效应。空效应集本身不授予编译期求值能力。
- 包接口保留声明的上界和为 `pub(module)` 推导出的上界。[公开 API 快照](../documentation.zh-CN.md)不包含模块内部声明。扩大函数效应或收紧回调可接受的效应可能破坏调用方。收紧 trait 上界可能破坏实现方。

<a id="compiler-integration-and-rollout"></a>
<a id="current-limits"></a>

## 当前限制

编译器静态检查效应，并在 Go 代码执行前将其擦除。效应无法保证程序终止或没有数据竞争。库效应签名覆盖部分操作，其余操作可能需要 `{*}`。运行 `stage2/bin/gomlc run-single --dump-effects file.goml` 可查看推导的效应行及各项来源。诊断可以显示导致效应超出上界的调用链。语言服务器提供悬停信息、内嵌提示、标签补全，以及可供审阅的修复建议，帮助补齐显式上界中缺失的标签。

<a id="acceptance-tests"></a>

更多示例见[回调与捕获测试](../../gomlc/checker/effects_test.goml)、[原语检查](../../gomlc/checker/effect_primitives_test.goml)、[签名检查](../../gomlc/checker/effect_signature_test.goml)和[跨包测试](../../gomlc/compiler/effect_interface_test.goml)。
