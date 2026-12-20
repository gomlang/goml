<a id="developing-goml"></a>

# 开发 GoML

[English](development.md) | [简体中文](development.zh-CN.md)

所有 `just` 配方都在仓库根目录运行。全部命令见 [.justfile](../.justfile)。

<a id="requirements"></a>

## 环境要求

构建工具链需要：

- Linux amd64 或 macOS arm64
- Go 1.26 或更新版本
- `just`、Bash、curl 和 tar
- `sha256sum` 或 `shasum`

运行测试还需要 C 编译器，因为 Go 的竞态检测器要用到它。完整 CI 另外需要 Node 20+、npm、jq、Python 3、Perl 的 `shasum`（用于校验和可移植性测试），以及 Linux 开发头文件（用于检查生成的系统调用 ABI 和记录布局）。

独立的 [gomlgo 前端和解释器](https://github.com/gomlang/gomlgo)面向 Go 1.26，运行它及其差分测试需要 Go 1.26.x。

<a id="build-and-test"></a>

## 构建与测试

```sh
just make
just test
just ci
just clean
```

- `just make` 直接从固定版本的 stage0 增量构建 stage2。
- `just test` 构建工具，并运行编译器、驱动器和标准库测试。`just all` 是它的别名。
- `just ci` 执行干净的 stage2 构建，验证自举不动点，运行测试，编译编辑器扩展，并对发布归档做冒烟检查。
- `just clean` 删除根目录、编译器和驱动器的构建缓存，以及生成的开发阶段工具链，但保留已下载的 stage0 工具链。

标准库行为测试位于实现旁边的 `lib/std/<package>/tests`，用 `just test-stdlib` 运行。已知答案的来源、数据格式和更新方法见[标准库已知答案](../lib/std/KNOWN_ANSWERS.zh-CN.md)。

本地 CI 会并发运行各检查组。以下三个环境变量可以调整这一行为：

- `GOML_CI_SEQUENTIAL=1` 让各组依次运行。
- `GOML_BUILD_JOBS` 限制自举时构建包的工作线程数。
- `GOML_TEST_JOBS` 覆盖编译器、驱动器和标准库测试套件的并发度。

如果 `PATH` 中有 Yaegi，编译器测试用例会使用它。缺少 Yaegi 或它无法运行某个用例时，回退到原生 Go 编译。

GitHub CI 只构建一次测试产物，然后用 `goml test --no-build` 分片运行。任务依赖见[工作流](../.github/workflows/ci.yml)，分片和产物复用见[测试命令](tooling.zh-CN.md#check-and-run-tests)。

<a id="bootstrap"></a>

## 自举

自举读取 [bootstrap/stage0.env](../bootstrap/stage0.env)，为宿主选择已发布的 `linux-amd64` 或 `darwin-arm64` stage0 归档，并验证其固定的 SHA-256 校验和。两个平台使用同一发布版本。若要跳过下载，可将 `GOML_STAGE0_ARCHIVE` 设为宿主对应固定归档的本地副本。不受支持的宿主会在下载任何内容或清理任何自举输出之前被拒绝。

`just bootstrap` 依次执行：

1. 用 stage0 重建 stage2。
2. 用 stage2 构建 stage3。
3. 用 stage3 重建编译器和驱动器产物，并与第一次 stage3 构建的结果比较。

<a id="macos"></a>

### macOS

完整的 `just ci`、编译器和标准库测试套件需要 Linux amd64，因为它们会用到 Linux 系统调用和 ABI 头文件。在 macOS arm64 上，先运行 `just make` 或 `just bootstrap`，再运行 `just _ci-toolchain-scripts` 和 `just _ci-release-smoke`。它们检查安装、缓存、打包和已发布工具链的工作流，同时也是原生自举和运行时验证。

GitHub CI 在 Linux 上交叉编译 macOS arm64 归档，这项 CI 检查允许失败。但正式发布仍要求两个平台的归档都通过验证。

<a id="local-toolchains"></a>

## 本地工具链

本地开发使用 `stage2/bin`。每个工具链前缀（`stage0`、`stage2` 和 `stage3`）包含：

- `bin`：命令行工具
- `lib`：库项目
- `lib/compiler`：已完成初始化的编译器 world

下载的归档缓存在 `_bootstrap/cache`。编译器和驱动器的自举产物分别存放在各自模块内的 `_bootstrap` 目录。Git 会忽略所有生成的输出。

`just install` 将工具安装到 `${GOML_HOME:-$HOME/.goml}` 并完成初始化。请把其中的 `bin` 目录加入 `PATH`。

<a id="repository-layout"></a>

## 仓库结构

根目录的 `goml.work` 将 `gomlc` 和 `goml` 两个模块组织在一起：

- 驱动器（`goml`）负责清单解析、工作区选择、注册表索引和依赖解析，代码位于 `goml/manifest` 和 `goml/registry`。
- 编译器的查询引擎（`gomlc`）使用 `goml` 生成的项目描述，从不自行解析清单或注册表依赖。

运行 `stage2/bin/goml fmt --check --workspace` 检查工作区格式。`lib/` 下的库模块单独格式化和测试。

[gomlc/testdata/pipeline](../gomlc/testdata/pipeline) 包含源程序，以及每个编译阶段对应的 golden 文件。`just verify-golden` 检查这组用例，`just update-golden` 用自托管编译器重新生成它们。

直接 Go FFI 集成的测试用例位于 [goml/testdata/ffi](../goml/testdata/ffi)，由驱动器回归测试和发布冒烟检查共用。完整的 SQLite 和 LLVM 集成分别维护在 [gomlang/sqlite](https://github.com/gomlang/sqlite) 和 [gomlang/llvm](https://github.com/gomlang/llvm)。

组件专属的命令和架构见[编译器](../gomlc/README.zh-CN.md)和[项目驱动器](../goml/README.zh-CN.md)文档。

<a id="bilingual-documentation"></a>

## 双语文档

英文文档是规范版本，保留在现有路径。根目录的 [AGENTS.md](../AGENTS.md) 只维护英文版。其他每篇 Markdown 文档旁边都有完整的简体中文译本，文件名带 `.zh-CN.md` 后缀。如果一项变更新增或修改了文档、语言语义、公共 API 或开发流程，请在同一次变更中更新两个版本。

两种语言中的代码示例、命令、API 标识符以及诊断或输出文本保持一致。术语保持统一：package（包）、module（模块）、monomorphization（单态化）、closure lifting（闭包提升）和 compile-time evaluation（编译期求值）。`trait` 和 IR 名称用于指代语言或编译器概念时保留英文。完整翻译所有解释性文字，不要用摘要代替整节内容。

[语言指南](goml.zh-CN.md)是概览和阅读导航。具体规则要放在合适的位置：

- 语言规则放在其链接的 `language/` 专题中
- 项目工作流放在[项目工具](tooling.zh-CN.md)
- Go 边界规则放在 [Go 互操作](ffi/bind-go.zh-CN.md)

重组内容时，保留概览中原有的章节锚点，并让它们指向规范专题。其他文档应直接链接到规范专题。

每篇双语文档的两个版本开头都有 `English | 简体中文` 切换链接。若存在中文对应文档，中文文档就链接到中文版本。中文标题带有与英文标题片段相同的显式锚点，使已有交叉引用继续有效。修改标题时，在同一次变更中更新相应的链接和锚点。

在仓库根目录运行 `just check-docs`（或 `python3 tools/check-docs.py`），检查双语覆盖、语言切换、标题结构、代码示例，以及本地链接和锚点。这些检查只能发现结构上的偏差；审阅者仍需确认译文准确完整。纯文档改动只需运行相关的文档检查，不必运行完整的编译器 CI 套件。

<a id="package-boundaries"></a>

## 包边界

运行 `just check-package-boundaries`，验证编译器和驱动器生产代码的导入、依赖分层和导入环。CI 也会运行这项检查。
