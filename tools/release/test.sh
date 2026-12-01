set -euo pipefail

repository_root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$repository_root"
release_script="$repository_root/tools/release/release.sh"

bash "$release_script" check-next v0.1.0 v0.1.1
bash "$release_script" check-next v0.1.0 v0.2.0
bash "$release_script" check-next v0.1.0 v1.0.0
for invalid_next in v0.1.2 v0.3.0; do
    if bash "$release_script" check-next v0.1.0 "$invalid_next"; then
        exit 1
    fi
done
test "$(bash "$release_script" latest v0.1.9 v0.2.0 v0.1.10)" = v0.2.0

source tools/release/common.sh
test "$(release_platform linux amd64)" = linux-amd64
test "$(release_platform darwin arm64)" = darwin-arm64
if release_platform darwin amd64; then
    exit 1
fi

temporary="$(mktemp -d)"
trap 'rm -rf "$temporary"' EXIT
release_version="$(cat VERSION)"
mkdir -p "$temporary/versions/goml/version" "$temporary/versions/gomlc/version" "$temporary/versions/editors/vscode"
cp VERSION "$temporary/versions/"
for module in goml gomlc; do
    cp "$module/version/version.goml" "$temporary/versions/$module/version/"
done
(
    cd "$temporary/versions"
    jq -n --arg v "$release_version" '{version: $v}' > editors/vscode/package.json
    for root_version in "$release_version" invalid; do
        jq -n --arg v "$release_version" --arg root "$root_version" \
            '{version: $v, packages: {"node_modules/example": {version: $v}, "": {version: $root}}}' \
            > editors/vscode/package-lock.json
        if test "$root_version" = "$release_version"; then
            bash "$release_script" check-version "$release_version"
        elif bash "$release_script" check-version "$release_version"; then
            exit 1
        fi
    done
)
mkdir -p "$temporary/archives with spaces" "$temporary/hash-bin"
archive_dir="$temporary/archives with spaces"
for platform in linux-amd64 darwin-arm64; do
    archive="goml-$release_version-$platform.tar.gz"
    printf '%s\n' "$platform" > "$archive_dir/$archive"
    (
        cd "$archive_dir"
        toolchain_sha256 "$archive" > "$archive.sha256"
    )
done
bash tools/release/checksums.sh "$release_version" "$archive_dir"
test "$(wc -l < "$archive_dir/SHA256SUMS" | tr -d ' ')" = 2
(
    cd "$archive_dir"
    toolchain_sha256 -c SHA256SUMS
    ln -s "$(command -v shasum)" "$temporary/hash-bin/shasum"
    for tool in find sort xargs; do
        ln -s "$(command -v "$tool")" "$temporary/hash-bin/$tool"
    done
    (
        export PATH="$temporary/hash-bin"
        toolchain_sha256 -c SHA256SUMS
        toolchain_sha256 "goml-$release_version-linux-amd64.tar.gz" > fallback.sha256
        toolchain_sha256 -c - < fallback.sha256
    )
    cmp fallback.sha256 "goml-$release_version-linux-amd64.tar.gz.sha256"
    toolchain_hash_files "$archive_dir" > "$temporary/tree.sha256"
    (
        export PATH="$temporary/hash-bin"
        toolchain_hash_files "$archive_dir" > "$temporary/fallback-tree.sha256"
    )
    cmp "$temporary/tree.sha256" "$temporary/fallback-tree.sha256"
)
darwin_checksum="$archive_dir/goml-$release_version-darwin-arm64.tar.gz.sha256"
cp "$darwin_checksum" "$temporary/darwin.sha256"
cp "$archive_dir/SHA256SUMS" "$temporary/expected-sums"
cp "$archive_dir/goml-$release_version-linux-amd64.tar.gz.sha256" "$darwin_checksum"
if bash tools/release/checksums.sh "$release_version" "$archive_dir"; then
    exit 1
fi
cmp "$archive_dir/SHA256SUMS" "$temporary/expected-sums"
mv "$temporary/darwin.sha256" "$darwin_checksum"
rm "$archive_dir/SHA256SUMS"
printf 'corrupt\n' >> "$archive_dir/goml-$release_version-darwin-arm64.tar.gz"
if bash tools/release/checksums.sh "$release_version" "$archive_dir"; then
    exit 1
fi
test ! -e "$archive_dir/SHA256SUMS"

rm "$archive_dir/goml-$release_version-darwin-arm64.tar.gz"
if bash tools/release/checksums.sh "$release_version" "$archive_dir"; then
    exit 1
fi
test ! -e "$archive_dir/SHA256SUMS"

source bootstrap/stage0.env
mkdir -p "$temporary/stage0-project/bootstrap"
(
    cd "$temporary/stage0-project"
    bash "$release_script" set-stage0 "${GOML_STAGE0_RELEASE_TAG#v}" \
        "$GOML_STAGE0_LINUX_AMD64_SHA256" "$GOML_STAGE0_DARWIN_ARM64_SHA256"
    cmp bootstrap/stage0.env "$repository_root/bootstrap/stage0.env"
    bash "$release_script" check-stage0 "${GOML_STAGE0_RELEASE_TAG#v}"
    for invalid in '' invalid; do
        if bash "$release_script" set-stage0 "${GOML_STAGE0_RELEASE_TAG#v}" \
            "$GOML_STAGE0_LINUX_AMD64_SHA256" "$invalid"; then
            exit 1
        fi
        if bash "$release_script" set-stage0 "${GOML_STAGE0_RELEASE_TAG#v}" \
            "$invalid" "$GOML_STAGE0_DARWIN_ARM64_SHA256"; then
            exit 1
        fi
        cmp bootstrap/stage0.env "$repository_root/bootstrap/stage0.env"
    done
)
