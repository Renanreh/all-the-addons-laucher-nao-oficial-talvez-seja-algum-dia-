#!/usr/bin/env bash
# Usage: build_discord_stub.sh <upstream checkout> <llvm bin dir>
set -euo pipefail
libs="$1/app/src/main/jniLibs/arm64-v8a"
bin="$2"
tmp="$(mktemp -d)"
"$bin/llvm-nm" -D --undefined-only "$libs/libgxcore.so" | awk '{print $NF}' | sed 's/@.*//' | grep '^Discord_' | sort -u > "$tmp/names"
test -s "$tmp/names"
awk '{print "void *" $1 "(void) { return 0; }"}' "$tmp/names" > "$tmp/stub.c"
"$bin/clang" --target=aarch64-linux-android28 -shared -fPIC -nostdlib -fuse-ld=lld \
  -Wl,-soname,libdiscord_partner_sdk.so -Wl,-z,max-page-size=16384 \
  "$tmp/stub.c" -o "$libs/libdiscord_partner_sdk.so"
"$bin/llvm-nm" -D --defined-only "$libs/libdiscord_partner_sdk.so" | awk '{print $NF}' | sort -u > "$tmp/have"
missing="$(comm -23 "$tmp/names" "$tmp/have")"
test -z "$missing" || { echo "Missing: $missing"; exit 1; }
echo "Discord replacement: $(wc -l < "$tmp/names") functions"
