#!/usr/bin/env bash

set -euo pipefail

test "$#" = 1

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
source "$repo_root/tools/lib/common.sh"
prefix="$(cd "$1" && pwd)"
temporary="$(mktemp -d)"
temporary="$(cd "$temporary" && pwd -P)"
trap 'rm -rf "$temporary"' EXIT

mkdir -p "$temporary/tools"
cp "$(command -v cat)" "$temporary/tools/cat"
bash "$repo_root/tools/lib/install-executables.sh" "$temporary/bin" "$temporary/tools/cat"
mkfifo "$temporary/input" "$temporary/output"
"$temporary/bin/cat" < "$temporary/input" > "$temporary/output" &
reader_pid="$!"
exec 3>"$temporary/input"
exec 4<"$temporary/output"
printf '%s\n' before >&3
read -r -t 5 reply <&4
test "$reply" = before
printf '%s\n' '#!/bin/sh' 'echo replacement' > "$temporary/tools/cat"
bash "$repo_root/tools/lib/install-executables.sh" "$temporary/bin" "$temporary/tools/cat"
test "$("$temporary/bin/cat")" = replacement
printf '%s\n' after >&3
read -r -t 5 reply <&4
test "$reply" = after
exec 3>&-
wait "$reader_pid"
exec 4<&-

test -f "$prefix/lib/builtin/contract.goml"
test -x "$prefix/lib/tools/goml-bind-go"
(cd "$repo_root" && GO111MODULE=off GOWORK=off go test ./tools/bind-go)
test -f "$prefix/lib/builtin/goml.toml"
test -f "$prefix/lib/builtin/runtime.goml"
test -f "$prefix/lib/builtin/impls.goml"
test -f "$prefix/lib/builtin/language.goml"
test -f "$prefix/lib/builtin/numeric.goml"
test -f "$prefix/lib/builtin/derive.goml"
test -f "$prefix/lib/builtin/derive_to_string.goml"
test -f "$prefix/lib/builtin/derive_variants.goml"
test -f "$prefix/lib/builtin/enum_value.goml"
test -f "$prefix/lib/prelude/prelude.goml"
test -f "$prefix/lib/prelude/goml.toml"
test -f "$prefix/lib/std/goml.toml"
cmp "$repo_root/lib/std/visit/derive.goml" "$prefix/lib/std/visit/derive.goml"
cmp "$repo_root/lib/std/visit/fields.goml" "$prefix/lib/std/visit/fields.goml"
cmp "$repo_root/lib/std/visit/map_fields.goml" "$prefix/lib/std/visit/map_fields.goml"
cmp "$repo_root/lib/std/visit/order.goml" "$prefix/lib/std/visit/order.goml"
cmp "$repo_root/lib/std/visit/reduce.goml" "$prefix/lib/std/visit/reduce.goml"
cmp "$repo_root/lib/std/visit/graph.goml" "$prefix/lib/std/visit/graph.goml"
cmp "$repo_root/lib/std/visit/graph_derive.goml" "$prefix/lib/std/visit/graph_derive.goml"
cmp "$repo_root/lib/std/visit/fold.goml" "$prefix/lib/std/visit/fold.goml"
cmp "$repo_root/lib/std/visit/pair.goml" "$prefix/lib/std/visit/pair.goml"
cmp "$repo_root/lib/std/visit/pair_mapper.goml" "$prefix/lib/std/visit/pair_mapper.goml"
cmp "$repo_root/lib/std/visit/pair_map_reducer.goml" "$prefix/lib/std/visit/pair_map_reducer.goml"
cmp "$repo_root/lib/std/visit/pair_reduce.goml" "$prefix/lib/std/visit/pair_reduce.goml"
cmp "$repo_root/lib/std/visit/rewrite_try_mapper.goml" "$prefix/lib/std/visit/rewrite_try_mapper.goml"
cmp "$repo_root/lib/std/visit/rewrite_endo.goml" "$prefix/lib/std/visit/rewrite_endo.goml"
cmp "$repo_root/lib/std/visit/rewrite_map_reducer.goml" "$prefix/lib/std/visit/rewrite_map_reducer.goml"
test ! -d "$prefix/lib/std/visit/tests"
for collection in hash_map hash_set vector list btree_map btree_set; do
    cmp "$repo_root/lib/std/collections/imm/$collection.goml" "$prefix/lib/std/collections/imm/$collection.goml"
