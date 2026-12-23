# GoML VS Code extension

[English](README.md) | [简体中文](README.zh-CN.md)

By default, the extension provides only syntax highlighting and bracket matching for `.goml` files. This mode does not start a language server or require an installed toolchain.

To enable diagnostics, hover, completion, go-to-definition, signature help, inlay hints, formatting, test code lenses, quick fixes and the GoML commands, turn on the language server in your VS Code settings:

```json
{
  "goml.lsp.enabled": true
}
```

Changing the setting starts or stops the server immediately. Disabling it clears server diagnostics and hides the server status item. The features described below require the language server.

Type inlay hints use short type names and a 25-character budget. Long types use `…` while preserving their outer structure; hover over a hint to see its full type, including package paths.

Hover over a function name to inspect the effects inferred for its body, its bound and the operations that contributed effects. An unannotated `pub` function still shows a call bound of `{*}` even when its body has no effects. Hover over a call to inspect its contribution. Unannotated private and `pub(module)` functions and inherent methods show an inlay hint for a nonempty inferred row when its labels are known. For example, `pub(module) fn log() -> () { string_println("ok") }` shows `{io}` after the arrow.

Completion inside an [effect row](../../docs/language/effects.md) offers unused labels, visible effect declarations and effect parameters. For a missing effect on an explicit function bound, the quick fix inserts the required labels and preserves existing entries. Review this change because widening a public bound can affect callers. The editor skips this fix for unrestricted effects, trait contracts and functions marked `#[noalloc]` or `#[noheap]`.

Unused `Result` and invalid `?` diagnostics expose stable codes and handling suggestions. Propagation errors link to the enclosing return type. The unused-Result quick fix makes ignoring the error explicit with `let _ = ...`; review that choice before applying it. Fixes from an older document version are discarded.

The status bar shows whether the language server is starting, ready, stopped, or busy. While it is busy, it shows the current server operation and elapsed time. Hover over the status item to see queued client requests, or click it to open the language server output. Operations taking at least two seconds are recorded there as warnings.

Diagnostics run after editing pauses. Completion reuses checked types while you edit the identifier at the cursor and refreshes them after edits elsewhere in the document. Saving requests diagnostics without waiting for the edit delay. Package checks reuse unchanged dependencies and prepared source ASTs across edits. Expanded derive text is formatted only when requested. Go FFI analysis uses the signatures declared in GoML and treats external Go types as opaque. Native symbol, method and generic-constraint errors are reported by the final Go build.

Source file notifications invalidate documents that use the affected package while retaining unchanged package checks. Unrelated source files, build outputs, and native Go file changes preserve cached hover results. Changes to tracked module and workspace configuration refresh project resolution.

Enum completions include payload types and editable placeholders for tuple and named fields. In `match` patterns, suggestions follow the matched enum and insert an arm body when needed. Existing payloads and arm bodies are preserved, and unit variants already covered by an unguarded arm are omitted. Contextual constructors such as `Some` also use the expected type.

From the repository root, build the self-hosted language server and extension:

```sh
just vscode-ext
```

Open `editors/vscode` as the VS Code workspace and press F5 to launch the Extension Development Host. The launch task runs `npm run compile`. Set `goml.lsp.enabled` to `true` in that window to try the language server features.

From `editors/vscode`, run `npm run test:unit` for the headless extension tests. With dependencies installed, this command runs offline. `npm test` also tests module navigation inside a VS Code extension host.

Use **GoML: Show Expanded Derive** to inspect the current document's AST after derive expansion. **GoML: Show Language Server Output** opens the server log. Test code lenses save the source and invoke `goml test` with the selected test name and kind from the source file's directory. Set `goml.driverPath` or put the project driver on `PATH`; module discovery starts at the test file, including when a workspace contains several modules. A failed save cancels the test run.

Use **Format Document** to format the current GoML buffer. The language server uses GoML's fixed formatting rules and leaves syntactically invalid documents unchanged.

The bundled server is built for the host platform. A custom server needs its complete executable-relative toolchain resources and a matching `goml` project driver. See [LSP and editor support](../../docs/tooling.md#lsp-and-editor) and [formatting rules](../../docs/formatting.md) for details.

Configuration:

- `goml.lsp.enabled` enables the language server and all features that depend on it (default: `false`).
- `goml.driverPath` selects the matching project driver used for module and dependency resolution.
- `goml.serverPath` overrides the bundled or `PATH`-resolved `gomllsp`.
- `goml.trace.server` controls language-server tracing: `off` (default), `messages`, or `verbose`.

Package a `.vsix` with:

```sh
just package-vscode-ext
```

The package is written to `editors/vscode/goml-<version>.vsix`. Packaging resolves README links relative to `editors/vscode` on the repository's `main` branch. CI also packages the extension to validate this step.
