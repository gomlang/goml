#!/usr/bin/env bash

set -euo pipefail

test "$#" = 1

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
prefix="$1"

if [[ "$prefix/lib/std" -ef "$repo_root/lib/std" ]]; then
    echo 'cannot install toolchain resources over their source directory' >&2
    exit 1
fi

mkdir -p "$prefix/lib"
rm -f \
    "$prefix/lib/builtin_contract.gom" \
    "$prefix/lib/builtin_prelude.gom" \
    "$prefix/lib/builtin_numeric.gom" \
    "$prefix/lib/builtin_derive.gom"
rm -rf -- "$prefix/lib/builtin" "$prefix/lib/prelude" "$prefix/lib/std"
tar -C "$repo_root/lib" --exclude='_artifact' --exclude='tests' -cf - builtin prelude std \
    | tar -C "$prefix/lib" -xf -

mkdir -p "$prefix/lib/tools"
helper="$(cd "$prefix/lib/tools" && pwd)/goml-bind-go"
(
    cd "$repo_root"
    GO111MODULE=off GOWORK=off GOFLAGS= CGO_ENABLED=0 go build -trimpath -o "$helper" ./tools/bind-go
)