done
test ! -d "$prefix/lib/std/collections/imm/tests"
cmp "$repo_root/lib/std/math/LICENSE" "$prefix/lib/std/math/LICENSE"
cmp "$repo_root/lib/std/path/LICENSE" "$prefix/lib/std/path/LICENSE"
test ! -e "$prefix/lib/builtin_contract.gom"
test ! -e "$prefix/lib/builtin_prelude.gom"
test ! -e "$prefix/lib/builtin_numeric.gom"
test ! -e "$prefix/lib/builtin_derive.gom"

mkdir -p "$temporary/source/tools/lib"
cp "$repo_root/tools/lib/install.sh" "$temporary/source/tools/lib/"
cp -R "$repo_root/tools/bind-go" "$temporary/source/tools/"
for module in builtin prelude std; do
    mkdir -p "$temporary/source/lib/$module/_artifact"
    printf '%s\n' generated > "$temporary/source/lib/$module/_artifact/output"
    cp "$repo_root/lib/$module/goml.toml" "$temporary/source/lib/$module/"
done
bash "$temporary/source/tools/lib/install.sh" "$temporary/filtered"
for module in builtin prelude std; do
    cmp "$temporary/source/lib/$module/goml.toml" "$temporary/filtered/lib/$module/goml.toml"
    test ! -e "$temporary/filtered/lib/$module/_artifact"
done

mkdir -p "$temporary/install/lib/std/obsolete" "$temporary/install/lib/std/fs" \
    "$temporary/install/lib/compiler" "$temporary/install/lib/custom/tests"
printf '%s\n' stale > "$temporary/install/lib/std/obsolete/old.goml"
printf '%s\n' stale > "$temporary/install/lib/std/fs/removed.goml"
printf '%s\n' retained > "$temporary/install/lib/compiler/retained"
printf '%s\n' retained > "$temporary/install/lib/custom/retained"
printf '%s\n' retained > "$temporary/install/lib/custom/retained.gom"
printf '%s\n' retained > "$temporary/install/lib/custom/tests/retained"
bash "$repo_root/tools/lib/install.sh" "$temporary/install"
test ! -e "$temporary/install/lib/std/obsolete"
test ! -e "$temporary/install/lib/std/fs/removed.goml"
test -f "$temporary/install/lib/std/fs/fs.goml"
cmp "$repo_root/lib/std/math/LICENSE" "$temporary/install/lib/std/math/LICENSE"
cmp "$repo_root/lib/std/path/LICENSE" "$temporary/install/lib/std/path/LICENSE"
test ! -d "$temporary/install/lib/std/net/tls/tests"
test ! -d "$temporary/install/lib/std/num/tests"
test -f "$temporary/install/lib/std/collections/imm/btree_map.goml"
test ! -d "$temporary/install/lib/std/collections/imm/tests"
test -f "$temporary/install/lib/compiler/retained"
test -f "$temporary/install/lib/custom/retained"
test -f "$temporary/install/lib/custom/retained.gom"
test -f "$temporary/install/lib/custom/tests/retained"
if bash "$repo_root/tools/lib/install.sh" "$repo_root" > "$temporary/install-stdout" 2> "$temporary/install-stderr"; then
    exit 1
fi
grep -F 'cannot install toolchain resources over their source directory' "$temporary/install-stderr" >/dev/null

