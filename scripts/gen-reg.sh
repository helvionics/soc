#!/usr/bin/env bash
set -euo pipefail

# Usage: gen-reg.sh <gen-device-svd> <source-url> <interrupts> <svd-file> <pkg-name> <build-tag> <out-go-dir> [out-s-dir]
GEN="$1"
SOURCE="$2"
INTERRUPTS="$3"
SVD="$4"
PKG="$5"
TAG="$6"
OUT_GO_DIR="$7"
OUT_S_DIR="${8:-}"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# gen-device-svd derives the Go package name from the output directory basename.
mkdir -p "$tmp/svd" "$tmp/$PKG"
cp "$SVD" "$tmp/svd/"
args=(-source="$SOURCE")
if [ -n "$INTERRUPTS" ]; then
    args+=(-interrupts="$INTERRUPTS")
fi
"$GEN" "${args[@]}" "$tmp/svd" "$tmp/$PKG"

for gofile in "$tmp/$PKG"/*.go; do
    base="$(basename "$gofile")"
    sed -i "s|^//go:build .*|//go:build $TAG|" "$gofile"
    gofmt -w "$gofile"
    cp "$gofile" "$OUT_GO_DIR/$base"
done

if [ -n "$OUT_S_DIR" ]; then
    for sfile in "$tmp/$PKG"/*.s; do
        [ -e "$sfile" ] || continue
        cp "$sfile" "$OUT_S_DIR/$(basename "$sfile")"
    done
fi
