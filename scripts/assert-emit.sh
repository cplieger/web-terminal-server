#!/usr/bin/env bash
# Asserts every module the page's importmap references was actually emitted,
# and every bare specifier an emitted vendor module imports is mapped. Both lists
# are DERIVED rather than hardcoded, so a library moving a module or importing a
# new one fails here instead of in the browser, where it leaves the page blank.
#
# Usage: assert-emit.sh <index.html> <static-root>
set -euo pipefail

[ $# -eq 2 ] || {
  printf 'usage: assert-emit.sh <index.html> <static-root>\n' >&2
  exit 2
}
page=$1
root=$2

[ -f "$page" ] || {
  printf 'ERROR page-missing: %s\n' "$page" >&2
  exit 1
}

targets=$(sed -n '/<script type="importmap">/,/<\/script>/p' "$page" | grep -o '"/[^"]*"' | tr -d '"' || true)
if [ -z "$targets" ]; then
  printf 'ERROR importmap-empty: no module paths extracted from %s (the extraction is broken, or the page lost its importmap)\n' "$page" >&2
  exit 1
fi

# A key is read only from a line whose value is a path, so the map's "imports"
# wrapper is not taken for one.
keys=$(sed -n '/<script type="importmap">/,/<\/script>/p' "$page" | sed -n 's/^[[:space:]]*"\([^"]*\)":[[:space:]]*"\/.*/\1/p')
# tsc prints each static import or re-export on one line, so a line match finds
# them all, in either quote style, and takes the specifier whatever follows its
# closing quote (a semicolon, a comment, an import attribute). A dynamic import()
# is matched anywhere on a line by its leading string literal, so a concatenation
# is checked as that literal prefix and a fully computed specifier is not seen.
q=\"\'
static_re="s/^(import|export)\\b[^$q]*\\bfrom [$q]([^$q./][^$q]*)[$q].*\$/\\2/p; s/^import [$q]([^$q./][^$q]*)[$q].*\$/\\1/p"
dynamic_re="\\bimport\\([[:space:]]*[$q][^$q./][^$q]*[$q]"
specs=$({
  find "$root/vendor" -type f -name '*.js' -exec sed -nE "$static_re" {} +
  find "$root/vendor" -type f -name '*.js' -exec grep -ohE "$dynamic_re" {} + \
    | sed -E "s/^import\\([[:space:]]*[$q]//; s/[$q]\$//" || true
} | sort -u)
if [ -z "$specs" ]; then
  printf 'ERROR vendor-imports-empty: no bare import found under %s/vendor (the extraction is broken, or nothing was emitted)\n' "$root" >&2
  exit 1
fi

status=0
for s in $specs; do
  if ! grep -qxF -- "$s" <<<"$keys"; then
    printf 'ERROR importmap-unmapped: a vendored module imports %s, which the importmap in %s does not map\n' "$s" "$page" >&2
    status=1
  fi
done
for t in $targets; do
  f="$root${t}"
  if [ ! -s "$f" ]; then
    printf 'ERROR tsc-emit-missing: the page imports %s but %s is absent or empty\n' "$t" "$f" >&2
    status=1
  fi
done
exit "$status"
