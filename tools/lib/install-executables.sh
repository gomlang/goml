set -euo pipefail

test "$#" -ge 2
destination="$1"
shift
mkdir -p "$destination"
staging="$(mktemp -d "$destination/.install.XXXXXX")"
trap 'rm -rf "$staging"' EXIT

for executable in "$@"; do
    name="${executable##*/}"
    test -f "$executable" && test -x "$executable" || exit 1
    test ! -d "$destination/$name"
    cp "$executable" "$staging/$name"
    mv -f "$staging/$name" "$destination/$name"
done
