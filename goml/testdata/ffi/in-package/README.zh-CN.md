<a id="choosing-a-route-inside-a-go-package"></a>

# 在 Go 包内选择路由

[English](README.md) | [简体中文](README.zh-CN.md)

[algorithm.go](algorithm.go) 所在的 Go 包保留了私有类型 `route` 和方法 `usable`。[bridge.goml](_goml/bridge.goml) 读取 `cost` 字段，返回代价最低的可用路由，代价相同时取第一个。它接收指针的只读切片并返回原始指针。没有符合条件的路由时返回 nil。

如果 `PATH` 中已有 Go 1.26 和 GoML，请在本目录执行以下命令。

```sh
go generate .
go test .
```

使用本地构建的工具链时，可以从 GoML 仓库根目录运行以下命令，将生成的文件放在临时副本中。

```sh
just make
export PATH="$PWD/stage2/bin:$PATH"
mkdir -p _artifact
work=$(mktemp -d "$PWD/_artifact/router.XXXXXX")
cp -R goml/testdata/ffi/in-package/. "$work/"
cd "$work"
go generate .
go test .
```

Go 生成指令执行 `goml export-go --in-package _goml`。[清单](_goml/goml.toml) 指定父目录、导入路径 `example.com/router` 和包名 `routing`。驱动程序会在发布两个输出文件前用 Go 验证它们。

* `optimized.go` 为生产代码提供 `goMLChoose`。
* `optimized_test.go` 提供 `goMLCheck`。它复用 `choose` 并调用仅在 [algorithm_test.go](algorithm_test.go) 中定义的 `costForTest`。
* `goml_exports.json` 记录两个文件的摘要。修改任一生成文件后，需要恢复原文件才能重新生成。

项目可以将这三个生成文件一起提交，其他开发者只需 Go 即可构建和测试。修改绑定或 GoML 实现后请重新生成这些文件。
