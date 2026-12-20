# Library boundaries

[English](library-boundaries.md) | [简体中文](library-boundaries.zh-CN.md)

This page explains which code belongs in the standard library and which belongs
in separate ecosystem modules.

`lib/std` holds broadly reusable value types, algorithms and composition
contracts. Its algorithms are written in GoML and depend only on `builtin`,
`prelude` and other standard packages. For host operations, standard packages
call builtin runtime hooks owned by the compiler. They never use user Go FFI or
metadata discovery.

Protocol engines, application policy, large datasets and domain-specific types
live outside the standard library, in independently versioned sibling
repositories under `../gomlang/`.

Before creating a new package owner, extend an existing package. Extract a
shared module only when a real consumer and its migration test need it. Two
ecosystem modules can share an implementation without moving it into the
standard library.

## Ownership

| Standard library | Ecosystem |
| --- | --- |
| `std::bytes`, `std::text`, `std::unicode`, `std::utf8`, `std::num`, `std::collections`, `std::error` | `regexp`, `parser::scanner`, `tabwriter`, `unicode_text`, `template` |
| `std::io`, `std::fs`, `std::testing::fs`, `std::testing::io` | `archive`, `compress`, `object`, `dwarf` |
| `std::encoding`, `std::bytes::endian`, `std::hash`, `std::crypto` | `asn1`, `xml`, `html`, `mime`, `mail`, `x509::pkix` |
| `std::net` address values, `std::net::url`, `std::path::slash` | `http`, `textproto`, `request`, `web` |
| `std::math`, `std::rand` | `bigint`, `bigmath`, `datetime`, `sql`, `tracing`, `image`, `color` |
| Existing `std::json`, `std::toml`, `std::bincode` | Other format engines and `go_doc` |

Some boundaries need more detail:

- Unicode scalar classification and casing in the standard library share one
  pinned dataset. Grapheme layout and terminal width belong to `unicode_text`.
  Time zone and public-suffix datasets stay in the ecosystem.
- General URL and IP values carry no HTTP client policy.
- Lexical slash paths stay separate from host file path operations.

Public APIs and their limitations are documented in the
[standard library reference](stdlib.md) and in each ecosystem module's README.
The ownership table does not promise Go API compatibility. Tooling for Go
source comments belongs to `go_doc`. It is independent of GoML documentation
and of the separate [gomlgo frontend](https://github.com/gomlang/gomlgo).

## Dependency direction

- `archive` uses `compress`, plus standard I/O, checksums and endian buffers.
- `image::png` uses `compress::zlib` and the standard CRC32. `image` uses
  `color`.
- `request` and `web` share URL values, MIME and text framing. `web` also uses
  the transport-independent `http` helpers. `web::proxy` may use `request`, but
  `request` must not depend on `web`.
- `template` and `markdown` share `html`. Contextual escaping stays in
  `template`.
- `regexp` uses Unicode and UTF-8 but does not adopt lexer-specific matching
  rules.
- `text` may use `unicode`. Code that assembles Unicode output must not depend
  on `text`.
- `x509::pkix` uses `asn1`. It does not implement TLS or certificate
  verification.
- HMAC uses digest algorithms. HKDF and PBKDF2 use HMAC.
- The nested `sql::sqlite` package adapts the native `sqlite` backend to the
  `sql` contracts. Outside its tests, `sqlite` must not depend on `sql`.
- `object` and `dwarf` use byte and random-access I/O interfaces.

## Compatibility

A shared implementation must keep each consumer's policy:

- The HTTP-only request URL contract stays distinct from general URL reference
  parsing.
- Template and Markdown escaping keep their own quote and entity rules.
- Lexical path cleaning is not an archive extraction policy.
- HTML entity escaping is not sanitization.

Pure GoML algorithms may use the existing allocation, scalar math, I/O and
runtime boundaries. Keep those boundaries explicit. Moving an algorithm into a
new package does not add a runtime, transport or cryptographic security
guarantee.

When you extract an implementation, keep its public entry points and test both
the existing callers and an independent consumer. A standard-library change
also needs coverage in the source catalog, dependency selection, navigation and
packaging. Compiler and driver sources may adopt a new API only after it has
been released and stage0 has advanced; see the
[repository guidelines](../AGENTS.md#bootstrap-and-language-evolution).

Validate standard-library changes with the [repository checks](development.md).
Validate ecosystem modules with the sibling ecosystem verification repository.
Follow the [release guide](releasing.md) to publish.
