<a id="repository-guidelines"></a>

# 仓库规范

[English](AGENTS.md) | [简体中文](AGENTS.zh-CN.md)

GoML 采用自托管方式开发，编译目标为 Go 1.26。指令以英文版为准，中文版供参考。

从受影响的包和最相关的测试入手，按改动范围查阅下方链接中的文档。修复编译器问题时，找出最早产生错误结果的阶段，在该阶段修复。用 `stage2/bin/gomlc run-single --dump-go file.goml` 检查输出，也可以用 `--dump-hir` 或 `--dump-anf` 等选项查看更早阶段的结果。

<a id="bootstrap-and-language-evolution"></a>

## 自举与语言演进

**仓库固定的 stage0 必须能构建 `gomlc/` 和 `goml/`。** 测试和用例可以立即使用新能力。自托管生产代码必须等到发布并升级 stage0 后，才能使用新语法、类型、trait、内建功能或库 API。

- 引入不兼容的语法时，先发布同时支持新旧形式的版本，再升级 stage0、迁移使用方，最后在后续版本中移除旧形式。编译器 CLI、驱动协议和其他自举接口必须与上一版 stage0 保持至少一个发布版本的兼容期。
- 新增标准库 API 时，一并更新源码目录索引、打包、依赖选择、导航、文档和外部测试。在自托管使用方可以迁移之前，保留编译器的回退实现。
- 只有在全新自举的每个阶段都只读取本阶段生成的产物时，产物格式才允许破坏兼容性。格式或 builtin、prelude 契约变更后，重新构建受影响的产物和编译器 world。

<a id="where-to-make-changes"></a>

## 改动位置与职责

| 领域 | 职责与边界 |
| --- | --- |
| [编译器](gomlc/README.zh-CN.md) | `hir/` 解析名称。`checker/` 负责类型驱动的决策，包括上下文枚举模式解析。`tast/` 管理带类型的数据。TAST 和后端的生产代码不得导入检查器。 |
| 控制流 | [ANF](gomlc/anf/model.goml) 连接点是局部续延。保留[词法作用域和尾位置的 `Jump` 参数](gomlc/anf/verify.goml)。将递归连接点[降级](gomlc/go_backend/lower.goml)为不含 `goto` 的结构化 Go 循环。保留带标签的 `break` 和 `continue`、续延合并及[死代码消除](gomlc/go_backend/dce.goml)。 |
| [驱动程序](goml/README.zh-CN.md)与 LSP | 由 `goml/` 负责[清单、工作区和注册表解析](docs/tooling.zh-CN.md)。LSP 分析、依赖导航和文档缓存复用 `gomlc/query/`。 |
| [包](docs/language/packages.zh-CN.md) | 导入仅在当前文件内生效。即使在工作区内，`pub(module)` 也只对同一规范模块内的包可见。依赖接口要保留使用可见 API 所需的元数据。当前包的代码生成需要包含私有项的完整环境。 |
| [库](docs/library-boundaries.zh-CN.md) | 只有 `lib/builtin/` 定义运行时 extern 和语言项。`lib/prelude/` 提供自动进入作用域的 API。`lib/std/` 算法使用 GoML 和编译器钩子实现。[用户 Go FFI](docs/ffi/bind-go.zh-CN.md) 信任显式签名，原生验证留给 Go 构建。 |

遇到查找歧义、查找失败、缓存无效或依赖错误时，返回失败值，让调用方报告可恢复的诊断。环境和查找代码不得终止编译器。

<a id="editing-conventions"></a>

## 编辑约定

