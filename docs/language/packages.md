<a id="modules-packages-and-visibility"></a>

# Modules, packages, and visibility

[English](packages.md) | [简体中文](packages.zh-CN.md)

[GoML language guide](../goml.md)

This page covers how source code names packages, imports them and controls visibility. Module manifests, workspaces, dependency resolution and build layout are covered in [project tools](../tooling.md).

Three levels organize GoML code:

- A **module** is the unit declared by a `goml.toml` manifest. Its `[module].path`, such as `alice::myapp`, is its canonical identity.
- A **package** is one directory of `.goml` files inside a module.
- A **file** has its own imports. Imports are never shared between files.

On this page: [Modules, packages and imports](#modules-packages-and-imports).

<a id="modules-packages-and-imports"></a>

## Modules, packages and imports

These rules apply to all GoML code, including code placed into an existing Go package by [in-package generation](../ffi/bind-go.md#in-package-go). In that case the Go import path decides which private Go members are available, but GoML visibility still follows the canonical GoML package and module boundaries.

<a id="directory-packages"></a>

### Directory packages

Each directory containing a `.goml` file is a package. All source files in the same directory must declare the same package name:

```goml
package utils;
```

The canonical identity of a package is the module path plus the relative directory path. The package declaration name determines the local name when imported without aliases, but not the global identity of the package. The canonical identity of the root package is the module path.

A typical project could be:

```text
goml.toml
main.goml
utils/utils.goml
```

`utils/utils.goml`:

```goml
package utils;

pub fn message() -> string {
    "hello"
}
```

`main.goml`:

```goml
package main;

use alice::myapp::utils;

fn main() -> () {
    println(utils::message())
}
```

An executable entrypoint must satisfy its own declared `where` predicates using the available implementations. The compiler does not assume these predicates merely because they appear on `main`; ordinary functions still require callers to prove their predicates.

<a id="use"></a>

### `use`

`use` is a file-level declaration and must be placed after `package` and before any top-level items. Imports are not shared between different files.

Imports are not transitive: package A imports package B, which does not allow files using A to automatically see B. Each file must directly import each package it references.

Use `use alice::http::client;` to import the package under its declared name. To give it a different name in this file, write the import with an alias:

```goml
use alice::http::client as http_client;
```

The contextual `module` path head denotes the canonical path declared by the current project's `[module].path`. It may be used from any package in that module, including modules whose canonical path contains multiple segments:

```goml
use module::http::client;
use module::rendering::api::{Canvas, Render};
pub use module::model::{Request};
```

For a module declared as `alice::myapp`, these paths resolve to `alice::myapp::http::client`, `alice::myapp::rendering::api`, and `alice::myapp::model::Request`. The marker applies only at the start of a `use` path followed by `::`; dependency paths and aliases named `module` elsewhere retain their ordinary meaning. External dependencies continue to use canonical paths such as `alice::http::client`.

After importing the package, access its public items through local aliases:

```goml
let request = http_client::new_request();
```

Braced imports bring selected public top-level items directly into the current file. Functions, constants, structs, enums, type aliases, and traits can be imported, and each item may be renamed independently:

```goml
use alice::rendering::api::{Canvas, Color as Paint, Render, render_to_string};

fn describe(canvas: Canvas) -> string {
    render_to_string(canvas)
}
```

The path before the braces can use the local name of an imported package. For example, if the directory `storage` declares `package api;`, a file containing `use module::storage;` can import a function with `use api::{answer};`. If `api` also names the module root, use `use module::storage as backend;` and `use backend::{answer};` to select the child package unambiguously. Imported names stay local to the file, and the normal top-level visibility rules apply. These import forms are not supported:

- nested braced imports
- `self`
- glob imports with `*`
- enum-variant imports
- subpackage aggregation

The following special form also adds a trait from an already loaded package to the method calling scope:

```goml
use alice::rendering::api;
use api::Render;
```

Importing `Render` in a braced list also adds it to the method scope. Both forms allow `T: Render`, `Render::render(value)`, and `value.render()` in that file. Even if the trait is not added to the method scope, you can still write a qualified call to `api::Render::render(value)`.

`pub use` re-exports a named package or public item from the current package without changing its identity:

```goml
pub use alice::http::client;
pub use client::{Client, Request, Response};
pub use client::Request as HttpRequest;
```

Downstream code can use `facade::HttpRequest`, import it directly, or bring a re-exported trait into method scope. The compiler resolves every such path back to the original declaration, so constructors, trait implementations, methods, constants, and functions behave exactly as they do at the original path. Re-exported package namespaces also remain usable, for example `facade::client::Request`. Re-export names in one package must be unique. Glob re-exports remain unsupported.

The following path models are not supported:

```text
mod child;
crate::x
self::x
super::x
::rooted::x
```

<a id="visibility"></a>

### Visibility

GoML has three visibility levels:

| Modifier | Visible from |
| --- | --- |
| none | the same package only (the default) |
| `pub(module)` | every package in the same module |
| `pub` | every package, including other modules |

Struct fields and inherent impl methods are also private by default. They need their own modifier to be used from another package:

```goml
pub struct Point {
    pub x: i32,
    pub y: i32,
}

pub fn origin() -> Point {
    Point { x: 0, y: 0 }
}

impl Point {
    pub fn sum(self) -> i32 {
        self.x + self.y
    }
}
```

All files in the same package can use private top-level items. Trait impl methods inherit the trait contract and cannot declare either `pub` or `pub(module)`.

Public APIs may require a private trait bound. Dependencies retain the trait and implementation information needed to verify those requirements and specialize the public API, while the private trait and its methods remain inaccessible to consumers.

```goml
pub(module) struct DeviceState {
    pub(module) cycles: u64,
}

pub(module) fn restore_clock(state: DeviceState) -> u64 {
    state.cycles
}
```

The compiler [infers an empty effect set](effects.md#syntax-and-defaults) for `restore_clock`. Other packages in the same module can call it from a function declared with `-> {} u64`.

Module membership follows the canonical module identity from `goml.toml`, not a shared workspace or a common path prefix. Workspace members, path dependencies, replacements, and registry dependencies do not gain access to another module's internal items. Fields, newtype fields, inherent methods, and top-level declarations use the same three visibility levels.

`pub(module) use` can expose an imported item to sibling packages without exposing it externally. A `pub use` cannot promote a module-internal declaration to public visibility. Public signatures must not expose module-internal types; use a public type or reduce the signature's visibility. Public documentation hides module-internal declarations; documentation requested with private items includes them.

Module-internal visibility is available to production code, not only tests. To verify the external public API, place consumer tests in a separate module.

<a id="variant-visibility"></a>

### Variant visibility

Variants inherit the visibility of their enum. A variant can restrict access further. Its payload fields share the variant's visibility and cannot have separate visibility modifiers. Choose either `pub(module)` or `#[construct(module)]` for a given variant.

```goml
#[non_exhaustive]
pub enum Connection {
    Closed,
    pub(module) Connecting,
    #[construct(module)]
    Ready(u64),
}
```

Inside the defining module every package with access to `Connection` can construct and match all three variants. Outside that module, `Closed` remains available, `Connecting` is hidden, and callers can match `Ready(id)` but cannot construct it directly or take its constructor as a function value. The module can expose a function that checks the identifier before returning `Ready(id)`.

```goml
fn handle(connection: Connection) -> Option[u64] {
    match connection {
        Ready(id) => Some(id),
        _ => None,
    }
}
```

`#[non_exhaustive]` reserves room for future variants. External matches must cover unknown cases, even if they already list every declared variant. A hidden `pub(module)` variant also requires external callers to handle other cases. The wildcard in `handle` covers closed, internal and future states. The defining module still uses ordinary exhaustiveness checks.
