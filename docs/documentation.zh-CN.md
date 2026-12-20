<a id="goml-api-documentation"></a>

# GoML API 文档

[English](documentation.md) | [简体中文](documentation.zh-CN.md)

`gomldoc` 从已检查的 GoML 源码生成文档。它与编译器查询引擎共用包分析、依赖导航、derive 展开和类型检查。文档生成不构建原生可执行文件。编译期求值和 Go FFI 验证仍遵循普通分析规则。

<a id="commands"></a>

## 命令

在模块内任意目录运行：

```sh
goml doc
goml doc --format json
goml doc --document-private-items
goml doc --target-dir build --dry-run
```

驱动器准备依赖并为所在模块调用 `gomldoc`。默认输出为 `<target-dir>/doc`，目标目录来自 `goml.toml` 或 `--target-dir`。包含生产包；排除测试、`testdata`、隐藏目录、构建目标目录和嵌套模块。

文档生成器依次通过 `--documenter`、`GOMLDOC`、`goml` 同目录程序、`GOML_HOME/bin` 和 `PATH` 查找。`--compiler` 选择驱动器项目发现使用的编译器。

独立命令使用本地可用的依赖源码：

```text
gomldoc [OPTIONS] [MODULE_DIR]

--format html|json        default: html
--output DIR              default: <target-dir>/doc
--target-dir DIR          override the module build target directory
--document-private-items  include private declarations and members
-h, --help
--version
```

`MODULE_DIR` 默认为当前目录；所在的清单确定模块。显式相对输出路径相对于工作目录。相对的 `--target-dir` 相对于模块根目录，并将该构建目录排除在发现范围之外。如果缺少依赖，先用 `goml update` 准备，或使用 `goml doc`。

独立命令成功时退出码为 0，分析或输出失败时为 1，参数无效时为 2。链接警告不会导致生成失败。

文档生成器会保护已有文件：

- 只有分析和渲染都成功后才写入输出，因此运行失败会保留原有文档。
- 已有输出目录必须带有 `.gomldoc` 归属标记。其他已有目录绝不会被替换。
- 生成的文件归文档生成器管理，并在下次成功运行时替换。
- 输出目录的上级目录可以是符号链接，但输出目录本身必须是真实目录。

<a id="comments"></a>

## 注释

```goml
//! Package overview.
package example;

/// A named value.
///
/// The public field can be read by callers.
pub struct Value {
    /// Display name.
    pub name: string,
}
```

