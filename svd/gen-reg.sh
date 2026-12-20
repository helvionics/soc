#!/usr/bin/env bash
set -euo pipefail

# Usage: gen-reg.sh <gen-device-svd> <source-url> <interrupts> <svd-file> <gen-pkg> <build-tag> <out-go-dir> [out-s-dir]
# <gen-pkg> is the upstream device family name (rp, esp, nrf, stm32) so
# gen-device-svd applies any family-specific tweaks; the generated Go package
# is then normalized to `package reg`.
GEN="$1"
SOURCE="$2"
INTERRUPTS="$3"
SVD="$4"
GEN_PKG="$5"
TAG="$6"
OUT_GO_DIR="$7"
OUT_S_DIR="${8:-}"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

mkdir -p "$tmp/svd" "$tmp/$GEN_PKG"
cp "$SVD" "$tmp/svd/"
args=(-source="$SOURCE")
if [ -n "$INTERRUPTS" ]; then
    args+=(-interrupts="$INTERRUPTS")
fi
"$GEN" "${args[@]}" "$tmp/svd" "$tmp/$GEN_PKG"

for gofile in "$tmp/$GEN_PKG"/*.go; do
    base="$(basename "$gofile")"
    sed -i "s|^//go:build .*|//go:build $TAG|; s|^package $GEN_PKG\$|package reg|" "$gofile"
    gofmt -w "$gofile"
    cp "$gofile" "$OUT_GO_DIR/$base"
done

if [ -n "$OUT_S_DIR" ]; then
    for sfile in "$tmp/$GEN_PKG"/*.s; do
        [ -e "$sfile" ] || continue
        cp "$sfile" "$OUT_S_DIR/$(basename "$sfile")"
    done
fi
