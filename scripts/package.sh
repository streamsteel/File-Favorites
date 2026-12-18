#!/usr/bin/env bash
# Build both desktop targets on macOS. MyGo may skip NSIS without failing.
set -euo pipefail
cd "$(dirname "$0")/.."
export LC_ALL=en_US.UTF-8 LANG=en_US.UTF-8
if [[ $(uname -s) != Darwin ]] || ! command -v makensis >/dev/null; then
    echo 'Packaging requires macOS and makensis on PATH.' >&2
    exit 1
fi

version=$(plutil -extract version raw -o - mygo.json)
if [[ ! $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo 'Expected a numeric MAJOR.MINOR.PATCH version in mygo.json.' >&2
    exit 1
fi
if [[ ${GITHUB_REF_TYPE:-} == tag && $GITHUB_REF_NAME != "v$version" ]]; then
    echo "The tag must match v$version from mygo.json." >&2
    exit 1
fi

mkdir -p build
work=$(mktemp -d "$PWD/build/package.XXXXXXXX")
trap 'rm -rf "$work"' EXIT
go tool mygo build -platform darwin/arm64,windows/amd64 -o "$work"

mac="$work/darwin-arm64"
win="$work/windows-amd64"
app="$mac/File Favorites.app"
dmg="file-favorites-$version-arm64.dmg"
setup="file-favorites-setup-$version-amd64.exe"
portable="file-favorites-$version-windows-amd64.zip"
for product in "$mac/$dmg" "$win/$setup" "$win/File Favorites.exe"; do
    if [[ ! -s $product ]]; then
        echo "Missing build output: $product" >&2
        exit 1
    fi
done

codesign --verify --deep --strict "$app"
hdiutil verify "$mac/$dmg"
file "$app/Contents/MacOS/File Favorites" | grep -E 'Mach-O.*arm64'
file "$win/File Favorites.exe" | grep -E 'PE32\+.*GUI.*x86-64'
for notice in LICENSE THIRD_PARTY_NOTICES.txt; do
    cmp "$notice" "$app/Contents/Resources/$notice"
    cmp "$notice" "$win/$notice"
done

mkdir "$work/packages"
cp "$mac/$dmg" "$win/$setup" "$work/packages/"
zip -q -j -X "$work/packages/$portable" "$win/File Favorites.exe" "$win/icon.png" \
    LICENSE THIRD_PARTY_NOTICES.txt README.md
(
    cd "$work/packages"
    unzip -t "$portable"
    shasum -a 256 "$dmg" "$setup" "$portable" >SHA256SUMS
    shasum -a 256 -c SHA256SUMS
)
mkdir -p build/packages
cp "$work/packages/"* build/packages/
