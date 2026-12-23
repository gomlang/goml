<a id="compile-time-evaluation-architecture"></a>

# 编译期求值架构

[English](comptime.md) | [简体中文](comptime.zh-CN.md)

GoML 编译期求值是一个带类型的前端阶段：

```text
lexer → parser → CST → AST → HIR → TAST
                                      │
                                      ├─ capability validation
                                      ├─ CTIR lowering
dependency interfaces and CTIR ───────┤
                                      ├─ CTIR verification
                                      ├─ deterministic evaluation
                                      └─ value reification
                                                │
                                                ▼
                                      finalized TAST
                                                │
                           Core → Mono → Lift → ANF → Go
```

阶段边界有三项不变量：

- `#[comptime]` 函数体会在定义它的包中验证，即使当前没有调用点使用它。
- 每个导入的 CTIR 单元都被视为不可信数据，在进入依赖环境前必须验证。
- 最终 TAST 不含 `Comptime` 表达式。Core 降级再次检查此不变量，因此 Core 及后续所有 IR 均独立于 CTFE。

CTIR 是带类型、按树遍历的表示。名义类型的字段和枚举载荷类型在转换为 CTIR 类型之前，先通过共享的 TAST 参数替换遍历完成实例化。

CTIR 支持：

- 确定性值和局部状态
- 结构化控制流和模式匹配
- 对定长数组和内置范围的迭代
- 直接调用、间接调用和闭包
- 由求值器拥有的引用和向量
- 经过检查的动态分派
- 确定性的字符串和整数格式化内置函数
- `compile_error`

它没有运行时钩子、宿主 I/O、通道或并发。

闭包共享捕获的局部存储单元，但每次调用都会获得新的参数和局部存储单元。可变值和函数值只属于一次求值，不能逃逸到运行时常量中。

动态分派遵循以下规则：

- 动态构造需要一个具体的本地实现，且其方法标记为 `#[comptime]`。每次调用都会检查所选方法的签名。
- 动态方法表覆盖规范化后的每个对象约束。方法由声明它的 trait 和方法名共同标识，限定调用在整个求值过程中保留这一标识。
- trait 方法值降级为闭包，闭包体沿用普通调用的降级流程，因此能力验证和限定动态分派仍然有效。
- 编译期方法入口和静态目标选择包含完整的 trait 应用，因此不同的类型实参或常量实参绝不会共用同一个实现。

求值之前，验证器会检查局部槽位类型、调用签名、控制流目标、源码来源 ID、结构化值类型和目标兼容性。

CTIR 值类型采用有限的结构布局。递归名义类型布局（包括经过引用、向量或函数签名的递归）会产生可恢复的能力诊断。`Wrap[Wrap[i32]]` 等有限嵌套实例仍然受支持。类型降级按完整实例化类型检测环，并在递归解析或展开类型之前使用确定性的深度和访问节点数限制。

