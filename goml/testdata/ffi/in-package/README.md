# Choosing a route inside a Go package

[English](README.md) | [简体中文](README.zh-CN.md)

The Go package in [algorithm.go](algorithm.go) keeps its private `route` type and `usable` method. [bridge.goml](_goml/bridge.goml) reads the `cost` field and returns the first usable route with the lowest cost. It receives a read-only slice of pointers and returns the original pointer, or nil when no route qualifies.

With Go 1.26 and GoML on `PATH`, run these commands in this directory.

```sh
go generate .
go test .
```

For a local build, run the following from the GoML repository root to keep generated files in a temporary copy.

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

The Go directive runs `goml export-go --in-package _goml`. The [manifest](_goml/goml.toml) selects the parent directory, import path `example.com/router` and package name `routing`. The driver validates both outputs with Go before publishing them.

* `optimized.go` supplies `goMLChoose` for production.
* `optimized_test.go` supplies `goMLCheck`. It reuses `choose` and calls `costForTest`, which is available only in [algorithm_test.go](algorithm_test.go).
* `goml_exports.json` records both file digests. Editing either generated file prevents regeneration until the original is restored.

A project can commit all three generated files together so developers can build and test with Go alone. Regenerate them after changing the bindings or GoML implementation.