`///` 和 `//!` 的规则见[注释语法与附着关系](language/basics.zh-CN.md#comments-and-api-documentation)。文档可以出现在函数、类型、常量、静态项、字段、变体、trait 成员、实现、方法和公共重导出上。[格式化器会保留附着关系](formatting.zh-CN.md#comments-and-literals)。

<a id="rendering-and-links"></a>

## 渲染和链接

支持的 Markdown 子集包含段落、ATX 标题、扁平的 `-` 或 `*` 项目符号列表、单反引号行内代码、三反引号围栏代码块和链接。原始 HTML 会被转义。尚未实现表格、强调、嵌套列表、图片和完整 CommonMark 语义。

`[Value]`、``[`Value`]`` 和 `[a value](goml:models::Value)` 是 API 引用。名称在声明文件的包及导入上下文中解释，包括显式重命名的导入和包声明的默认别名。支持规范包路径和 `module::` 路径。解析不会根据全局名称后缀猜测目标。无法解析或有歧义的引用产生诊断。已知但未生成页面的目标（如外部依赖）会渲染为文本。

普通链接目标接受 `https:`、`http:`、`mailto:` 和本地片段。其他协议会渲染为文本。所有 HTML 和 CSS 均在本地，打开 `index.html` 即可离线使用。

公共 API 输出排除私有声明、私有字段、私有固有方法，以及属于私有类型或 trait 的实现。公开枚举页面省略 `pub(module)` 变体，并为含有隐藏变体的枚举标出 `#[non_exhaustive]`。签名显示声明的表示方式、布局、变体属性及求值后的判别值。trait 成员继承 trait 的可见性。泛型参数、约束、`where` 子句、别名和关联类型保留在签名中。方法体和常量/静态项初始化器被省略。重导出保留原始目标，生成的 API 会被标记为生成项。

<a id="output"></a>

## 输出

HTML 输出包含模块索引、每个包的页面、专门的结构体/枚举/trait 页面和样式表。符号标识符和页面名使用规范标识，trait 实现通过实现签名区分。页面显示相对源文件名和从 1 开始的源码行号；生成的声明使用第 0 行。

JSON 输出为 `module.json`：

```json
{"schema_version":1,"module":"example","packages":[]}
```

每个包包含 `name`、合并后的 `documentation`、`sections` 和 `items`。每节保留相对 `source`、`documentation` 和已解析的 `links`，使来自不同文件的包描述保留各自的导入上下文。每个条目包含 `id`、`name`、`qualified_name`、`kind`、`public`、`signature`、`documentation`、`source`、`line`、`generated`、`target`、`links`，以及递归嵌套的 `members`。链接包含引用 `text` 和规范 `target`。消费者必须检查 `schema_version`；此 schema 独立于编译器产物格式。

输出顺序是确定性的。生成内容既不含时间戳，也不含绝对源码路径。HTML 和 JSON 是同一文档模型的不同投影。

<a id="development"></a>

## 开发

`just make` 构建 `stage2/bin/gomldoc`；`just install` 和发布归档均包含它。它使用编译器版本模块和相对于可执行文件的库资源。

实现位于 `gomlc/doc_comment`、`gomlc/query/documentation*`、`gomlc/doc` 和 `gomlc/cmd/gomldoc`。项目集成位于 `goml/commands/doc.goml` 和 `goml/cmd/goml/doc.goml`。测试覆盖附着关系、可见性、导入、输出、错误和 CLI 集成。工具链及打包改动需要运行 `just ci`，包括不动点检查和重定位归档检查。

依赖文档站点、搜索、HTTP 服务器、自动启动浏览器和文档测试属于后续工作。

<a id="source-api-snapshots"></a>

## 源码 API 快照

`goml api snapshot` 检查模块，并将带版本的 JSON 快照写入标准输出。它复用正常的依赖发现和接口产物流水线，因此可能创建检查产物，并需要所选编译器。构建进度和诊断保留在标准错误。可以重定向标准输出保存基线：

```sh
goml api snapshot > baseline.json
goml api snapshot --target-dir build > current.json
goml api diff baseline.json current.json
```

两个操作都可使用 `--compiler PROGRAM` 选择编译器。`api diff` 不重新构建模块，而是输出 JSON 报告：没有破坏性或潜在破坏性变化时退出 0，需要审阅时退出 1，编译器无法读取或验证快照时退出 2。

较早的版本 1 快照可以省略 `referenced_contracts` 和 `unresolved_reexports`。如果包含这两个字段，前者必须是记录声明及契约种类的符号表，后者必须是由非空路径字符串组成的数组。

快照 schema 版本 1 记录：

- 模块及其公开路径
- 规范声明和结构化类型
- 泛型参数和谓词
- 公开字段和枚举变体
- trait 成员及实现
- 已求值的常量值
- 公开 derive 入口

重导出同时保留消费者路径和目标声明。对象键和无序声明会排序。私有函数体、文档、源码位置、产物哈希、函数参数名称和模块内部声明都不进入快照。固有方法路径包含接收者及其特化参数；公开签名可达的依赖类型和 trait 契约单独保存在 `referenced_contracts`。重导出契约通过依赖接口解析；无法获得的目标会出现在 `unresolved_reexports` 中，比较此类快照需要审阅。

使用已安装的工具链时，`goml api snapshot` 从检查模块所用的编译器 world 中读取标准库、prelude 和 builtin 依赖接口。它依据接口记录的依赖哈希解析重导出链；接口哈希冲突会使快照生成失败。独立的 `gomlc api-snapshot` 命令仍可通过 `--input` 和 `--dependency` 接收单独的接口文件。缺少外部重导出声明所在的接口时，该重导出保持未解析状态。

derive 入口和普通声明可以具有相同的公开路径。两者并存时，普通声明在 `symbols` 中沿用源路径，而 derive 入口使用 `#[derive(package::Name)]` 作为键。重导出路径也遵循这条规则。没有同名声明的 derive 入口保留原有版本 1 的键。差异比较按命名空间匹配这两种写法，增删同名声明时只报告该声明自身的变化。将存在重名的快照与旧基线比较时，请使用认识该标记键的 diff 工具。

报告对每项变化分类：

| 类别 | 含义 |
| --- | --- |
| `breaking` | 删除了公开路径或契约成员 |
| `potential` | 契约或声明身份发生变化 |
| `added` | 新增了公开路径 |

因此，保留 facade 但移动目标声明时，会报告声明变化，不会被默默视为保持了身份。泛型参数重命名、等价但表达方式不同的约束仍可能需要审阅。给穷尽枚举新增变体或给 trait 新增成员可能影响匹配或下游实现，因此会保守报告。

枚举契约可以包含 `repr`、`layout` 和 `non_exhaustive`。含隐藏变体的枚举也会设置最后一个标志。公开变体可以包含 `construct_module` 和 `boxed`。若枚举使用 `#[repr(T)]`、派生 `EnumValue` 或显式指定了任一判别值，每个公开变体都会以十进制字符串形式记录 `discriminant`。给已是非穷尽的枚举新增变体时，差异报告将其归为 `compatible`。新增外部兜底分支要求、将构造权限限制在模块内，或修改现有整数表示或判别值，均归为 `breaking`。

效应声明使用独立的符号键，例如 `effect sample::Audit`。函数类型在 `effects` 中记录允许的效应标签，`{}` 对应空数组。省略上界和显式写出 `{*}` 都会省略此字段。带有效应参数的函数还会记录 `effect_parameters`。trait 声明和实现若有关联效应，会将其记录在 `associated_effects` 中。

效应上界的变化按以下规则分类：

- 放宽函数的效应上界可能破坏调用方。收紧则为 `compatible`。
- 回调参数的方向相反：允许回调使用更多效应，既有调用仍然有效。
- 返回的函数沿用外层函数的规则。
- 若两个上界互不包含，则为 `breaking`。
- trait 方法须同时为调用方和实现方保持其上界。
- 存储的或深层嵌套的函数类型中的变化、公开效应定义的变化以及关联效应契约的变化，均为 `breaking`。

若只有兼容的变化，退出状态仍为 0。

检查范围是源码 API 结构，不是运行时行为或二进制 ABI。它不证明常量初始化过程的行为、宏展开行为、与平台有关的外部 ABI 兼容性，以及所有下游类型推断交互都兼容。当前接口产物不能单独保留 trait 方法首参数是否拼写为 `self`；此类源码语法区别不在版本 1 的检查范围内。无法表示的动态编译期常量会使快照失败，而不是生成不完整的常量契约。重要的 facade 迁移除快照报告外，还应使用独立编译的消费者模块验证。