对于[带索引的枚举](language/types.zh-CN.md#indexed-enums-gadts)，降级时先将各变体的结果与具体枚举实例进行匹配，再展开载荷。编译器代入由结果确定的类型参数，按声明顺序给匹配的变体分配连续标签，并在 CTIR 类型名中保留索引。构造器和模式使用相同的标签映射。将求值结果转换成 TAST 常量时，编译器恢复原始声明中的标签。如果匹配的变体含有存在类型参数，其载荷类型无法确定，编译器会给出诊断。

求值受语义执行预算（fuel）、调用深度、临时节点数、临时内存和最终结果大小的限制。它从不使用挂钟时间截止期限，因此结果与机器速度无关。

只有在纯求值中才会对直接调用的结果做记忆化。创建闭包、引用或向量后，该次求值的剩余部分不再记忆化。

整数值存储符号性、位宽和原始位。CTIR 目标规格决定 `isize` 和 `usize` 的位宽，并参与语义哈希。

整数 `to_string` 降级为带类型的 `comptime.to_string.iN` 或 `comptime.to_string.uN` 内置函数，位宽为 8、16、32 或 64。验证器检查参数位宽和符号性；求值按目标整数语义格式化原始位，包括有符号最小值和无符号最大值。这并不意味着 CTFE 可以调用任意 trait。

接口产物导出公共 comptime 入口，以及私有 comptime 辅助函数和常量的可达闭包。公共常量携带规范值。源码来源是调试元数据，使用包相对路径，不参与 CTIR 语义哈希。[调用方位置](language/metaprogramming.zh-CN.md#caller-locations)是普通值，因此会参与。函数体、局部槽位类型、目标语义、公共值和引用的依赖接口哈希会参与。产物解码器检查格式和语义哈希，随后依赖加载使用完整的导入模块集合运行 CTIR 验证器。

索引降级根据检查后的接收者类型选择操作：定长数组使用 CTIR 索引，向量使用求值器缓冲区读取。接收者和索引的求值顺序保持不变，各操作保留其边界检查。

CTIR 块结果类型会考虑无法正常结束的语句，即使块没有尾表达式或尾表达式不可达。降级会求值发散的 `let` 初始化器，而不生成不可达的模式绑定。求值会在改变局部单元之前传递来自绑定初始化器和赋值值的 `return`、`break` 与 `continue`。能力检查和 CTIR 验证仍会访问不可达操作，并验证其类型和槽位。

CTFE 失败是可恢复的编译器诊断，指出失败的源码来源、发起请求的 comptime 位置和编译期调用栈。求值失败或资源耗尽绝不会终止编译器进程。

<a id="programmable-derive-phase"></a>

## 可编程 derive 阶段

可编程 derive 复用已验证的 CTIR，但在消费者侧更早的阶段运行：

```text
dependency interface → verify derive CTIR ──────────────┐
                                                        │
source → parser → CST → AST → resolve derive entry → evaluate handler
                                                        │
                                                        ▼
                                                generated AST items
                                                        │
                                                        ▼
                                          HIR → TAST → ordinary CTFE
```

处理函数在其定义包编译时已完成类型检查并降级到 CTIR。消费包从不执行无类型源码或宿主代码。求值接收不透明的 `DeriveInput` 句柄，必须返回不透明的 `DeriveOutput` 句柄。编译器内置函数通过不透明的 `MetaAttribute`、`MetaSpan` 和 `MetaType` 句柄暴露结构化属性、源码位置和类型形状。表达式、模式、分支、块、方法和声明构建器构造结构化输出项。结果不能包含任意 token 或声明，随后进入正常的 HIR 降级、名称解析、一致性检查、类型检查、单态化和代码生成流程。

公共 `#[comptime_derive]` 入口及私有 derive 辅助函数的可达闭包属于接口 CTIR 语义部分。因此 derive 函数体变化会改变接口哈希。derive 入口不是运行时导出项。接口解码器在求值前验证元类型、内置函数签名、直接调用目标、ID 和语义哈希。

定义处构建器将未限定的 trait、类型和函数名限定到处理函数所在包。显式调用处构建器将名称保留在目标包作用域中。生成的局部绑定使用处理函数选择的名称；`derive_fresh_name` 提供无冲突的编译器名称。生成节点最初使用发起请求的 derive 属性作为诊断来源。`MetaSpan` 句柄选择字段类型和属性参数的范围；`derive_set_span` 改变后续构建器的来源，`derive_error_span`、`derive_error_at` 和 `derive_error_at_argument` 选择精确诊断位置。

derive 求值使用普通的执行预算、深度、值节点数和临时内存限制，此外最多允许 100,000 次元数据或语法构建器操作。derive 调用不进行记忆化，因为其不透明 arena 句柄只在本次求值内有效。

查询层按源文件保留格式化后的展开 AST。`gomlc run-single --dump-expanded-ast` 和 LSP 的 `goml/expandedDerive` 请求暴露相同的展开边界，不绕过正常的 derive 求值或诊断。

单文件编译根据文件中的导入选择标准库接口。解析 derive 时，编译器使用这些接口中的编译期模块和重导出信息，检查导入时也会使用这些编译期模块。因此，即使包没有导出同名的运行时项，文件仍可以导入 [`visit::Visitor`](stdlib.zh-CN.md#tree-visitors) 等派生项。

derive 输出以一个 trait 实现或一个固有实现开始。`derive_output_inherent(input)` 保留目标的泛型参数和标识。有两个构建器可以添加固有方法：

- `derive_output_add_method` 添加私有方法。
- `derive_output_add_public_method` 添加公共方法。在 trait 实现上使用它会产生诊断。

两种方法都要经过常规的可见性和类型检查。输出还可以：

- 添加关联类型和常量
- 设置 trait 实参和等式谓词
- 合并更多 impl
- 生成私有辅助函数、结构体和类型别名

所有这些声明都经过正常的名称解析和类型检查。

同包处理函数在展开前准备。受限 AST 遍历保留声明和编译期函数，移除 derive 请求和运行时函数体，并构建经过验证的本地 CTIR。最终遍历使用这些本地处理函数展开原始 AST，并检查完整包。本地处理函数不能依赖其自身展开尚未生成的声明。私有命名处理函数保持私有；导入的 derive 仍要求公共入口。项目编译、单文件编译和查询分析共用相同的准备过程。

结构化属性访问对括号平衡的参数列表进行 token 化，保留字面量种类、名称、嵌套类型和表达式语法。原始字符串使用普通解析器解码。类型和表达式访问器在派生文件作用域中恰好解析一个值。原始属性文本仍可访问。生成的闭包使用带类型的参数列表；`meta_expr_type_member` 携带所属类型和成员的类型实参，不解析调用方的同名类型。

内置 `ToString` derive 在 GoML derive 处理函数中实现[枚举变体模板](language/metaprogramming.zh-CN.md#attributes-and-derive)。它通过结构化属性访问读取 `#[to_string("...")]`，在占位符的源码范围验证它们，并为引用的字段使用新局部变量构造普通 match 分支。只有模板使用的字段会贡献 `ToString` 约束；无模板变体保留默认格式及其字段约束。编译器提供元数据和语法构建器，而不自行解释模板语法。
