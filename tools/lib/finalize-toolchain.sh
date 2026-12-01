#!/usr/bin/env bash

set -euo pipefail

test "$#" = 3
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

prefix="$(realpath "$1")"
driver="$(realpath "$2")"
compiler="$(realpath "$3")"
compiler_dir="$prefix/lib/compiler"
world="$compiler_dir/compiler-world.gaf"
fingerprint="$compiler_dir/finalize-input.sha256"
temporary="$fingerprint.tmp"

check_resource_directories() {
    local directory="$1" ancestor child
    shift
    for ancestor in "$@"; do
        if [[ "$directory" -ef "$ancestor" ]]; then
            printf 'toolchain resource directory cycle at %s\n' "$directory" >&2
            return 1
        fi
    done
    for child in "$directory"/*/; do
        check_resource_directories "${child%/}" "$directory" "$@" || return 1
    done
}

hash_toolchain_resources() {
    local linked root
    linked="$(find builtin prelude std -type l -print -quit)" || return 1
    if test -z "$linked"; then
        toolchain_hash_files builtin prelude std
        return
    fi
    shopt -s nullglob dotglob
    for root in builtin prelude std; do
        check_resource_directories "$root" || return 1
    done
    toolchain_hash_files -L builtin prelude std
}

mkdir -p "$compiler_dir"
input_fingerprint="$({
    toolchain_sha256 < "$driver" &&
        toolchain_sha256 < "$compiler" &&
        cd "$prefix/lib" &&
        hash_toolchain_resources
} | toolchain_sha256 | cut -d ' ' -f 1)"

if test -f "$world" && test -f "$fingerprint"; then
    stored_input_fingerprint="$(sed -n '1p' "$fingerprint")"
    stored_world_fingerprint="$(sed -n '2p' "$fingerprint")"
    world_fingerprint="$(toolchain_sha256 "$world" | cut -d ' ' -f 1)"
    if test "$stored_input_fingerprint" = "$input_fingerprint" \
        && test "$stored_world_fingerprint" = "$world_fingerprint"; then
        exit 0
    fi
fi

"$driver" __toolchain-finalize --prefix "$prefix" --compiler "$compiler"
world_fingerprint="$(toolchain_sha256 "$world" | cut -d ' ' -f 1)"
printf '%s\n%s\n' "$input_fingerprint" "$world_fingerprint" > "$temporary"
mv "$temporary" "$fingerprint"
