<a id="modules-packages-and-visibility"></a>

# 模块、包与可见性

[English](packages.md) | [简体中文](packages.zh-CN.md)

[GoML 语言指南](../goml.zh-CN.md)

本页介绍源码如何命名包、导入包以及控制可见性。模块清单、工作区、依赖解析和构建布局见[项目工具](../tooling.zh-CN.md)。

GoML 代码分三个层次组织：

- **模块**是由 `goml.toml` 清单声明的单元。其 `[module].path`（例如 `alice::myapp`）是它的规范身份。
- **包**是模块中的一个 `.goml` 文件目录。
- **文件**拥有自己的导入。不同文件之间从不共享导入。

本页内容：[模块、包和导入](#modules-packages-and-imports)。

<a id="modules-packages-and-imports"></a>

## 模块、包和导入

这些规则适用于所有 GoML 代码，包括通过[同包生成](../ffi/bind-go.zh-CN.md#in-package-go)放入已有 Go 包的代码。此时，Go 导入路径决定可以使用哪些 Go 私有成员，但 GoML 可见性仍遵循规范的 GoML 包边界和模块边界。

<a id="directory-packages"></a>

### 目录包

每个包含 `.goml` 文件的目录都是一个包。同一目录的所有源文件必须声明相同包名：

```goml
package utils;
```

包的规范身份由模块路径和相对目录路径组成。包声明名称决定无别名导入时的本地名称，而不决定包的全局身份。根包的规范身份就是模块路径。

典型的项目结构如下：

```text
goml.toml
main.goml
utils/utils.goml
```

`utils/utils.goml`：

```goml
package utils;

pub fn message() -> string {
    "hello"
}
```

`main.goml`：

```goml
package main;

use alice::myapp::utils;

fn main() -> () {
    println(utils::message())
}
```

可执行程序的入口必须通过可用的实现满足自身声明的 `where` 约束。编译器不会仅因约束出现在 `main` 上就假定其成立；普通函数仍由调用方证明其约束。

<a id="use"></a>

### `use`

`use` 是文件级声明，必须放在 `package` 之后、任何顶层项之前。不同文件不共享导入。

导入不传递：包 A 导入包 B，并不会让使用 A 的文件自动看到 B。每个文件必须直接导入它引用的每个包。

使用 `use alice::http::client;` 可以按声明名称导入包。要在本文件中使用其他名称，请在导入时指定别名：

```goml
use alice::http::client as http_client;
```

上下文路径首段 `module` 表示当前项目 `[module].path` 声明的规范路径。模块中的任何包都可以使用，包括规范路径包含多段的模块：

```goml
use module::http::client;
use module::rendering::api::{Canvas, Render};
pub use module::model::{Request};
```

对于声明为 `alice::myapp` 的模块，这些路径解析为 `alice::myapp::http::client`、`alice::myapp::rendering::api` 和 `alice::myapp::model::Request`。此标记仅在 `use` 路径开头且后跟 `::` 时生效；其他位置名为 `module` 的依赖路径和别名保留普通含义。外部依赖继续使用 `alice::http::client` 这样的规范路径。

导入包后，通过本地别名访问其公开项：

```goml
let request = http_client::new_request();
```

花括号导入将选定的公开顶层项直接引入当前文件。可以导入函数、常量、结构体、枚举、类型别名和 trait，并可分别重命名：

```goml
use alice::rendering::api::{Canvas, Color as Paint, Render, render_to_string};

fn describe(canvas: Canvas) -> string {
    render_to_string(canvas)
}
```

花括号前的包路径可以使用已导入包的本地名称。例如，若目录 `storage` 声明 `package api;`，含有 `use module::storage;` 的文件可以用 `use api::{answer};` 导入函数。若 `api` 同时也指代模块根，可用 `use module::storage as backend;` 和 `use backend::{answer};` 明确选择子包。导入的名称只在当前文件内有效，并遵循普通的顶层可见性规则。以下导入形式不受支持：

- 嵌套花括号导入
- `self`
- 使用 `*` 的通配导入
- 枚举变体导入
- 子包聚合

以下特殊形式还可以将已加载包中的 trait 加入方法调用作用域：

```goml
use alice::rendering::api;
use api::Render;
```

在花括号列表中导入 `Render` 也会将其加入方法作用域。两种形式都允许在当前文件中使用 `T: Render`、`Render::render(value)` 和 `value.render()`。即使未将 trait 加入方法作用域，仍可写限定调用 `api::Render::render(value)`。

`pub use` 从当前包重新导出具名包或公开项，且不改变其身份：

```goml
pub use alice::http::client;
pub use client::{Client, Request, Response};
pub use client::Request as HttpRequest;
```

下游代码可以使用 `facade::HttpRequest`、直接导入它，或将重新导出的 trait 引入方法作用域。编译器将这些路径都解析回原始声明，因此构造器、trait 实现、方法、常量和函数的行为与原始路径完全一致。重新导出的包命名空间也仍可使用，例如 `facade::client::Request`。同包中的重新导出名必须唯一。仍不支持通配重新导出。

不支持以下路径模型：

```text
mod child;
crate::x
self::x
super::x
::rooted::x
```

<a id="visibility"></a>

### 可见性

GoML 有三种可见性级别：

| 修饰符 | 可见范围 |
| --- | --- |
| 无 | 仅限同一包（默认） |
| `pub(module)` | 同一模块中的所有包 |
| `pub` | 所有包，包括其他模块 |

结构体字段和固有 impl 方法默认也是私有的，要在其他包中使用，须单独标注修饰符：

```goml
pub struct Point {
    pub x: i32,
    pub y: i32,
}

pub fn origin() -> Point {
    Point { x: 0, y: 0 }
}

impl Point {
    pub fn sum(self) -> i32 {
        self.x + self.y
    }
}
```

同包中的所有文件都可以使用私有顶层项。trait impl 方法遵循 trait 契约，不能声明 `pub` 或 `pub(module)`。

公开 API 可以要求私有 trait 约束。依赖会保留验证这些要求和特化公开 API 所需的 trait 及实现信息，但消费者仍不能访问该私有 trait 及其方法。

```goml
pub(module) struct DeviceState {
    pub(module) cycles: u64,
}

pub(module) fn restore_clock(state: DeviceState) -> u64 {
    state.cycles
}
```

编译器为 `restore_clock` [推导出空效应集](effects.zh-CN.md#syntax-and-defaults)。同一模块中的其他包可以在声明为 `-> {} u64` 的函数中调用它。

模块归属取决于 `goml.toml` 中的规范模块身份，而不是共享工作区或相同的路径前缀。工作区成员、路径依赖、替换依赖和注册表依赖都不会获得访问其他模块内部项的权限。字段、新类型字段、固有方法和顶层声明使用相同的三层可见性。

`pub(module) use` 可以将导入项暴露给兄弟包，但不向外部公开。`pub use` 不能把模块内部声明提升为公开声明。公开签名不得暴露模块内部类型；应使用公开类型，或降低签名的可见性。公共文档隐藏模块内部声明；请求包含私有项的文档时会显示它们。

模块内部可见性也适用于生产代码，并非测试专属权限。验证外部公共 API 时，应将消费方测试放在独立模块中。

<a id="variant-visibility"></a>

### 变体可见性

变体继承所属枚举的可见性，也可以进一步限制访问。载荷字段与变体的可见性相同，不能单独添加可见性修饰符。同一变体上 `pub(module)` 与 `#[construct(module)]` 只能选择其一。

```goml
#[non_exhaustive]
pub enum Connection {
    Closed,
    pub(module) Connecting,
    #[construct(module)]
    Ready(u64),
}
```

定义模块内能访问 `Connection` 的每个包都可以构造和匹配这三个变体。模块外仍可使用 `Closed`，但看不到 `Connecting`。外部调用方可以匹配 `Ready(id)`，却不能直接构造它或将其构造器作为函数值使用。模块可以公开一个函数，在检查标识符后返回 `Ready(id)`。

```goml
fn handle(connection: Connection) -> Option[u64] {
    match connection {
        Ready(id) => Some(id),
        _ => None,
    }
}
```

`#[non_exhaustive]` 为未来新增的变体预留空间。即使列出了当前声明的所有变体，模块外的匹配仍须覆盖未知情况。隐藏的 `pub(module)` 变体也要求外部调用方处理其他情况。`handle` 中的通配符覆盖已关闭、内部和未来的状态。定义模块内部仍执行常规穷尽性检查。
