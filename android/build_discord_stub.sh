#!/usr/bin/env bash
# Usage: build_discord_stub.sh <upstream checkout> <llvm bin dir>
set -euo pipefail
libs="$1/app/src/main/jniLibs/arm64-v8a"
bin="$2"
tmp="$(mktemp -d)"
"$bin/llvm-nm" -D --undefined-only "$libs/libgxcore.so" | awk '{print $NF}' | sed 's/@.*//' | grep '^Discord_' | sort -u > "$tmp/names"
test -s "$tmp/names"
awk '{print "void *" $1 "(void) { return 0; }"}' "$tmp/names" > "$tmp/stub.c"
# libgxcore also takes __emutls_get_address from the SDK: emutls.c provides it.
here="$(cd "$(dirname "$0")" && pwd)"
"$bin/aarch64-linux-android28-clang" -shared -fPIC -O2 \
  -Wl,-soname,libdiscord_partner_sdk.so -Wl,-z,max-page-size=16384 \
  "$tmp/stub.c" "$here/emutls.c" -o "$libs/libdiscord_partner_sdk.so"

# Every symbol libgxcore needs must exist in Android (API 28) or in our library,
# otherwise the app fails on the phone while loading it.
system="$bin/../sysroot/usr/lib/aarch64-linux-android/28"
for lib in "$system"/lib{c,m,dl,log,android}.so "$libs/libdiscord_partner_sdk.so"; do
  "$bin/llvm-nm" -D --defined-only "$lib"
done | awk '{print $NF}' | sed 's/@.*//' | sort -u > "$tmp/have"
"$bin/llvm-nm" -D --undefined-only "$libs/libgxcore.so" | awk '$(NF-1)=="U"{print $NF}' | sed 's/@.*//' | sort -u > "$tmp/need"
missing="$(comm -23 "$tmp/need" "$tmp/have")"
test -z "$missing" || { echo "::error::libgxcore symbols nobody provides: $missing"; exit 1; }
echo "Discord replacement: $(wc -l < "$tmp/names") functions; all $(wc -l < "$tmp/need") libgxcore imports resolved"
