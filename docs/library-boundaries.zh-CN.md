<a id="library-boundaries"></a>

# 库的边界

[English](library-boundaries.md) | [简体中文](library-boundaries.zh-CN.md)

本文说明哪些代码属于标准库，哪些代码属于独立的生态模块。

`lib/std` 存放可广泛复用的值类型、算法和组合契约。其中的算法用 GoML 编写，只依赖 `builtin`、`prelude` 和其他标准包。标准包通过编译器拥有的内置运行时钩子执行宿主操作，从不使用用户 Go FFI 或元数据发现。

协议引擎、应用策略、大型数据集和领域专属类型不放在标准库中，而是位于 `../gomlang/` 下独立管理版本的同级仓库。

不要急于新建包的归属，先考虑扩展现有包。只有当真实的消费者及其迁移测试需要时，才提取共享模块。两个生态模块共享实现时，不必把它移入标准库。

<a id="ownership"></a>

## 归属

| 标准库 | 生态 |
| --- | --- |
| `std::bytes`、`std::text`、`std::unicode`、`std::utf8`、`std::num`、`std::collections`、`std::error` | `regexp`、`parser::scanner`、`tabwriter`、`unicode_text`、`template` |
| `std::io`、`std::fs`、`std::testing::fs`、`std::testing::io` | `archive`、`compress`、`object`、`dwarf` |
| `std::encoding`、`std::bytes::endian`、`std::hash`、`std::crypto` | `asn1`、`xml`、`html`、`mime`、`mail`、`x509::pkix` |
| `std::net` 地址值、`std::net::url`、`std::path::slash` | `http`、`textproto`、`request`、`web` |
| `std::math`、`std::rand` | `bigint`、`bigmath`、`datetime`、`sql`、`tracing`、`image`、`color` |
| 已有的 `std::json`、`std::toml`、`std::bincode` | 其他格式引擎和 `go_doc` |

部分边界需要进一步说明：

- 标准库中的 Unicode 标量分类和大小写转换共用一份固定版本的数据集。字素布局和终端宽度属于 `unicode_text`。时区和公共后缀数据集留在生态中。
- 通用的 URL 和 IP 值不携带 HTTP 客户端策略。
- 词法斜杠路径与宿主文件路径操作保持分离。

公共 API 及其限制记录在[标准库参考](stdlib.zh-CN.md)和各生态模块的 README 中。归属表不承诺与 Go API 兼容。Go 源码注释工具属于 `go_doc`，它独立于 GoML 文档，也独立于单独的 [gomlgo 前端](https://github.com/gomlang/gomlgo)。

<a id="dependency-direction"></a>

## 依赖方向

- `archive` 使用 `compress`，以及标准 I/O、校验和与字节序缓冲区。
- `image::png` 使用 `compress::zlib` 和标准 CRC32。`image` 使用 `color`。
- `request` 和 `web` 共用 URL 值、MIME 和文本分帧。`web` 还使用与传输无关的 `http` 辅助工具。`web::proxy` 可以使用 `request`，但 `request` 不得依赖 `web`。
- `template` 和 `markdown` 共用 `html`。上下文转义留在 `template` 中。
- `regexp` 使用 Unicode 和 UTF-8，但不采用词法分析器专用的匹配规则。
- `text` 可以使用 `unicode`。组装 Unicode 输出的代码不得依赖 `text`。
- `x509::pkix` 使用 `asn1`。它不实现 TLS，也不验证证书。
- HMAC 使用摘要算法。HKDF 和 PBKDF2 使用 HMAC。
- 嵌套的 `sql::sqlite` 包把原生 `sqlite` 后端适配到 `sql` 契约。除测试外，`sqlite` 不得依赖 `sql`。
- `object` 和 `dwarf` 使用字节 I/O 和随机访问 I/O 接口。

<a id="compatibility"></a>

## 兼容性

共享实现必须保留每个消费者的策略：

- 仅用于 HTTP 的请求 URL 契约与通用 URL 引用解析保持区别。
- 模板和 Markdown 转义各自保留引号和实体规则。
- 词法路径清理不是归档解压策略。
- HTML 实体转义不是内容净化。

纯 GoML 算法可以使用现有的分配、标量数学、I/O 和运行时边界。这些边界要保持显式。把算法移到新包中，并不会带来新的运行时、传输或密码学安全保证。

提取实现时，保留其公共入口，并同时测试现有调用方和一个独立的消费者。标准库改动还需要覆盖源码目录、依赖选择、导航和打包。编译器和驱动器源码只能在新 API 发布且 stage0 推进之后才能采用它，见[仓库指南（英文）](../AGENTS.md#bootstrap-and-language-evolution)。

标准库改动用[仓库检查](development.zh-CN.md)验证。生态模块用同级的生态验证仓库验证。发布流程见[发布指南](releasing.zh-CN.md)。
