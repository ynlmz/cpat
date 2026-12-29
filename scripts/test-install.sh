#!/bin/sh
# Exercise the installer against local GoReleaser archives without network access.
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export CPAT_INSTALL_DIR="$tmp/bin with space"
export FIXTURES="$PWD/dist"
export PATH="$tmp:$PATH"
cat > "$tmp/curl" <<'STUB'
#!/bin/sh
set -eu
while [ "$1" != "-o" ]; do shift; done
target=$2
case "$3" in
    https://github.com/ynlmz/cpat/releases/latest/download/checksums.txt) ;;
    https://github.com/ynlmz/cpat/releases/download/v0.0.0/cpat_0.0.0_*.tar.gz) ;;
    *) exit 1 ;;
esac
cp "$FIXTURES/${3##*/}" "$target"
if [ "${CORRUPT:-}" = yes ] && [ "${3##*.}" = gz ]; then
    printf 'corruption' >> "$target"
fi
STUB
chmod +x "$tmp/curl"
sh install.sh
bin="$CPAT_INSTALL_DIR/cpat"
[ "$("$bin" --version)" = "cpat version 0.0.0" ]
[ "$("$bin" -r --stdout README.md)" = README.md ]
printf 'previous version' > "$bin"
if CORRUPT=yes sh install.sh >"$tmp/log" 2>&1; then
    echo 'Accepted a corrupt archive' >&2
    exit 1
fi
grep -q 'SHA-256 mismatch' "$tmp/log"
[ "$(cat "$bin")" = 'previous version' ]
sh install.sh
"$bin" --version
