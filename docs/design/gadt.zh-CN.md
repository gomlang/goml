<a id="generalized-algebraic-data-types-for-goml"></a>

# 为 GoML 引入广义代数数据类型

[English](gadt.md) | [简体中文](gadt.zh-CN.md)

**设计与实现说明。** 已支持的语法和限制见[带索引的枚举](../language/types.zh-CN.md#indexed-enums-gadts)。变体还可以[隐藏载荷类型并提供 trait 约束](../language/types.zh-CN.md#variant-bounds-and-existential-types)。

广义代数数据类型（GADT）允许每个变体指定它能构造哪些枚举实例。受变体结果约束的类型实参称为*索引*。例如，`Expr[i32]` 的索引是 `i32`。构造时检查约束，模式匹配成功后可以在成功路径上使用相应的类型等式。

<a id="a-typed-evaluator"></a>

## 带类型的求值器

普通声明 `enum Expr[T] { Int(i32), Flag(bool) }` 允许写出 `let e: Expr[bool] = Int(1);`。两个变体的载荷都没有约束 `T`。因此，返回 `T` 的函数也无法证明自己可以在 `Int` 分支返回整数。给构造器显式标注结果类型就能同时解决这两个问题。

```goml
enum Expr[T] {
    Int(i32) -> Expr[i32],
    Flag(bool) -> Expr[bool],
    Add(Expr[i32], Expr[i32]) -> Expr[i32],
    Pair[A, B](Expr[A], Expr[B]) -> Expr[(A, B)],
    Choose {
        cond: Expr[bool],
        yes: Expr[T],
        no: Expr[T],
    },
}

fn eval[T](expr: Expr[T]) -> T {
    match expr {
        Int(n) => n,
        Flag(b) => b,
        Add(l, r) => eval(l) + eval(r),
        Pair(l, r) => (eval(l), eval(r)),
        Choose { cond, yes, no } => if eval(cond) {
            eval(yes)
        } else {
            eval(no)
        },
    }
}

fn main() -> () {
    let expr: Expr[(i32, bool)] = Pair(
        Choose { cond: Flag(true), yes: Add(Int(40), Int(2)), no: Int(0) },
        Flag(false),
    );
    let value = eval(expr);
    println(value.0);
    println(value.1);
}
```

预期依次输出 `42` 和 `false`。在 `Add` 分支中，两次调用都返回 `i32`，而该分支能证明 `T = i32`。在 `Pair` 分支中，两次调用可以返回不同的类型。由于 `T = (A, B)`，组成的元组恰好符合所需类型。`Choose` 适用于任意 `T`，不引入新等式。每次递归调用都能使用 `eval` 声明的泛型签名。

<a id="variant-signatures"></a>

## 变体签名

在[现有文法](../language/grammar.zh-CN.md)中只扩展 `variant`，保留属性、字段、逗号和尾随逗号的现有规则。

```text
variant         = attribute* upper_ident
                  (variant_params variant_payload? "->" type
                  | variant_payload? ("->" type)?)
variant_payload = "(" type_list? ")" | "{" variant_fields? "}"
variant_params  = "[" variant_param ("," variant_param)* ","? "]"
variant_param   = upper_ident (":" trait_set)?
```

| 形式 | 作用域和结果 |
| --- | --- |
| `Choose { ... }` | 枚举参数在作用域内。隐式结果为 `Expr[T]`。 |
| `Int(i32) -> Expr[i32]` | 签名引用声明处可见的名称，自身没有类型参数。 |
| `Pair[A, B](Expr[A], Expr[B]) -> Expr[(A, B)]` | `A` 和 `B` 是新引入的参数，作用域仅包含该变体的字段和结果。 |
| `Refl[X] -> Same[X, X]` | 无载荷变体可以在两个索引之间建立关系，无需存储数据。 |

显式签名的所有类型参数都写在变体名之后。枚举头声明类型族的参数个数。头部参数在显式签名中不可见，同名参数需要独立绑定。因此 `Wrap(T) -> Expr[i32]` 中的 `T` 未绑定，而 `Wrap[X](X) -> Expr[i32]` 把 `X` 隐藏在载荷中。带有变体参数列表时必须显式写出结果。普通枚举的含义保持不变，包括带常量参数的枚举。

只要有一个变体显式声明结果，就称该枚举为带索引的枚举。显式签名要求枚举或变体至少有一个类型参数，不支持常量参数。结果必须直接指向正在声明的枚举，实参数量必须完整，且按规范身份识别所属枚举。此处不能用别名替代最外层枚举名，也不接受其他枚举或 `Self`。结果内部的索引遵循以下规则。

- 展开透明类型别名后，允许使用变体参数、标量类型、单元类型、元组，以及由允许的索引实例化的 GoML 名义结构体和枚举。比较名义类型时纳入所有实参，包括不影响 Go 布局的幻影参数。
- 每个变体参数都必须能从展开后的结果中确定，或出现在展开后的载荷中。结果中没有出现的参数是存在类型参数。重复出现的参数必须一致。忽略某个实参的别名无法用来确定该实参。首版索引文法不包含关联类型投影、不透明类型、`dyn`、函数类型和常量表达式。
- 这些限制针对**声明中的结果模板**。单独出现的参数仍可实例化为任意合法的值类型。在变体自己的参数作用域内，照常检查字段类型及其良构性要求。

显式结果直接展示构造器的调用类型，也允许 `Pair` 为一个索引引入两个参数。仅表达 `Int` 时，给变体添加 `where T = i32` 也可行，但 `Pair` 仍然需要新的参数和反向求解规则。因此只提供一种写法，内部复用 `where` 的等式处理机制。

<a id="construction-and-matching"></a>

## 构造与匹配

```goml
enum Same[A, B] {
    Refl[X] -> Same[X, X],
}

fn transport[A, B](proof: Same[A, B], value: A) -> B {
    match proof {
        Refl => value,
    }
}

fn impossible(proof: Same[i32, bool]) -> never {
    match proof {}
}
```

`transport` 无需内置的强制转换。唯一可以成功的模式证明了 `A = B`。`Refl` 的任何实例都无法产生 `Same[i32, bool]`。索引比较要求类型严格相等。即使不返回的表达式可以出现在需要 `bool` 的位置，也不能由此推导出 `never` 等于 `bool`。

<a id="construction-must-prove-the-result"></a>

### 构造时必须证明结果类型成立

沿用局部名称、限定路径、别名和上下文变体的解析优先级。每次使用所选签名时都用新的推断变量将其实例化。用显式所有者实参和预期类型约束结果，检查载荷，再求解剩余约束。泛型调用方必须根据当前已有的假设证明所需的等式。构造操作不能添加假设。

| 表达式 | 判定 |
| --- | --- |
| `let x = Expr::Int(1);` | 直接推断出 `Expr[i32]`。 |
| `let f: (i32) -> Expr[i32] = Int;` | 将元组式构造器作为函数值检查。 |
| `let p: Same[i32, i32] = Refl;` | 两个索引都确定 `X = i32`。 |
| 没有后续上下文的 `let p = Same::Refl;` | `X` 仍未知，提示标注结果类型。 |
| `Expr::[bool]::Int(1)` 或 `let x: Expr[bool] = Int(1);` | 在 `Int` 处报告结果索引冲突。 |
| `fn fake[T]() -> Expr[T] { Int(1) }` | 拒绝。`T` 由调用方选择。 |

显式实参仍属于枚举。`Expr::[(i32, bool)]::Pair` 指定完整的结果索引。`Expr::Pair::[i32, bool]` 仍然非法。具名字段继续使用预期类型。构造器值沿用[局部绑定的单态规则](../language/basics.zh-CN.md#no-let-polymorphism)。

<a id="a-successful-pattern-supplies-local-equalities"></a>

### 模式匹配成功后提供局部等式

设被匹配值的类型为 `E[S]`，构造器为 `K[X](P) -> E[R]`，其中 `S`、`X`、`P` 和 `R` 均表示列表。对每个候选模式独立执行以下检查。

1. 在应用会细化类型的模式前确定被匹配值的类型。先求解普通推断约束。如果索引仍含有未解的推断变量，提示标注被匹配值的类型。声明的类型参数 `T` 已经具有明确身份，可以细化。
2. 为 `X` 中的参数分配新的身份。在外层等式下比较 `S` 和 `R`。分解相同形状的元组和同一名义类型的应用，统一重复变量，并检查类型是否包含自身。已知不同的固定类型构造器相等，或有限类型等于其自身的真子结构，都会产生矛盾。禁止反推投影或算术运算的输入。
3. 代入已经确定的参数，将其余参数视为新的、不能任意赋值的局部类型。用 `Pair` 匹配 `Expr[T]` 时保留 `T = (A, B)`，匹配 `Expr[(i32, bool)]` 时直接代入 `A = i32` 和 `B = bool`。在累积的等式下检查嵌套模式，再检查守卫和分支体。整个模式验证通过后才能对外提供绑定。
4. 利用这些等式，按每条成功路径对应的外层目标类型检查退出值。分支能证明结果类型等于 `T` 时，就能以 `T` 离开分支。局部类型身份不能通过结果、捕获变量在外层的类型、可变写入、推断出的约束或待决约束逸出。匹配失败或控制流合并时恢复进入前的假设。

如果没有预期结果类型，就独立推断各个细化类型的分支，在父作用域合并规范化后的结果。忽略不返回的分支。结果类型不能包含新引入的局部参数。如果分支返回的不同类型只能通过索引关联，就需要提供预期类型，例如 `let result: T = match expr { ... };`。交换互不影响的分支顺序必须保持检查结果一致。

例如，在 `eval` 中写 `Flag(b) => 0` 会报错，因为该分支预期返回 `bool`。写成 `Pair(l, r) => eval(l)` 也会报错，左侧分量的类型是 `A`，不能以 `T = (A, B)` 的类型离开分支。执行完 `if let Int(n) = expr { ... }` 后，另一个 `value: T` 的类型仍为 `T`。尤其不能在分支内将外层尚未确定类型的可变变量永久定为 `i32`。

<a id="scope-by-control-flow"></a>

### 控制流中的作用域

| 位置 | 等式有效的范围 |
| --- | --- |
| `match` 和接收后的 `match` | 嵌套子模式、守卫和该分支体。守卫失败时回到进入前的上下文。 |
| `if let` 和 `while let` | 同一条件链的后续条件和成功分支。下一次迭代使用外层上下文。 |
| 不可反驳的 `let`、`let ... else` | 成功后剩余的词法作用域。必须退出的 `else` 使用原上下文。 |
| `for` | 通过通常的不可反驳性检查后，在当前迭代的循环体内生效。 |
| `name @ pattern` | 整体值保留原类型，可以结合局部等式使用。 |
| 或模式 | 独立检查各候选。要求绑定和可变性一致、细化等价，且对局部类型变量重命名后绑定类型相同。否则提示拆成独立分支。 |

通配符不提供否定的类型信息。嵌套闭包可以在内部使用分支事实，对外暴露的类型必须能在外层作用域中表达。按实际的外层目标检查 `return`、`break` 和 `?`。泛型函数中所有可能执行的分支都照常检查效应，即使某些特化实例会跳过其中一部分。

<a id="exhaustiveness-and-unreachable-patterns"></a>

## 穷尽性与不可达模式

```goml
enum Tag[T] {
    Number -> Tag[i32],
    Bit -> Tag[bool],
}

fn compare_tags[T](x: Tag[T], y: Tag[T]) -> bool {
    match (x, y) {
        (Number, Number) => true,
        (Bit, Bit) => false,
    }
}
```

只有两个对角组合可能出现。第一列选择 `Number` 后，第二列就获得了 `T = i32`。如果独立检查每一列，就会误报缺少 `(Number, Bit)`。如果索引相互独立，分别为 `Tag[A]` 和 `Tag[B]`，则四种组合都有可能。

对每个构造器，在当前路径的等式下比较其结果与当前列的类型。类型检查、模式是否能覆盖新值的判定、缺失模式示例、不可反驳性和空匹配都使用同一关系。

| 结果 | 处理方式 |
| --- | --- |
| 一致，得到等式 | 在扩展后的等式下特化载荷和所有剩余列，保留已有的不可构造载荷检查。 |
| 矛盾 | 从候选集合排除此构造器。显式写出矛盾模式属于类型错误，例如用 `Bit` 匹配 `Tag[i32]`。 |
| 未知 | 穷尽性分析仍视为可能。仅引入已证明的等式。如果无法继续检查，提示补充类型标注或后备分支。 |

重复出现的可行模式仍触发不可达分支警告。守卫遵循[现有覆盖规则](../language/basics.zh-CN.md#match)。缺失模式示例必须满足整条路径的条件。搜索预算耗尽时，提示添加后备分支，避免将未经证明的示例当作反例。

缓存键同时包含规范化的类型和相关等式，并统一局部参数的命名。在 [match_analysis.goml](../../gomlc/checker/match_analysis.goml) 中，`coverage_inhabitation_type` 可以把有值的实参抽象为 `()`。对于带索引的类型族，以及可构造性取决于该类型族的类型，禁用这一简化。虽然 `i32` 和 `string` 都有值，`Tag[i32]` 和 `Tag[string]` 的可构造性却不同。保留有界递归搜索和现有普通枚举测试。

<a id="compiler-design"></a>

## 编译器设计

<a id="checking-and-interfaces"></a>

### 类型检查与接口

- 在[解析器](../../gomlc/parser/file.goml)的 `variant_with_marker`、CST、AST、格式化器和 HIR 中支持可选的局部参数、结果和源码区间。HIR 解析声明身份和参数作用域。检查器继续负责根据上下文选择构造器。
- 在 [`EnumVariantInfo`](../../gomlc/tast/metadata.goml)、`EnumVariantDef` 和 Core 元数据中，除字段外再保存一个可选签名，包含局部参数、trait 约束和结果实参。省略时代表现有的统一结果形式。按身份规范化参数，避免导入的 `T` 捕获调用方的 `T`。
- [构造器解析](../../gomlc/checker/resolve.goml)对无载荷、元组式、具名变体和构造器值统一实例化签名。在 [check.goml](../../gomlc/checker/check.goml) 中将模式检查与普通表达式的合一分开。`check_match_expr` 为每个细化类型的分支创建子上下文，独立保存局部 `TypePredicate::Equality` 假设、规范化缓存和延迟求解任务。
- 细化时冻结外层推断变量。[`InferenceSnapshot`](../../gomlc/checker/inference.goml) 仅记录变量绑定。局部方法、投影、数值和 trait 约束应在离开作用域前求解，或随任务保留确切的作用域。向父上下文提交诊断、带类型的节点、效应和查询事实，禁止提交分支的局部替换。悬停显示细化后的局部类型，导航仍指向原声明。
- 在 TAST 和 Core 中给模式成功边记录等式证据。验证器依据声明的结果检查证据来源、作用域和每个退出值的类型。最终重建覆盖分析上下文时必须保留签名。共享的类型数据和替换逻辑放在 `tast/`，求解器放在 `checker/`，下游各阶段不导入检查器。
- 在[依赖环境](../../gomlc/compiler/artifact_environment.goml)、私有布局、[产物编解码](../../gomlc/artifact/)和 [API 快照](../../gomlc/api/snapshot.goml)之间传递签名，确保往返后信息完整。可见性检查和 API 差异比较都要包含结果类型和变体约束。元数据无效或过期时返回可恢复的诊断。保留完整的本地定义以供代码生成。

<a id="specialization-and-representation"></a>

### 特化与运行时表示

[模式编译器](../../gomlc/core/pattern.goml)对带索引的模式使用[有序模式降级](../../gomlc/core/ordered_pattern.goml)，将细化后的类型保留在成功边上。被匹配表达式只求值一次，守卫失败路径保持在假设作用域之外。即使模式没有绑定值，也要将带守卫的分支体保留在相应的构造器测试之下。共享的后继代码只能使用所有入边都成立的事实。

在 [`specialize_match`](../../gomlc/mono/specialize.goml) 中，先将具体所有者类型与各个结果模板匹配，**再**特化模式、投影、守卫、分支体或被调用函数。删除矛盾的边，代入恢复出的参数，验证剩余等式两侧归约为相同的类型。如果对同一个值的连续测试已经排除了所有剩余变体，就跳过后备分支的特化。保留后备分支顺序和效应。具体实例仍有未解约束时报告编译诊断。在 Lift 前擦除证据。类型细化无需运行时类型测试、类型字典或强制转换。

在[发现类型依赖和生成具体类型](../../gomlc/mono/lower.goml)时使用相同的具体变体集合。已排除的字段不能触发递归实例入队。泛型元数据保留源码中的变体序号。每个具体实例按声明顺序生成一份连续的布局，构造器、模式、字段投影和常量都使用同一份序号映射。[Go 布局规划](../../gomlc/go_types/enum_plan.goml)按位置给变体编号。[Map 键检查](../../gomlc/checker/go_map_layout.goml)必须看到同样的布局。候选集合为空时使用已有的空枚举表示。

| 具体所有者类型 | 按物理顺序列出的源码序号与变体 | `eval` 所需的调用 |
| --- | --- | --- |
| `Expr[i32]` | `0 Int`、`2 Add`、`4 Choose` | `eval::[i32]`、`eval::[bool]` |
| `Expr[bool]` | `1 Flag`、`4 Choose` | `eval::[bool]` |
| `Expr[(i32, bool)]` | `3 Pair`、`4 Choose` | `eval::[i32]`、`eval::[bool]`、`eval::[(i32, bool)]` |

例如，`Choose` 在 `Expr[i32]` 中的物理序号为 2，在 `Expr[bool]` 中为 1。复用已有的递归实例，保留对无界特化增长的诊断。表中列出的是索引允许的构造器。覆盖分析还可以进一步排除无法构造的载荷，布局保持不变。

<a id="initial-boundaries"></a>

<a id="existential-specialization-and-limits"></a>

### 存在类型的特化与限制

构造 `Pack[X: ToString](X) -> AnyPrintable` 时，必须证明推断出的实参类型实现了 `ToString`。解包时，成功路径获得一个带有该约束的新抽象类型。两次解包可能得到不同类型，不能互换各自的实参。

TAST 和 Core 在每个构造器上携带隐藏类型实参。单态化时，按具体枚举实例和变体收集可达构造器用到的不同组合。发现新组合后重新处理使用它们的函数，直到集合稳定。为每个组合分配一个物理变体，把具体类型代入分支，并为分支中的局部变量生成独立的名称。每个具体枚举实例的每个源码变体最多允许 4,096 种组合。每轮处理一个函数时，最多展开 4,096 个受追踪的分支。重新处理超过 256 轮或超过编译器的类型大小限制时，编译器会停止并报告错误。

如果被匹配值为局部变量或其元组投影，且标签检查只有一种可能的结果，编译器就可以省略这次检查。最初计算该值的表达式及其副作用仍会保留。

编译期求值使用与具体索引相容的变体，在还原值时保留源码中的声明序号，并拒绝可达的存在类型载荷。检查 prelude 派生生成的分支时可以使用分支内的局部假设。自定义派生处理函数仍要求所有变体使用隐式结果。不支持常量索引，也不能在字段中直接存储局部参数的关联类型投影。

`?` 根据结构识别 `Option` 和 `Result` 时排除带索引的枚举。[Go 导出边界](../ffi/bind-go.zh-CN.md)保持不变。拒绝可能暴露无效零值的操作，包括经由泛型包装的操作，例如直接读取值类型为 `Same[i32, bool]` 的原始 Map 中不存在的键。显式外部签名沿用现有的信任约定。

<a id="delivery-and-acceptance"></a>

## 实施与验收

1. 一起实现语法、格式化、声明验证和元数据往返。在类型检查和代码生成一致前，对暂未支持的用法给出可恢复的诊断。功能发布前保持当前语言参考不变。
2. 实现构造、带作用域的模式检查和覆盖分析，再让降级、特化和布局处理等式证据。以下场景端到端通过后启用功能。
3. 发布时同步更新中英文类型、模式、文法、语法对照和工具文档。自托管生产代码使用固定的 stage0 能接受的语法。发布并推进 stage0 之前，只有测试和夹具可使用新语法。修改编解码格式后重建编译器 world。每个干净的自举阶段必须读取本阶段生成的产物。

| 测试位置 | 验收条件 |
| --- | --- |
| `gomlc/checker/` | 接受 `eval`、`transport`、`impossible` 和两种分支顺序的 `compare_tags`。拒绝错误的所有者、参数个数、被擦除的参数、`fake`、无效载荷、矛盾模式和局部类型逸出。 |
| `gomlc/checker/` | 覆盖守卫、let 链、或模式、外层可变变量、延迟解析的方法和闭包。检查独立索引、递归载荷，以及以两种顺序预热缓存后的结果。 |
| `gomlc/testdata/pipeline/` | 运行求值器并检查 Core、Mono 和 Go。验证标签连续、单次求值、守卫失败后继续匹配，以及不生成不可能执行的调用。测试仅出现在被排除变体中的递归增长依赖。 |
| `gomlc/testdata/module/` 和 `module_diagnostics/` | 通过别名导入带索引的枚举。比较源码与缓存的结果。测试私有索引泄漏、模块可见性、签名变化和无效缓存。 |
| `gomlc/testdata/formatter/` 和 `gomlc/query/` | 对各种字段形式做往返测试，保留旧枚举的输出，检查构造器导航与分支悬停类型。 |

实施时格式化受影响的模块，只使用 `just update-golden` 重新生成快照并审查差异。涉及自举和产物变更时，在 Linux amd64 上运行 `just verify-golden`、`just check-package-boundaries`、`python3 tools/check-docs.py` 和 `just ci`。
