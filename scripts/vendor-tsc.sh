#!/usr/bin/env bash
# Compile one vendored @cplieger package's TypeScript to served JS: the whole
# src tree, or the entries (paths under src-dir) and every module they import.
# Usage: vendor-tsc.sh <tsc-binary> <label> <src-dir> <out-dir> [<entry>...]
set -euo pipefail

[ $# -ge 4 ] || {
  printf 'usage: vendor-tsc.sh <tsc-binary> <label> <src-dir> <out-dir> [<entry>...]\n' >&2
  exit 2
}
tsc=$1
label=$2
src=$3
out=$4
shift 4

[ -x "$tsc" ] || {
  printf 'ERROR %s-tsc-missing: %s is not executable\n' "$label" "$tsc" >&2
  exit 1
}
[ -d "$src" ] || {
  printf 'ERROR %s-src-missing: %s is not a directory\n' "$label" "$src" >&2
  exit 1
}

# A symlink or FIFO named `*.ts` in a crafted tarball must not reach tsc or
# hang the build, so entries and the tree walk take regular files only.
if [ $# -gt 0 ]; then
  sources=()
  for e in "$@"; do
    [ -f "$src/$e" ] && [ ! -L "$src/$e" ] || {
      printf 'ERROR %s-entry-missing: %s is not a regular file\n' "$label" "$src/$e" >&2
      exit 1
    }
    sources+=("$src/$e")
  done
else
  mapfile -t sources < <(find "$src" -type f -name '*.ts')
fi
if [ "${#sources[@]}" -eq 0 ]; then
  printf 'ERROR %s-src-empty: no .ts files under %s (a mis-published tarball would emit nothing and still exit 0)\n' "$label" "$src" >&2
  exit 1
fi

"$tsc" \
  --module ESNext \
  --target ESNext \
  --moduleResolution bundler \
  --outDir "$out" \
  --rootDir "$src" \
  --skipLibCheck \
  --strict \
  "${sources[@]}"
