set -euo pipefail

test "$#" = 1 || test "$#" = 2
repository_root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$repository_root"
bash tools/release/release.sh check-version "$1"
source tools/release/common.sh
cd "${2:-dist}"

archives=("goml-$1-linux-amd64.tar.gz" "goml-$1-darwin-arm64.tar.gz")
checksums=()
for archive in "${archives[@]}"; do
    checksum="$(toolchain_sha256 "$archive")"
    if ! printf '%s\n' "$checksum" | cmp -s - "$archive.sha256"; then
        printf 'checksum record does not match %s\n' "$archive" >&2
        exit 1
    fi
    checksums+=("$checksum")
done
temporary="$(mktemp SHA256SUMS.XXXXXX)"
trap 'rm -f "$temporary"' EXIT
printf '%s\n' "${checksums[@]}" > "$temporary"
mv "$temporary" SHA256SUMS
