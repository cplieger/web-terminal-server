#!/usr/bin/env bash
# Fails when the page asks for a file that the image does not serve: a module that its
# script reaches by any import, or a file that index.html names. Either leaves the page
# blank or bare in the browser while the build stays green. tsc walks the imports, with
# the page's import map as its only map of bare names, so nothing here reads JavaScript.
# At the end it takes one module away and wants to hear of it, so a tsc that changes
# what it says cannot turn this check silent.
#
# Usage: assert-emit.sh <tsc> <index.html> <static-root>
set -euo pipefail

[ $# -eq 3 ] || {
  printf 'usage: assert-emit.sh <tsc> <index.html> <static-root>\n' >&2
  exit 2
}
tsc=$1
page=$2
root=$3

fail() {
  printf 'ERROR %s\n' "$1" >&2
  exit 1
}

# "name": "/path" becomes "name": ["./static/path"], the form of tsc's `paths`.
paths=$(sed -n '/<script type="importmap">/,/<\/script>/p' "$page" \
  | sed -nE 's#^[[:space:]]*("[^"]+"):[[:space:]]*"(/[^"]+)",?[[:space:]]*$#\1: ["./static\2"]#p')
[ -n "$paths" ] || fail "importmap-empty: no module of an import map read from $page"

# A copy, because tsc would find a name that the map lacks in a node_modules above.
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp -R "$root" "$work/static"
cat >"$work/tsconfig.json" <<JSON
{
  "compilerOptions": {
    "allowJs": true, "checkJs": true, "noEmit": true, "strict": false, "types": [],
    "module": "esnext", "moduleResolution": "bundler", "target": "esnext",
    "noUncheckedSideEffectImports": true,
    "paths": { $(paste -sd, - <<<"$paths") }
  },
  "files": ["./static/app.js"]
}
JSON

# Prints each import that leads nowhere: TS2307 no such module, TS2882 the same for an
# import without names, TS2306 a file that holds no module, TS6053 no app.js; and each
# name that its module does not have, as between two libraries whose versions do not fit:
# TS2305, TS2614, TS2724, and TS1192 for a default.
missing_modules() {
  local said
  said=$("$tsc" --project "$work/tsconfig.json" --pretty false 2>&1) || true
  grep -E 'error TS(2307|2882|2306|6053|18003|2305|2614|2724|1192):' <<<"$said" || true
}

missing=$(missing_modules)
[ -z "$missing" ] || fail "page-import-missing: the page imports what is not served:
$missing"

named=$(grep -oE '(href|src)="/[^"]+"' "$page" | sed -E 's/^[a-z]+="(.*)"$/\1/')
for file in $named; do
  [ -s "$root$file" ] || fail "page-file-missing: $page names $file, which is absent or empty"
done

taken=$(sed -nE '1s#.*\["\./static(/[^"]+)"\].*#\1#p' <<<"$paths")
rm "$work/static$taken"
[ -n "$(missing_modules)" ] || fail "check-silent: $taken was taken away and tsc did not say so"