mkdir -p "$temporary/toolchain/bin"
cp "$prefix/bin/goml" "$temporary/toolchain/bin/goml"
cp "$prefix/bin/gomlc" "$temporary/toolchain/bin/gomlc"
mkdir -p "$temporary/toolchain/lib"
cp -R "$prefix/lib/builtin" "$temporary/toolchain/lib/builtin"
cp -R "$prefix/lib/prelude" "$temporary/toolchain/lib/prelude"
cp -R "$prefix/lib/std" "$temporary/toolchain/lib/std"
test ! -e "$temporary/toolchain/lib/compiler/compiler-world.gaf"
mkdir -p "$temporary/author/bin" "$temporary/author/lib"
cp "$prefix/bin/gomlc" "$temporary/author/bin/gomlc"
cp -R "$prefix/lib/builtin" "$temporary/author/lib/builtin"
ln -s "$temporary/toolchain/lib/prelude" "$temporary/author/lib/prelude"
ln -s "$temporary/toolchain/lib/std" "$temporary/author/lib/std"
printf '\npub fn author_prefix_only() -> isize { 1 }\n' >> "$temporary/author/lib/builtin/ordering.goml"
"$temporary/toolchain/bin/goml" __toolchain-finalize --prefix "$temporary/toolchain" \
    --compiler "$temporary/author/bin/gomlc"
test -f "$temporary/toolchain/lib/compiler/compiler-world.gaf"
if LC_ALL=C grep -aFq 'author_prefix_only' "$temporary/toolchain/lib/compiler/compiler-world.gaf"; then
    echo "target compiler world contains builtin metadata from the author prefix" >&2
    exit 1
fi
test ! -e "$temporary/toolchain/lib/compiler/compiler-world.gaf.tmp"
first_world_hash="$(toolchain_sha256 "$temporary/toolchain/lib/compiler/compiler-world.gaf")"
"$temporary/toolchain/bin/goml" __toolchain-finalize --prefix "$temporary/toolchain"
second_world_hash="$(toolchain_sha256 "$temporary/toolchain/lib/compiler/compiler-world.gaf")"
test "$first_world_hash" = "$second_world_hash"
finalize_test_toolchain() {
    bash "$repo_root/tools/lib/finalize-toolchain.sh" "$1" "$1/bin/goml" "$1/bin/gomlc"
}
rm -f "$temporary/toolchain/lib/compiler/finalize-input.sha256"
finalize_test_toolchain "$temporary/toolchain"
first_world_mtime="$(toolchain_file_stamp "$temporary/toolchain/lib/compiler/compiler-world.gaf")"
relocated="$temporary/relocated toolchain"
mv "$temporary/toolchain" "$relocated"
finalize_test_toolchain "$relocated"
second_world_mtime="$(toolchain_file_stamp "$relocated/lib/compiler/compiler-world.gaf")"
test "$first_world_mtime" = "$second_world_mtime"
mv "$relocated" "$temporary/toolchain"
mv "$temporary/toolchain/lib/std" "$temporary/std-source"
ln -s "$temporary/std-source" "$temporary/toolchain/lib/std"
mv "$temporary/std-source/ascii/ascii.goml" "$temporary/ascii.goml"
ln -s "$temporary/ascii.goml" "$temporary/std-source/ascii/ascii.goml"
finalize_test_toolchain "$temporary/toolchain"
printf '\npub fn relocated_resource_marker() -> bool { true }\n' >> "$temporary/toolchain/lib/std/ascii/ascii.goml"
finalize_test_toolchain "$temporary/toolchain"
LC_ALL=C grep -aFq 'relocated_resource_marker' "$temporary/toolchain/lib/compiler/compiler-world.gaf"
cp "$temporary/toolchain/lib/compiler/finalize-input.sha256" "$temporary/valid-fingerprint"
linked_world_stamp="$(toolchain_file_stamp "$temporary/toolchain/lib/compiler/compiler-world.gaf")"
ln -s . "$temporary/std-source/ascii/cycle"
if finalize_test_toolchain "$temporary/toolchain" > "$temporary/cycle-output" 2>&1; then
    exit 1
