<a id="generate-a-model-with-a-host-tool"></a>

# Generate a model with a host tool

[English](README.md) | [简体中文](README.zh-CN.md)

Run these commands from this directory.

```sh
goml build --list
goml build demo
goml build demo
goml build demo -Dupper=true
```

The [build script](build.goml) compiles a [host tool](tools/codegen/main.goml) that reads `name.txt` and writes the only source file for `catalog::models`. After generation, the driver discovers `catalog::labels` from that file's imports and builds the [application](cmd/app/main.goml).

The first `demo` prints `Item tea`. The second reuses the generated file. Changing the option regenerates the model and prints `Item TEA`. Omit `demo` to build the application without running it.