- 不添加代码注释。[GoML](docs/goml.zh-CN.md) 使用四空格缩进和显式顶层签名，函数和包用 snake_case，类型用 CamelCase。TypeScript 使用两空格缩进，组件用 PascalCase，优先使用具名导出。
- 有自然接收者时，将操作定义为方法并通过接收者调用。独立构造函数保留为自由函数。类型推断允许时优先使用上下文枚举变体。`Vec` 优先用下标访问，`FrozenVec` 或查找语义不同的 API 保留 `get`。
- 同步更新英文 Markdown 和完整的 `.zh-CN.md` 译文。保留[锚点、示例和 API 名称](docs/development.zh-CN.md#bilingual-documentation)。语言或内建功能变更时，更新相关[专题](docs/goml.zh-CN.md#reading-guide)、示例、限制、[对照表及文法](docs/language/grammar.zh-CN.md)。标准库公开 API 变更时，更新[标准库参考](docs/stdlib.zh-CN.md)中的说明、示例、限制和常见任务表。

<a id="tests-and-golden-files"></a>

## 测试与黄金文件

选择能稳定复现目标行为的最小回归测试。

- 在 `gomlc/testdata/` 下，用 `pipeline/NNN_description/main.goml` 测试 IR 和执行结果，用 `module/projectNNN_description/` 测试多包输出，用 `module_diagnostics/` 测试可见性和包错误，用 `formatter/*.input.goml` 测试格式化。
- **不得手动编辑快照**，包括 `.golden.goml`、生成的 Go 文件和 `.out` 文件。只能用 `just update-golden` 重新生成，并检查差异中是否有意外变更。
- 需要 world 的编译器 CLI 测试使用 [`compiler_command`](gomlc/test_support/compiler.goml)，以便切换工作目录后仍能复用 `GOML_TEST_COMPILER_WORLD`。仅在测试 world 构建或命令不支持 `--world` 时直接调用。
- 标准库行为测试放在 `lib/std/<package>/tests/`，声明 `package tests`。使用原生断言和[固定的已知答案](lib/std/KNOWN_ANSWERS.zh-CN.md)。仅在互操作测试中使用用户 FFI。
- 版本预期值从版本模块推导。除非测试消歧，否则避免在测试或示例中将 trait 命名为 `Eq` 或 `Hash`。

<a id="validation"></a>

## 验证

从仓库根目录运行 [just 任务](.justfile)。本地命令使用 `stage2/bin`。工具或相邻的 `stage2/lib/` 资源缺失或过期时，运行 `just make`。构建输出放在 `_bootstrap/`、`_artifact/` 或配置的目标目录。

编辑 `.goml` 后，在测试或提交前，进入每个受影响的模块运行 `goml fmt`，例如 `(cd gomlc && ../stage2/bin/goml fmt)`。根工作区只包含 `gomlc/` 和 `goml/`。`lib/` 下受影响的模块要分别格式化。[模块格式化](docs/formatting.zh-CN.md#command-line)会跳过 `testdata/`。

| 改动 | 检查 |
| --- | --- |
| Markdown | 纯文档改动只需运行 `python3 tools/check-docs.py` |
| 导入或包归属 | `just check-package-boundaries` |
| 编译器或驱动程序 | `goml test FILTER` 在模块内匹配[测试名称](docs/tooling.zh-CN.md#check-and-run-tests)。需要加载资源的编译器测试沿用 [`just test`](.justfile) 中的准备步骤。`just verify-golden` 检查快照。`just test` 运行编译器、驱动程序和标准库测试。 |
| 标准库 | `just test-stdlib` |
| [VS Code](editors/vscode/README.zh-CN.md) | `just vscode-ext` 和 `(cd editors/vscode && npm run test:unit)` |
| 自举兼容性、工具链构建、打包、发布准备或明确要求 | 在 Linux amd64 本地运行 `just ci`。macOS 检查见[开发指南](docs/development.zh-CN.md)。 |

检查通过后，仅在有新改动或仍有未解决的风险时扩大范围或重跑。说明改动内容、已运行的检查及尚未验证的部分。

<a id="commits-and-releases"></a>

## 提交与发布

- 优先使用祈使语气的 Conventional Commits。逻辑、测试源码和生成的快照按此顺序分别提交，跳过未涉及的类别。PR 中说明行为变化、链接相关 issue 并报告验证结果。
- 遵循[发布指南](docs/releasing.zh-CN.md)。早期自举阶段用 `just set-version` 每次递增一个 `0.1.x` 补丁版本。合并前 main CI 必须通过，打标签前须确认目标提交已通过 main CI。
- 固定 [stage0](bootstrap/stage0.env) 时，只能使用同一已发布版本的 Linux amd64 和 macOS arm64 归档，两个 SHA-256 摘要均取自 `SHA256SUMS`。依次运行 `just set-bootstrap-stage0` 和 `just bootstrap`。先单独提交版本和校验和变更，再迁移使用方。
