<a id="project-tools-and-workflows"></a>

# 项目工具与工作流

[English](tooling.md) | [简体中文](tooling.zh-CN.md)

[GoML 语言指南](goml.zh-CN.md)

模块配置、依赖、示例、构建输出、测试、编辑器支持和生成代码检查。源码级导入和可见性见[模块与包](language/packages.zh-CN.md)。

本页内容：[`goml.toml`](#gomltoml)、[包注册表](#package-registry)、[示例](#examples)、[原生依赖](#native-dependencies)、[可编程构建](#programmable-builds)、[构建输出布局](#build-output-layout)、[测试](#tests)、[源码统计](#source-statistics)、[LSP 与编辑器](#lsp-and-editor)、[验证生成代码](#verify-generated-code)。

<a id="gomltoml"></a>

## `goml.toml`

项目模块在根目录中声明规范路径：

```toml
[module]
path = "alice::myapp"

[build]
target-dir = "_artifact"

[dependencies]
"alice::http" = true
```

注册表依赖使用 `true` 声明存在（也接受空内联表）。未锁定的包使用缓存仓库的默认分支。`goml.lock` 可以锁定精确的 Git 来源；尚未实现包版本、版本约束和最低版本选择。迁移期间仍可读取严格的 `X.Y.Z` 字符串和内联 `version` 字段，但它们不选择或约束来源。新声明应使用 `true` 或本地 `path`。

`[dev-dependencies]` 使用相同的无版本和路径形式。这些依赖可用于调用模块的 `*_test.goml` 文件、`tests/` 包和根目录 `examples/` 树。生产源码即使在测试构建期间也不能导入它们。其他模块的依赖不会继承其开发依赖。测试和示例命令解析普通依赖与开发依赖的并集；普通 check/build/run 命令只解析普通依赖。开发辅助模块可以反向依赖当前库：该依赖边使用当前源码，不引入第二份副本。生产依赖循环仍是错误。导入被测包的辅助模块必须用于黑盒测试或示例；从同包白盒测试导入它仍会形成不受支持的包循环。

```toml
[dev-dependencies]
"alice::proptest" = true
"alice::test_support" = { path = "../test_support" }
```

使用 `goml add alice::proptest --dev`、`goml add alice::test_support --dev --path ../test_support` 和 `goml remove alice::proptest --dev` 编辑此节。生产依赖仍放在 `[dependencies]`。

本地开发依赖可使用内联表。路径相对于声明模块，依赖名必须匹配目标的规范 `[module].path`：

```toml
[dependencies]
"alice::http" = { path = "../http" }
"alice::model" = { path = "../model" }

[replace]
"alice::codec" = { path = "../codec" }
```

`goml add alice::http --path ../http` 验证目标并写入相对于模块的路径。本地模块使用工作源码，包括传递性的本地依赖，无需注册表缓存。注册表模块不能声明本地路径依赖。只有调用模块的 `[replace]` 表作用于整个依赖图；依赖模块自己的替换会被忽略。本地来源冲突、身份不匹配和依赖循环均为错误。产物保存在消费项目的目标目录中，本地源码修改会使缓存输出失效。

`goml.work` 文件将独立模块组织到一起：

```toml
[workspace]
members = ["app", "http", "model"]

[replace]
"alice::codec" = "../codec"
```

成员保留自己的清单和文件作用域导入。成员资格为已声明依赖提供本地来源，不会让未声明依赖变得可见。选择顺序为工作区替换、调用模块替换、工作区成员、显式路径依赖，最后是注册表来源。成员路径和替换路径相对于 `goml.work`；重复的成员规范路径或模块身份会被拒绝。祖先目录中的工作区仅作用于列出的成员。`GOML_WORKSPACE` 显式选择工作区目录，`GOML_WORKSPACE=off` 禁用发现。

`goml check --workspace`、`build --workspace`、`test --workspace`、`fmt --workspace`、`doc --workspace` 和 `clean --workspace` 按声明顺序对每个成员执行，失败即停止。从不属于任何模块的工作区目录执行时，这些命令自动选择所有成员。`-p alice::app` 或 `--package alice::app` 选择一个模块；有多个成员时，`goml run` 要求此选择。在成员内部执行的命令只操作该成员，除非提供 `--workspace`。编译器查询和 LSP 依赖导航解析相同的本地来源与替换。

可以省略 `[build]`；`build.target-dir` 默认为模块根目录下的 `_artifact`。清单值必须是非空相对路径，且不能包含 `..` 段。`goml check`、`goml build`、`goml run` 和 `goml test` 可以用 `--target-dir <path>` 临时覆盖；命令行覆盖可为相对或绝对路径。`goml clean` 删除配置的目标目录，其可选的 `--target-dir <path>` 覆盖必须仍位于模块内部。

`goml build` 和 `goml run` 接受 `--pgo off|auto|<path>` 和 `--build-record`。显式 PGO 选项会写入带版本的 `<executable>.build.json` 记录，其中包含工具链、目标、构建参数、生成源码/性能剖析文件/产物的指纹及构建结果。路径相对于模块根目录解析；`auto` 选择该目录的 `default.pgo`，不存在时则禁用 PGO。未指定此选项时保留现有 Go 环境行为。原生和 WASM 记录均使用构建时证据，无需检查可执行文件元数据。`goml build --explain-performance --format text|json` 报告生成代码大小、特化数量、部分静态成本以及 GoML 内联决策，并标明所属源码声明。默认构建既不收集解释报告，也不收集构建记录。确切语义、机器可读格式、示例和局限见[性能解释与 PGO](performance.zh-CN.md)。

`gomlc version --format json` 报告编译器版本。可通过 `GOML_GIT_HASH` 和 `GOML_GIT_DATE` 提供编译器的提交哈希和日期。未提供的字段为 `null`。

模块路径每段必须非空，可包含 ASCII 字母、数字、`_` 和 `-`。以 `builtin` 或 `prelude` 为根的路径保留给工具链，不能用作模块路径或依赖。`[module]` 节目前没有 `name`、`kind`、`root` 或类似字段。

<a id="package-registry"></a>

## 包注册表

默认中央索引为 [github.com/gomlang/registry](https://github.com/gomlang/registry)。其 `index.toml` 将规范模块名映射到 `gomlang` 组织下的 Git 仓库。模块的规范名来自根清单，因此 `ecosystem::ansi` 解析为 `github.com/gomlang/ansi`，而导入路径不变。

```sh
goml add ecosystem::ansi
goml add ecosystem::proptest --dev
goml update
goml remove ecosystem::ansi
```

`goml add` 写入无版本依赖并获取所需源码。`goml update` 刷新索引以及当前模块的普通和开发依赖闭包，遵循本地路径和工作区替换，然后写入 `goml.lock`。在模块外执行时仅更新索引。不获取依赖模块自身的开发依赖。没有锁文件时，构建使用缓存源码；缺失缓存是可恢复错误，会提示用户运行 `goml update`。有锁文件时，普通构建可以获取尚未缓存的精确提交。编译器/LSP 元数据查询保持只读，报告缺失的锁定源码而不获取它。源码内容更新会使生成产物失效。

默认主目录为 `~/.goml`，可用 `GOML_HOME` 覆盖。索引检出位于 `<home>/cache/registry`；Git 包检出位于该目录下的 `sources/<owner>/<module>/`。每个检出跟随默认分支。更新使用快进拉取，不重置本地修改。更改缓存仓库的来源会产生诊断，要求用户先删除该缓存目录再更新。

`goml lock` 根据选定的普通依赖和根模块开发依赖闭包创建版本 1 的 JSON `goml.lock`。已有锁文件仍匹配时保留它；使用 `goml update` 推进 Git 提交。应将锁文件随项目提交。每个条目记录规范模块身份、来源类型、源 URL 或本地路径、精确 Git 提交、排序后的 Git 文件记录（路径、可执行模式及原始文件字节的 SHA-256）的 SHA-256，以及直接依赖。根指纹覆盖依赖声明和实际工作区/替换来源，不包含构建设置和注释。不继承依赖模块自身的开发依赖。

如果生产构建和测试构建为同一模块选中了不同来源，生成锁文件会失败。可在根模块或工作区的 `[replace]` 中指定统一来源。

```sh
goml lock
goml build --locked
goml test --locked --offline
goml lock --offline
```

`--locked` 要求存在匹配的锁文件，并且不更新它。`--offline` 禁止依赖网络访问；注册表 Git 依赖必须有锁文件和精确提交的缓存，不能接受其他可变检出。两者独立：`--locked` 可以下载缺失的锁定提交。`goml lock --offline` 可以根据已有缓存创建锁文件，但不能刷新索引。`goml update --offline` 会被拒绝。手动修改清单、工作区选择或本地依赖图后，需要显式运行 `goml lock` 或 `goml update`。`goml add` 和 `goml remove` 会刷新已有锁文件，同时保留既有 Git 提交。

锁定的 Git 检出在注册表缓存的 `revisions/<source-sha256>/<commit>/` 下共存。解析时会验证提交，比较工作文件的原始字节与已提交的 Git blob，并检查可执行模式和文件记录的 SHA-256 校验和，包括额外的文件。损坏的检出绝不会回退到可变检出。锁定来源不支持 Git 子模块、符号链接，以及会改变原始文件字节的检出过滤器。

锁中的来源并非都不可变：

- 工作区成员、替换和路径依赖保留现有的来源优先级，且仍然可变。锁会记录它们的来源选择和依赖边，但不声称其内容不可变。
- 本地注册表路径条目同样可变，并记录绝对路径。包含它们的锁需要相同的本地布局，不是可移植的源码归档。
- 相对于根模块的本地依赖和工作区布局可以一起搬移。

锁文件固定依赖源码，不固定编译器版本或二进制 ABI。工具链和目标证据属于构建记录；相同锁文件本身不保证跨工具链产生相同二进制。

Git 索引条目如下：

```toml
[modules."ecosystem::ansi"]
git = "https://github.com/gomlang/ansi.git"
```

本地注册表测试夹具可以改用相对于索引根目录的 `path = "owner/module"`。`git` 和 `path` 必须且只能指定一个。路径必须位于注册表树内。每个来源都必须包含根 `goml.toml`，且模块路径与条目匹配。不存在版本目录或合成快照版本。

在 `<home>/config.toml` 中设置 `[registry].default` 可覆盖索引 URL；缺失或为空时使用中央索引。`goml update --local-registry <path>` 和 `goml add ... --local-registry <path>` 使用本地 Git 索引。`goml remove` 只编辑清单，不联系索引。不支持以前的带版本索引格式；切换到此索引前请使用新缓存或删除旧注册表缓存。依赖声明和索引条目属于配置，不改变源语言语法。

<a id="examples"></a>

## 示例

具名示例共享模块根清单，可使用普通和开发依赖。将每个可执行示例放在 `examples/<name>/main.goml`，声明 `package main;` 和 `fn main() -> ()`。名称包含 ASCII 字母、数字、`_` 或 `-`。示例可包含辅助包、白盒测试和直接的 `tests/` 包。包含自己 `goml.toml` 的示例目录是独立模块，不是具名示例。

```text
library/
├── goml.toml
├── library.goml
├── tests/api_test.goml
└── examples/basic/
    ├── main.goml
    └── tests/example_test.goml
```

对于模块路径为 `alice::library` 的库，示例包为 `alice::library::examples::basic`。生产包和其他模块不能导入示例包。示例使用现有 GoML 源语法，不需要目标声明或额外清单。

```sh
goml run --example basic -- argument
goml build --example basic
goml check --examples
goml test --example basic
goml test
```

`check`、`build` 和 `test` 接受 `--example <name>` 或 `--examples`，分别仅选择具名示例或所有示例。`run` 接受一个 `--example`，且不能同时指定位置目标。普通 check/build 命令排除根 `examples/` 树。普通 `goml test` 运行模块测试、构建所有示例并运行其测试，但不执行示例的 `main` 函数。`goml fmt` 包含示例及其测试。`basic` 的二进制文件为 `<target-dir>/bin/examples/basic/basic`。测试进程均从模块根目录运行，包括示例测试。

模块只包含具名示例时，使用 `goml check --examples` 检查，使用 `goml build --examples` 构建。测试和格式化可直接运行 `goml test` 和 `goml fmt`。

<a id="native-dependencies"></a>

## 原生依赖

包含 Go 适配器的模块可以在同一清单中声明 Go 模块和系统先决条件：

```toml
[native]
go-module = "example.com/goml-ecosystem/llvm"
go-version = "v0.0.0"
cgo = "required"
llvm-major = "18"
```

所有值均为带引号字符串。`go-module` 必须匹配适配器模块根目录的 `go.mod`；`go-version` 默认为 `v0.0.0`，可指定适合带版本模块路径的 Go 模块版本。`cgo` 接受 `required` 或 `optional`（默认值）。`llvm-major` 要求正的十进制主版本号。未知或重复的 native 键均为错误。

消费项目提供最小的模块根 `go.mod`。对声明了原生适配器的模块，驱动器从选定的 GoML 注册表来源解析适配器，并在 `<target-dir>/native/<hash>/` 下生成 Go 依赖要求和本地替换。编译、测试和 Go 导出时，驱动器从进程环境或 Go 保存的配置中读取生效的 `GOFLAGS`，再追加指向生成模块文件的 `-modfile=...` 选项。此托管模块文件路径不会修改源 `go.mod` 和 `go.sum`。内容哈希包括适配器位置和模块元数据；试运行不会探测先决条件或创建这些文件。已有的 `GOFLAGS -modfile` 与托管依赖冲突，会产生诊断。

驱动器检查所需的 `CGO_ENABLED=1`，并依次通过 `LLVM_CONFIG`、`llvm-config-N`、`/usr/lib/llvm-N/bin/llvm-config`、`llvm-config` 检查请求的 LLVM 主版本。这些声明不会安装系统包或配置编译器/链接器搜索路径。需要时消费方仍须配置 `CGO_CFLAGS`、`CGO_LDFLAGS` 和共享库加载器。额外的 Go 依赖由消费方 Go 模块和用户的 Go 环境管理；依赖模块自己的替换不会提升到消费方。普通项目构建使用正常的 Go 依赖解析。Go 库导出和原生 SIMD 构建保留只读、离线的模块处理，要求事先准备依赖。注册表包必须包含适配器源码和 Go 模块文件。

<a id="go-package-integration"></a>

## Go 包集成

现有 Go 模块可将 GoML 源码放在嵌套目录中。例如，在 Go 模块 `example.com/graph` 根目录下创建 `_goml/goml.toml`，并添加 [Go 和 GoML 源码](ffi/bind-go.zh-CN.md#in-package-go)。

```toml
[module]
path = "optimizer"

[go]
mode = "in-package"
import-path = "example.com/graph"
package = "graph"
directory = ".."
output = "goml_generated.go"
test-output = "goml_generated_test.go"
```

从 Go 模块根目录执行以下命令。

```sh
cd _goml
goml check
goml export-go --in-package
cd ..
go test ./...
```

`goml export-go [PACKAGE_DIR] --in-package` 选择当前模块中的非 main GoML 包，并从 `[go]` 读取目标位置。不要同时指定 `--out` 或 `--import-path`。源包默认为模块根包。该表唯一支持且默认使用的模式是 `in-package`。目标 Go 包可以是 `main`，包名默认为导入路径的最后一段。省略 `import-path` 时，`package` 提供导入路径。

`directory` 默认为 `.`，相对于 GoML 模块。规范路径必须位于最近的上层 Go 模块内并与 `import-path` 匹配。`output` 默认为 `goml_generated.go`。使用 `go_local_test` 时需指定 `test-output`。两个文件名均可包含 ASCII 字母、数字、点、下划线和连字符，不能以点或下划线开头。生产文件以 `.go` 结尾且不能以 `_test.go` 结尾。测试文件以 `_test.go` 结尾。所有权清单 `goml_exports.json` 覆盖两份文件。遇到不归生成器所有或被修改的输出会报错。

发布前，驱动器运行 `gofmt`，确认 Go 在当前目标下选中了生成文件，构建宿主包，并用 `go test -c` 编译生成的测试。请另外运行 `go test` 执行测试。

可使用[绑定声明](ffi/bind-go.zh-CN.md#declaring-go-bindings)，也可在命令行选择 Go API 成员。

```text
goml bind-go [GO_PACKAGE] [--project DIR] [--in-package] [--types T,U] [--functions F,G] [--constants A,B] [--output bindings.goml] [--package-name PKG] [--check]
goml check --verify-go
```

清单表 `[bindings.alias]` 接受 `package` 及可选数组 `types`、`functions`、`constants`。命令行的 `--types` 选择包含可见的直接字段。若要缩小范围，请使用 `[bindings.alias.T]` 并指定 `fields`、`mutable`、`methods` 数组。`mutable` 也会选中其中列出的字段。用 `--in-package` 配合已配置的 Go 目标选择私有成员。生成包名默认取相邻 GoML 包名，找不到时使用 `main`。

使用 `methods = ["*"]` 可选择该类型及其指针的全部可访问 Go 方法。生成器按接收者类型将方法分组写入 `extern impl` 块。若方法名是 GoML 关键字，生成器会改用显式函数绑定。若遇到不支持的签名，请单独指定所需方法来排除它。

泛型函数需要指定具体实例，例如 `goml bind-go slices --functions 'Clone[[]int32]'`。选择泛型接收者的方法时，在 `instances` 中列出具体 Go 类型实参。每个字符串代表一个实例，同一实例的多个实参用逗号分隔。以下配置生成一个字段视图，并分别为 `Box[int32]` 和 `Box[int64]` 生成方法绑定。

```toml
[bindings.host.Box]
fields = ["Data"]
methods = ["Get", "Set"]
instances = ["int32", "int64"]
```

运行不带包参数的 `goml bind-go` 即可应用清单。在 Go 包目录中，使用 `goml bind-go --project _goml --in-package` 可读取 `_goml/goml.toml`。每个配置表可用 `output` 指定相对于模块目录的 `.goml` 文件，未指定时使用 `--output` 或默认的 `bindings.goml`。同一目录中的配置表共享类型声明和名称，即使它们对应不同的 Go 包。多个配置表也可以写入同一文件。用 `package-name` 指定目录对应的 GoML 包名。例如，以下配置会在 `buffers/` 中生成两个文件。

```toml
[bindings.buffers]
package = "bytes"
output = "buffers/types.goml"
package-name = "buffers"
slice = "Slice"

[bindings.buffers.Buffer]
name = "BufferData"
pointer-alias = "Buffer"
public = true

[bindings.buffers.Buffer.methods]
Len = ""
Bytes = ""
Write = "write_bytes"

[bindings.buffers.slices]
"Buffer.Bytes" = ["ffi::RawSlice"]

[bindings.operations]
package = "bytes"
output = "buffers/functions.goml"

[bindings.operations.functions]
NewBuffer = "from_bytes"

[bindings.operations.constants]
MinRead = "MinReadSize"
```

在这两个文件中，生成器将 `bytes.Buffer` 绑定为 `BufferData`，将 `*bytes.Buffer` 绑定为 `Buffer`。设置 `public = true` 可导出该类型及其指针别名。函数表和常量表将 Go 名称映射到 GoML 名称。如果方法的映射值为空字符串，生成器会在 `extern impl` 中保留其 Go 名称。指定 `write_bytes` 等名称时，生成器会生成独立的 `extern fn`，首个参数为接收者。

对于函数和方法，`slice` 决定直接使用切片的参数和返回值的默认表示，可以选择 `Slice`、`MutSlice` 或默认的 `ffi::RawSlice`。`slices` 的每个条目可以覆盖一个 Go 签名的默认表示。先按顺序列出切片参数，再按顺序列出切片返回值，跳过其他类型。只读视图也会将嵌套切片表示为 `Slice`。选择视图时请遵守 Go API 的修改权限和生命周期要求。

Go 字符串默认使用 `ffi::String`。仅当 Go API 保证 UTF-8 有效时，才在相应配置表中设置 `string = "string"`。

对于选中了直接字段的非泛型结构体，设置 `construct = true` 可生成 `#[go_construct]`。生成器会保留具名整数和非泛型具名切片、映射、字符串的底层表示。对于未选择字段的类型，设置 `opaque = true` 可仅暴露类型身份。

生成器先验证并格式化全部选定输出，再替换带有生成文件头的文件，拒绝覆盖手写文件。在 CI 中运行 `goml bind-go --check` 可报告缺失或过期的输出，检查过程中不会写入文件。更名或移除输出配置后，请手动删除旧文件。

生成绑定和显式原生验证使用 Go 1.26，并设置 `GOWORK=off`、`GOPROXY=off` 和 `-mod=readonly`。请先准备好依赖。这些检查只分析声明，跳过宿主函数体。请通过正常的 Go 构建和测试验证完整宿主。该检查流程暂不支持依赖 cgo 的宿主。普通 `goml check` 仍然仅依靠显式 GoML 声明即可工作。

<a id="programmable-builds"></a>

## 可编程构建

要给模块添加命名构建步骤，将 `[build].script` 设为模块根目录中的单个源文件名。省略此配置时仍使用清单的默认构建流程，`build.goml` 只是普通源文件。

```toml
[build]
script = "build.goml"
```

```goml
package main;

use std::build;

pub fn configure(b: build::Builder) -> () {
    let ci = b.step("ci", "Check and test the module");
    ci.depends_on(b.check());
    ci.depends_on(b.test());
    if b.bool_option("fmt", "Check formatting", false) {
        ci.depends_on(b.fmt_check())
    }
    b.default_step(ci)
}
```

```sh
goml build --dry-run
goml build --list
goml build --graph
goml build
goml build ci -Dfmt=true --jobs 4
```

驱动器在 `<target-dir>/build-script` 下创建独立的宿主模块，编译脚本及其启动入口。脚本可以使用标准库，从项目根目录运行。标准输出留给带版本的 JSON 构建图，配置诊断请写到标准错误。只运行可信项目的脚本，配置本身可以执行任意 I/O。

| 命令 | 行为 |
| --- | --- |
| `build --dry-run` | 显示脚本文件名和所选步骤，不编译、不执行脚本，也不写产物 |
| `build --help` | 若已有通过校验的构建图，从最近一次缓存读取选项说明 |
| `build --list`、`build --graph` | 运行配置，校验并缓存构建图，再输出任务名与选项或协议版本 1 的 JSON，不执行构建步骤 |
| `build [STEP]` | 运行配置，执行选定步骤及其传递依赖。省略名称时使用默认步骤 |

驱动器会拒绝依赖环、重名任务、冲突的文件输出和无效的产物引用。共享前置步骤只执行一次，失败后停止调度下游。彼此独立的命令可在 `--jobs` 指定的上限内并发运行。每个编译或内置模块步骤独占并发额度，以复用常规包调度器和产物缓存。

[商品目录示例](../goml/testdata/build/codegen/README.zh-CN.md)先运行宿主可执行文件，写入 `<target-dir>/gen/<step-id>/`。把产物传给 `add_source` 就会建立依赖。使用它的可执行目标在生成结束后发现包，因此生成文件可以引入新的导入，也可以组成完全由工具生成的包。注册范围仅限该可执行目标。独立的 `check`、`test` 和编辑器查询不会加载这些生成文件。

命令直接接收参数列表。用 `input` 或 `add_file_arg` 声明输入文件，`env_input` 声明环境变量，`output_file` 或 `add_output_file` 声明输出文件。命中缓存要求工具内容、参数、工作目录、宿主与目标设置、构建选项、声明的环境变量、文件和前置产物摘要一致，且输出仍完整。既没有输入文件也没有前置产物、没有输出，或某个前置步骤不发布文件时，命令每次都会执行。文件缓存暂不处理目录树。

包发现不会运行依赖的脚本。显式构建工作区时，所选成员各自作为项目构建。示例沿用默认构建流程。元数据、编辑器查询和格式化均不运行配置。格式化包含已配置的脚本，在生成之前就能使用。完整 API 见[标准库参考](stdlib.zh-CN.md#build-scripts)。

<a id="build-output-layout"></a>

## 构建输出布局

默认产物布局如下；其中规范包路径按目录层级展开，例如 `alice::myapp::utils` 对应 `alice/myapp/utils`：

```text
_artifact/
├── check/
│   ├── pkg/<canonical-package-path>/<last-path-segment>.interface
│   └── deps/<owner>/<module>/pkg/<canonical-package-path>/<last-path-segment>.interface
├── build/
│   ├── pkg/<canonical-package-path>/<last-path-segment>.interface
│   ├── pkg/<canonical-package-path>/<last-path-segment>.core
│   ├── pkg/<entry-package-path>/goml_generated.go
│   └── deps/<owner>/<module>/pkg/<canonical-package-path>/<last-path-segment>.*
├── test/
│   ├── base/
│   │   ├── pkg/<canonical-package-path>/<last-path-segment>.*
│   │   └── deps/<owner>/<module>/pkg/<canonical-package-path>/<last-path-segment>.*
│   ├── internal/
│   │   ├── pkg/<canonical-package-path>/<last-path-segment>.*
│   │   ├── goml_generated.go
│   │   ├── tests.json
│   │   └── runner
│   └── external/
│       ├── pkg/<black-box-test-package-path>/<last-path-segment>.*
│       ├── goml_generated.go
│       ├── tests.json
│       └── runner
└── bin/
    ├── <module-name>
    └── <module-relative-entry-path>/<entry-name>
```

`<last-path-segment>` 是规范包路径的最后一段，不是源码中声明的包名；例如，声明为 `package main` 的 `alice::app::cmd::server` 仍使用 `server.core` 和 `server.interface`。

`check` 只需要接口产物；`build` 和 `test` 还生成 Core。每个声明为 `package main` 的入口包在自己的产物目录生成名为 `goml_generated.go` 的 Go 链接文件；普通库包不生成 Go 链接文件。包路径以 `_test`、操作系统名或架构名结尾时，固定文件名不会触发 Go 的特殊文件规则。

接口和 Core 产物使用确定性的 GAF 二进制容器。GAF 载荷直接从编译器数据编码，不经过中间 JSON 值树。

遍历内置 `range`、`Vec`、`Slice` 和 `MutSlice` 值的 `for` 循环直接降级为索引循环，不分配迭代器闭包。

模块根入口包的可执行文件为 `bin/<module name>`；嵌套入口包保留模块内目录并附加入口名。例如，`alice::app::cmd::server` 的输出为 `bin/cmd/server/server`。生产测试依赖在 `test/base` 下只构建一次；内部和外部测试分别在对应测试种类根目录共享一个 Go 入口、清单和运行器。运行器文件在 Windows 上带 `.exe` 后缀。外部依赖在各阶段根目录使用相同的 `deps/<owner>/<module>/pkg/...` 结构。

配置的产物目录不参与包发现，也不能作为检查、构建或测试目标。`goml new` 生成的 `.gitignore` 默认包含 `/_artifact/`；修改 `build.target-dir` 后应同时修改项目自身的 `.gitignore`。

<a id="tests"></a>

## 测试

<a id="test-functions-and-attributes"></a>

### 测试函数与属性

使用 `#[test]` 将顶层函数标为测试：

```goml
package math;

use std::testing;

#[test]
fn addition_works() -> () {
    testing::assert_eq(1 + 1, 2)
}
```

带有 `#[test]` 的函数必须满足：

- 只能是顶层函数，不能是 impl 方法、`extern fn`、结构体、枚举或 trait；
- 不能命名为 `main`；
- 不能有参数或类型参数；
- 返回类型必须为 `()`；
- 同一测试包内生成的规范测试 ID 必须唯一。

测试函数不要求 `pub`。`#[test]` 属性本身不带参数列表。使用 `#[ignore]` 或 `#[ignore("reason")]` 可以默认跳过测试。若将它标在参数化测试函数上，该函数的所有用例都会被跳过。

```goml
#[test]
#[ignore]
fn unfinished_case() -> () {}

#[test]
#[ignore("requires an external service")]
fn integration_case() -> () {}
```

参数化测试在顶层函数上使用一个或多个 `#[test_case(...)]` 属性来代替 `#[test]`。测试用例接受字符串和布尔实参，并对照函数参数检查。每个用例获得内容派生的稳定 ID，而列表、过滤、文本/JSON 报告、产物清单和 CodeLens 仍使用可读显示名。普通零参数 `#[test]` 函数不变。

```goml
use std::testing;

#[test_case("left", true)]
#[test_case("right", false)]
fn is_left(value: string, expected: bool) -> () {
    testing::assert_eq(value == "left", expected)
}
```

`std::testing` 中的断言和载荷提取辅助函数见[测试断言](stdlib.zh-CN.md#testing-assertions)。

<a id="white-box-and-black-box-tests"></a>

### 白盒与黑盒测试

白盒测试文件与被测源码位于同包目录。文件名必须以 `_test.goml` 结尾，并声明相同包名：

```text
math/
├── math.goml
└── math_test.goml
```

`math_test.goml`：

```goml
package math;

use std::testing;

#[test]
fn private_helper_works() -> () {
    testing::assert_eq(private_helper(), 42)
}
```

测试构建将生产源码和同目录所有 `*_test.goml` 合并为一个包，因此白盒测试可访问包的私有顶层项。对生产目标执行普通 `goml check`、`goml build` 或 `goml run` 时，这些文件不参与编译。

黑盒测试位于被测包的 `tests/` 目录。整个目录构成名为 `tests` 的包。必须显式导入被测包，且只能访问其公开 API；不能在 `tests/` 下创建嵌套测试套件：

```text
math/
├── math.goml
└── tests/
    ├── api_test.goml
    └── smoke_test.goml
```

`math/tests/api_test.goml`：

```goml
package tests;

use alice::myapp::math;
use std::testing;

#[test]
fn public_add_works() -> () {
    testing::assert_eq(math::add(20, 22), 42)
}
```

若被测包身份为 `alice::myapp::math`，上例测试包的规范身份为 `alice::myapp::math::tests`。普通包发现排除 `tests` 目录，生产包不能导入黑盒测试包。

在编译器仓库中，标准库行为测试位于 `lib/std/<package>/tests/`，使用原生 GoML 断言或固定的已知答案数据。在仓库根目录运行 `just test-stdlib`。对这个源码模块，各命令的行为如下：

- `goml check` 和 `goml api snapshot` 编译本地的 `builtin`、`prelude` 和 `std` 源码。快照列出标准库的公开 API，并把另外两层作为依赖。
- `goml check --tests` 用这些源码构建的 world 检查黑盒测试。
- `goml test` 先在选定的目标目录下，用同级的 `builtin`、`prelude` 和 `std` 源码构建私有的编译器 world，再针对它编译黑盒测试，从而测试当前的库源码。

目前尚不支持标准库白盒测试，使用时会产生诊断。安装的工具链不包含这些测试源码和数据。

<a id="check-and-run-tests"></a>

### 检查与运行测试

`goml check`、`goml build` 和 `goml test` 从当前目录向上发现模块。这些命令默认处理完整模块，支持选择示例，[脚本构建](#programmable-builds)还可以选择命名步骤。它们不接受包或文件目标。`goml check` 默认只检查生产源码；使用 `--tests` 会在生产包检查成功后检查所有白盒和黑盒测试：

```sh
goml check
goml check --tests
goml build
goml fmt
goml fmt --check
```

测试源码不能用于修复自身检查失败的生产包。各测试包共用已检查的生产包接口，测试专用接口写入 `<target-dir>/check/tests/`。

运行 `goml check --warn-missing-effects` 时，如果 `pub` 函数或 `pub` 固有方法省略了[效应上界](language/effects.zh-CN.md#syntax-and-defaults)，编译器会发出警告。这项 `missing_effects` 检查默认关闭。启用后会检查所选模块的生产包，带上 `--workspace` 时会检查每个工作区成员的生产包。即使带上 `--tests`，这项检查仍会跳过依赖和测试源码。直接调用 `gomlc check` 时，可加上 `--warn-missing-effects` 检查输入包。

显式写出 `{*}` 表示不限制效应，可以通过这项检查。要关闭某处的警告，可将 `#[allow(missing_effects)]` 加在函数、固有方法或整个 `impl` 块上。

`goml fmt` 格式化模块源码；`goml fmt --check` 报告格式差异而不写入文件。源码发现规则和选项见[格式化命令](formatting.zh-CN.md#command-line)。

运行测试：

```sh
goml test [FILTER]
```

`FILTER` 对完整测试显示名做子串匹配，例如 `goml test addition`。常用选项：

- `--kind internal|external|all`：只运行白盒、只运行黑盒或所有测试，默认为 `all`；
- `--list`：列出匹配测试，不运行；
- `--ignored`：只运行被忽略测试；
- `--include-ignored`：同时运行普通测试和被忽略测试；
- `--jobs N`：并行工作进程数，默认为 `1`；
- `--seed N`：为每个测试提供可复现的正数种子；
- `--timeout 500ms|30s|2m`：单个测试超时，默认为 `30s`；
- `--nocapture`：让测试的标准输出和标准错误直接继承终端；
- `--update`：[接受实际值](#update-expectations)作为新的期望值；
- `--format text|json`：选择文本或逐行 JSON 结果；JSON 不能与 `--nocapture` 同用；
- `--target-dir`、`--dry-run` 和 `--compiler`：含义与项目构建命令相同。

每个测试在独立运行器进程执行，异常退出和超时不影响其他测试；`--jobs` 控制同时运行的测试进程数。使用 `goml test` 构建运行器需要可用 Go 工具链。

`goml test --no-run` 构建所有选定测试组但不执行。`goml test --no-build` 执行目标目录现有的测试运行器和清单，不编译或链接，可与过滤、`--list` 和分片结合。预构建测试产物必须来自同一源码修订，且使用执行机器的操作系统和架构；`--no-build` 有意跳过新鲜度检查，因此缺失产物会失败而非重建。传输产物时，保留各测试组的 `runner`、`tests.json` 路径及所有相对于可执行文件的运行时库。`--no-build` 与 `--no-run`、`--dry-run` 冲突；`--no-run` 与 `--list` 冲突。

`GOML_TEST_SHARD=INDEX/COUNT` 将匹配的测试分配到多台独立机器上。两个数均为最多九位、从 1 开始的正十进制整数，`INDEX` 不能超过 `COUNT`。应用名称和忽略测试过滤后，驱动器按显示名排序并以轮询顺序分配到分片。例如，在四台机器分别运行 `GOML_TEST_SHARD=1/4 goml test --jobs 4` 到 `GOML_TEST_SHARD=4/4 goml test --jobs 4`。`--list` 使用相同分片选择。未设置或设为空值时运行全部选中的测试；无效值会产生诊断。驱动器会在测试进程中清除此变量，使嵌套的 `goml test` 运行其完整选择。

`goml test --seed N` 通过 `testing::seed()` 向每个测试进程提供一个可复现的正数种子。失败摘要打印重放种子，每个 JSON 结果事件都包含它。捕获的 stdout 和 stderr 按测试进程隔离，除非选择 `--nocapture`，否则仅失败时输出。

<a id="update-expectations"></a>

#### 更新期望值

`goml test --update` 运行选定的测试并接受实际值。它改写[内联期望值](stdlib.zh-CN.md#inline-expectations)的字符串字面量，并为自行维护 golden 文件的测试设置 `UPDATE_EXPECT=1`。提交前请检查产生的差异：

```sh
goml test renders_values --update
```

在此模式下，内联期望值不匹配不会使测试失败，因此同一测试中后面的期望值也会更新。其他失败仍使命令失败，但失败之前记录的期望值仍会更新。

不含换行的值写为带引号的字符串，多行值写为 `\\` 字符串。含有回车或其他控制字符的文本始终使用带转义的引号字符串。原本已格式化的源文件会保持格式化。

出现以下情况时，期望值保持不变，命令失败：

- 源码中已不再是构建测试时的值；
- 期望文本不是字符串字面量，或调用中有多个参数与其匹配；
- 同一期望值收到不同的值，例如在循环中；
- 期望值属于另一个模块。

`--update` 与 `--no-build`、`--no-run` 和 `--list` 冲突。使用 `--format json` 时，已更新文件的列表输出到标准错误。

<a id="source-statistics"></a>

## 源码统计

```sh
goml stat
goml stat --by-package
goml stat --by-file
goml stat --by-file --sort
goml stat --by-package --sort lines
goml stat --workspace
goml stat -p alice::app
```

在模块内运行 `goml stat` 可统计本地 `.goml` 文件数和物理行数。表格按生产源码（`Production`，含配置的构建脚本）、测试（`Test`，含内部测试、黑盒测试和示例中的测试）和示例（`Example`，具名示例中的其余源码）分组。每个文件只计入一个分组，并计入总计。

在不属于任何模块的工作区目录中运行，或指定 `--workspace` 时，表格按声明顺序列出各成员的统计数据和工作区总计。使用 `-p` 或 `--package` 可查看指定成员的分类统计。

使用 `--by-package` 时，每个包占一行，显示文件数和各项行数，各模块内按规范包路径排序。内部测试计入所属包，黑盒测试以 `::tests` 后缀单独列出。具名示例使用形如 `alice::app::examples::basic` 的包路径。配置的构建脚本计入模块根包。

使用 `--by-file` 时，每个文件占一行，各模块内按路径排序。统计单个模块时，路径相对于模块根目录。统计整个工作区时，路径相对于工作区根目录。总计行列出文件总数和各项行数之和。

`--by-package` 和 `--by-file` 都可以与 `--workspace` 或 `-p` 搭配使用。两个分组选项互斥。

单独使用 `--sort` 等同于 `--sort code`，按代码行数从多到少排列。使用 `--sort FIELD` 或 `--sort=FIELD` 可指定按 `files`、`lines`、`code`、`comment` 或 `blank` 降序排列。`--by-file` 模式下不能按 `files` 排序。排序作用于整张表，工作区各成员的结果一起排序。数值相同时保持原有顺序，总计始终在最后。省略 `--sort` 时保留默认顺序。

总行数（`Lines`）等于代码行（`Code`）、注释行（`Comment`）和空行（`Blank`）之和。空行和仅含空白字符的行都计为空行。独占一行的 `//` 注释（包括文档注释）计为注释行。带行尾注释的代码和原始字符串中的非空行都计为代码行。

命令沿用[格式化工具的源码选择规则](formatting.zh-CN.md#command-line)，跳过依赖、构建产物、隐藏目录、嵌套模块和 `testdata/`。它只读取本地文件，无需解析依赖、调用编译器、运行构建脚本或写入产物。

<a id="lsp-and-editor"></a>

## LSP 与编辑器

项目配置和模块依赖解析由 `goml` 驱动器负责。LSP 通过 `goml __project-info --source <PATH>` 请求带版本项目描述，并连同打开文档内容传给编译器查询引擎。描述提供规范模块身份、源码目录、分开的生产/开发依赖边及配置监视路径。此操作读取本地文件和缓存依赖，不编译、获取或写入构建产物。依赖失败保持为诊断；可用根元数据被保留以供本地包补全。

项目描述客户端验证协议版本 1，在所监视配置内容和规范路径不变时缓存成功描述。普通源码编辑复用项目解析，并仍参与编译器源码分析指纹。创建工作区、依赖清单变化、替换和注册表索引变化触发重新解析。缺失依赖和无效描述在编辑后重试，不缓存为成功项目。编译器仍负责源码导入解析、可见性和类型检查。

`GOML_PROJECT_DRIVER` 显式选择驱动器。否则客户端使用同级 `goml`、`GOML_HOME/bin/goml` 或 `PATH`；仓库测试可提供 `GOML_TEST_GOML`。驱动器和语言服务器必须支持相同项目描述协议。扩展捆绑两种工具，并提供 `goml.driverPath` 用于自定义安装。现有编译器构建命令和驱动器协议不变，因此固定 stage0 可继续构建工具。

LSP 在各自包上下文中分析生产文件、内部和黑盒测试，因此诊断、补全、悬停及跳转定义遵循与编译相同的可见性规则。普通和参数化测试用例上显示测试 CodeLens。VS Code 扩展保存文件后，以所选测试显示名和种类调用模块级 `goml test`。

枚举补全根据预期类型提供上下文构造器，并根据被匹配表达式的类型提供 `match` 模式建议。变体建议显示载荷类型，并为元组或具名字段提供占位符；新匹配模式还提供分支体占位符。现有载荷和分支体会保留。无守卫的无载荷变体分支会排除对应变体建议。仅编辑光标所在的标识符时，补全会复用已检查的类型。文档其他位置发生变化时，补全前会重新分析。

对于[带索引的枚举](language/types.zh-CN.md#indexed-enums-gadts)，补全会在嵌套模式中过滤不相容的变体。悬停显示值在当前分支中细化后的类型。签名帮助显示变体的类型参数、约束和结果类型。可以从变体参数的使用处跳转到其声明。

VS Code 扩展默认只提供语法高亮和括号匹配，不启动语言服务器，也无需安装工具链。设置 `"goml.lsp.enabled": true` 可启用语言服务器功能。此设置立即生效；禁用后会停止服务器。

类型内嵌提示使用不带包限定的短名，类型长度预算为 25 字符，不含前导 `: `。嵌套类型和长名用 `…` 缩写；悬浮提示保留完整推断类型和包路径。

在一个查询上下文内，包分析缓存每个源文件预处理后的 AST，以及每个检查成功的包：

- 源码内容和模块身份完全不变时，复用 AST。
- 包成员和传递依赖指纹不变时，复用已检查的包。
- 编辑一个包会重新检查它及依赖它的包，独立的包仍可复用。依赖中的函数体编辑也会保守地使依赖方失效。
- 打开文档的覆盖内容参与相同的指纹计算。

缓存分析和新分析都使用显式的 GoML 绑定声明；原生验证在 Go 编译或 `goml check --verify-go` 时执行。

语言服务器对监视到的文件变化作如下处理：

- 源码变化会使使用受影响包的文档失效，但保留可复用的包检查结果。
- 无关源文件、构建输出和原生 Go 文件的变化会保留已缓存的文档分析。
- 被跟踪的配置文件（包括模块清单、`goml.work` 和注册表索引）发生变化时，重新解析项目。

要打开 Go 源码，请在类型、函数、方法或常量绑定的原生名称字符串上，或在 `extern struct` 字段和 `extern impl` 方法的声明上执行“转到定义”。此显式导航使用已安装的 Go 辅助工具和当前 Go 构建上下文。

宿主包目录树下的 `go_local_type`、`go_local_ffi` 和 `go_local_const` 支持重命名私有包级名称字符串。请先保存并关闭涉及的 Go 文档。检查对当前绑定和手写宿主 Go 文件中引用的拟议修改。此编辑不涉及其他 GoML 绑定、方法、字段和生成代码。测试前请同步其他绑定并重新生成输出。

自定义 `goml/expandedDerive` 请求返回所请求文档完成内置和可编程 derive 后的格式化 AST。展开文本按需格式化，并缓存在该文档的分析结果中。它使用与 `goml check` 相同的包别名、显式 derive 导入、歧义检查、依赖接口、CTIR 验证器和资源限制。VS Code 命令 `GoML: Show Expanded Derive` 在源文件旁打开结果。

`textDocument/formatting` 的行为见[编辑器格式化](formatting.zh-CN.md#editor-formatting)。

CLI 和 LSP 诊断共享包含可选稳定代码、备注、帮助和建议编辑的模型。CLI 显示 `error[typer/try_error_mismatch]` 或 `warning[typer/unused_result]`；LSP 在 `Diagnostic.code` 暴露相同标识符，并在 `relatedInformation` 暴露次级位置。备注和帮助出现在显示消息中，也单独放在诊断 `data`，连同修复和文档版本。修复包含标题、一项或多项范围编辑，以及 `machine-applicable` 或 `requires-review` 适用性。代码操作拒绝旧文档版本的修复。目前为未使用 Result 警告及三种 [`?` 诊断](language/basics.zh-CN.md#try-operator)分配代码；其他诊断可能省略。

<a id="verify-generated-code"></a>

## 验证生成代码

运行 `just make` 后，从仓库根验证独立源文件：

```sh
stage2/bin/gomlc run-single path/to/main.goml
```

对于项目，在模块内任意位置运行已安装的驱动器：

```sh
goml fmt
goml check
goml build
goml check --tests
goml test
goml run
```

`goml check`、`goml build`、`goml test`、`goml fmt` 和 `goml stat` 都不接受包或文件目标。脚本构建的位置参数用于选择任务。在工作区中使用 `--workspace` 选择所有成员，或用 `-p <module-path>` 选择一个成员。模块有多个可执行包时，`goml run [TARGET]` 接受可选入口包文件或目录。

需要检查编译阶段时，在 `gomlc run-single` 后加 `--dump-ast`、`--dump-expanded-ast`、`--dump-hir`、`--dump-tast`、`--dump-effects`、`--dump-ctir`、`--dump-core`、`--dump-mono`、`--dump-lift`、`--dump-anf` 或 `--dump-go`。`--dump-ast` 展示 derive 展开前的源码降级，`--dump-expanded-ast` 则包含所有生成实现。

使用 `--dump-effects` 查看各函数的推导效应和声明上界。省略的标注显示为 `omitted`。此时，私有函数和 `pub(module)` 函数的调用方使用推导出的效应，`pub` 函数的调用方使用 `{*}`。缩进行列出引入各效应的操作或调用及其在源文件中的字节范围。

修改仓库时，按[开发指南](development.zh-CN.md)运行相关检查。

<a id="architecture-dependency-rules"></a>

## 架构依赖规则

`goml architecture` 根据模块根目录的 `goml.architecture.json` 检查包的直接依赖。它使用 `goml metadata` 提供的解析包图，包括别名导入和重导出，不编译包或下载依赖。`--rules PATH` 选择其他规则文件，相对路径以当前目录为基准；`--compiler PROGRAM` 选择用于解析导入的编译器。

```sh
goml architecture
goml architecture --rules goml.architecture.json
```

版本 1 的规则文件声明带名称的禁止关系：

```json
{
  "schema_version": 1,
  "rules": [
    {
      "name": "reusable-no-app",
      "from": [{"package": "demo::device", "subpackages": true}],
      "forbid": [{"package": "demo::web", "subpackages": true}],
      "scope": "production"
    }
  ]
}
```

选择器使用规范包名。默认仅匹配该包；`subpackages` 为 `true` 时也匹配以 `::` 分隔的后代包。`demo::web` 不会匹配 `demo::website`。列表中任一选择器匹配即可，不支持隐式通配符。`scope` 默认为 `production`；`tests` 检查白盒和黑盒测试导入，`all` 还包括示例。重导出按其源文件类别计入依赖。

违规诊断包含规则名称、来源包、目标包和导入的源码位置。结果排序不受发现顺序影响。包图不完整、依赖未解析、元数据不受支持或规则文件无效时，检查失败，不会报告通过。未知字段和重复规则名均为错误。版本 1 只检查直接依赖，不支持传递禁止、允许列表或例外。该命令检查项目架构，不检查符号可见性或源码 API 兼容性。

<a id="package-metadata"></a>

## 包元数据

`goml metadata --format json` 为外部工具输出带版本、顺序确定的包图。`--mode files` 只发现文件，不需要编译器；默认的 `--mode graph` 调用匹配编译器的 package-info 解析器，解析包依赖。`--compiler PATH` 指定编译器。两种模式均为只读：不获取依赖、不编译包、不写构建产物。存在锁文件时，使用本地已有源码遵守锁定结果。

schema 版本 1 包含 `schema_version`、`toolchain_version`、`root_module`、`mode`、`complete`、`modules`、`packages`、`edges` 和 `diagnostics`。模块和包 ID 使用规范身份。包目录和源文件路径相对于所属模块；文件区分生产代码、内部测试、外部测试和示例。模块来源区分根模块、路径、工作区成员、替换和注册表依赖。存在锁定来源时，`locked` 对象记录所选来源、提交、校验和及依赖名称；否则为 null。依赖边包含来源与目标包、导入写法、文件类别、重导出标记和源码位置。边的源码路径为绝对路径；行号和 UTF-8 字节列号从一开始。

缺失依赖、包 ID 冲突、无法解析包导入或编译器元数据不受支持时，输出 `complete: false`、诊断消息，并以非零状态退出。JSON 保留在 stdout，诊断文本输出到 stderr。多个目录提供同一包 ID 时，包列表省略该 ID，导入它的边以 null 为目标。包图模式解析所属包和导入别名，不检查导入成员的类型或访问权限。标准库端点通过可执行文件相对位置的库源码解析，不展开其完整传递依赖图。

文件元数据可替代测试快照和源码归档中手工维护的包清单。发布者仍需明确选择额外的资源文件和许可证文件。
