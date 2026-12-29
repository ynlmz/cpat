#!/bin/sh
# Install the latest stable macOS or Linux build without changing shell profiles.
set -eu

fail() { printf 'cpat: %s\n' "$*" >&2; exit 1; }
download() {
    curl --proto '=https' --proto-redir '=https' -fsSL --retry 3 \
        --connect-timeout 15 --max-time 120 -o "$2" "$1"
}

install_cpat() {
    case "$(uname -s)" in
        Darwin) os=darwin ;;
        Linux) os=linux ;;
        *) fail 'Supported platforms are macOS and Linux.' ;;
    esac
    case "$(uname -m)" in
        arm64|aarch64) arch=arm64 ;;
        x86_64|amd64) arch=amd64 ;;
        *) fail 'Supported architectures are arm64 and amd64.' ;;
    esac
    for tool in curl tar awk mktemp; do
        command -v "$tool" >/dev/null || fail "Missing dependency: $tool"
    done
    dest=${CPAT_INSTALL_DIR:-"$HOME/.local/bin"}
    case "$dest" in /*) ;; *) fail 'CPAT_INSTALL_DIR must be an absolute path.' ;; esac
    mkdir -p "$dest"
    [ ! -d "$dest/cpat" ] || fail "$dest/cpat is a directory."
    [ ! -L "$dest/cpat" ] || fail "$dest/cpat is a symlink. Update it through its package manager."
    tmp=$(mktemp -d "$dest/.cpat.XXXXXXXX")
    trap 'rm -rf "$tmp"' EXIT
    trap 'exit 1' HUP INT TERM
    base=https://github.com/ynlmz/cpat/releases
    download "$base/latest/download/checksums.txt" "$tmp/checksums"
    # Select an exact archive and pin the second request to the same release.
    archive=$(awk -v suffix="_${os}_${arch}.tar.gz" '
        $2 ~ /^cpat_[0-9]+\.[0-9]+\.[0-9]+_/ && substr($2,length($2)-length(suffix)+1)==suffix { print $2 }
    ' "$tmp/checksums")
    version=${archive#cpat_}
    version=${version%%_*}
    [ -n "$version" ] && [ "$archive" = "cpat_${version}_${os}_${arch}.tar.gz" ] ||
        fail "No unique archive for $os/$arch."
    expected=$(awk -v name="$archive" '$2==name {print $1}' "$tmp/checksums")
    download "$base/download/v$version/$archive" "$tmp/archive"
    if command -v sha256sum >/dev/null; then
        digest=$(sha256sum < "$tmp/archive")
    elif command -v shasum >/dev/null; then
        digest=$(shasum -a 256 < "$tmp/archive")
    else
        fail 'Install sha256sum or shasum to verify the download.'
    fi
    [ "${digest%% *}" = "$expected" ] || fail 'SHA-256 mismatch. Existing installation unchanged.'
    tar -xOzf "$tmp/archive" cpat > "$tmp/cpat"
    chmod 755 "$tmp/cpat"
    [ "$("$tmp/cpat" --version)" = "cpat version $version" ] || fail 'Unexpected binary version.'
    mv -f "$tmp/cpat" "$dest/cpat"
    printf 'Installed cpat %s in %s\n' "$version" "$dest"
    if [ "$(command -v cpat || true)" != "$dest/cpat" ]; then
        printf 'Put %s first on your PATH to use this copy.\n' "$dest"
    fi
}
install_cpat
