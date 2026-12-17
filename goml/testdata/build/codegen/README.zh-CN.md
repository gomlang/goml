<a id="generate-a-model-with-a-host-tool"></a>

# 用宿主工具生成模型

[English](README.md) | [简体中文](README.zh-CN.md)

在此目录运行以下命令。

```sh
goml build --list
goml build demo
goml build demo
goml build demo -Dupper=true
```

[构建脚本](build.goml)先编译 [宿主工具](tools/codegen/main.goml)，再让它读取 `name.txt` 并写出 `catalog::models` 的唯一源文件。文件生成后，驱动器从它的导入发现 `catalog::labels`，接着编译[应用](cmd/app/main.goml)。

第一次运行 `demo` 输出 `Item tea`。第二次复用生成文件。最后一次改变选项，重新生成并输出 `Item TEA`。省略 `demo` 只构建应用。