fi
cmp "$temporary/valid-fingerprint" "$temporary/toolchain/lib/compiler/finalize-input.sha256"
rm "$temporary/std-source/ascii/cycle"
finalize_test_toolchain "$temporary/toolchain"
test "$linked_world_stamp" = "$(toolchain_file_stamp "$temporary/toolchain/lib/compiler/compiler-world.gaf")"
expected_world_hash="$(toolchain_sha256 "$temporary/toolchain/lib/compiler/compiler-world.gaf")"
printf '%s\n' invalid > "$temporary/toolchain/lib/compiler/compiler-world.gaf"
finalize_test_toolchain "$temporary/toolchain"
repaired_world_hash="$(toolchain_sha256 "$temporary/toolchain/lib/compiler/compiler-world.gaf")"
test "$expected_world_hash" = "$repaired_world_hash"
cp -R "$repo_root/tools/release/testdata/smoke" "$temporary/project"
(
    cd "$temporary/project"
    "$temporary/toolchain/bin/goml" check --dry-run > "$temporary/project-plan"
)
grep -F -- "--world $temporary/toolchain/lib/compiler/compiler-world.gaf" "$temporary/project-plan" >/dev/null
"$temporary/toolchain/bin/gomlc" build \
    --package tests::toml \
    --input "$repo_root/gomlc/testdata/module/project055_toml/main.goml" \
    --output "$temporary/toolchain/smoke/main" \
    --world "$temporary/toolchain/lib/compiler/compiler-world.gaf"
test -f "$temporary/toolchain/smoke/main.interface"
test -f "$temporary/toolchain/smoke/main.core"

mv "$temporary/toolchain/lib/builtin" "$temporary/toolchain/lib/builtin.saved"
mv "$temporary/toolchain/lib/prelude" "$temporary/toolchain/lib/prelude.saved"
(
    cd "$temporary/project"
    "$temporary/toolchain/bin/goml" check
    "$temporary/toolchain/bin/goml" build
)
mv "$temporary/toolchain/lib/builtin.saved" "$temporary/toolchain/lib/builtin"
mv "$temporary/toolchain/lib/prelude.saved" "$temporary/toolchain/lib/prelude"


mkdir -p "$temporary/bin"
cp "$prefix/bin/gomlc" "$temporary/bin/gomlc"

if "$temporary/bin/gomlc" __builtin-interface > "$temporary/stdout" 2> "$temporary/stderr"; then
    exit 1
fi

grep -F "could not read builtin resource $temporary/lib/builtin/contract.goml" "$temporary/stderr" >/dev/null

cd "$temporary"
cp -R "$prefix/lib" "$temporary/lib"
"$temporary/bin/gomlc" __builtin-interface >/dev/null
"$temporary/bin/gomlc" __prelude-interface >/dev/null

mv "$temporary/lib/prelude/prelude.goml" "$temporary/lib/prelude/prelude.goml.missing"
if "$temporary/bin/gomlc" __prelude-interface > "$temporary/prelude-stdout" 2> "$temporary/prelude-stderr"; then
    exit 1
fi
grep -F "could not read prelude resource $temporary/lib/prelude/prelude.goml" "$temporary/prelude-stderr" >/dev/null
mv "$temporary/lib/prelude/prelude.goml.missing" "$temporary/lib/prelude/prelude.goml"
mv "$temporary/lib/builtin/contract.goml" "$temporary/lib/builtin/contract.gom"
if "$temporary/bin/gomlc" __builtin-interface > "$temporary/legacy-stdout" 2> "$temporary/legacy-stderr"; then
    exit 1
fi
grep -F "could not read builtin resource $temporary/lib/builtin/contract.goml" "$temporary/legacy-stderr" >/dev/null
mv "$temporary/lib/builtin/contract.gom" "$temporary/lib/builtin/contract.goml"
mv "$temporary/lib/prelude/prelude.goml" "$temporary/lib/prelude/prelude.gom"
if "$temporary/bin/gomlc" __prelude-interface > "$temporary/legacy-stdout" 2> "$temporary/legacy-stderr"; then
    exit 1
fi
grep -F "could not read prelude resource $temporary/lib/prelude/prelude.goml" "$temporary/legacy-stderr" >/dev/null
