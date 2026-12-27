#!/usr/bin/env bash
# Build-time check that the module graph the page loads was emitted. From the
# page's module scripts (a double-quoted src) and importmap targets it follows
# import lines as tsc prints them (one statement per line), the `} from` closer
# of a hand-written named list, and import() of one string literal: a relative
# or root-absolute reference must name a present, non-empty file, and any other
# specifier an "imports" key (scopes are not read). It prints every finding,
# then exits 1. It does not parse the map as JSON; the unit tests do.
# Usage: assert-emit.sh <index.html> <static-root>
set -euo pipefail

[ $# -eq 2 ] || {
  printf 'usage: assert-emit.sh <index.html> <static-root>\n' >&2
  exit 2
}
page=$1
root=${2%/}

[ -f "$page" ] || {
  printf 'ERROR page-missing: %s\n' "$page" >&2
  exit 1
}

# Each mapping sits on its own line as "specifier": "/path".
map=$(sed -n '/<script type="importmap">/,/<\/script>/p' "$page")
keys=$(sed -n 's/^[[:space:]]*"\([^"]*\)":[[:space:]]*"\/.*/\1/p' <<<"$map")
targets=$(sed -n 's/^[[:space:]]*"[^"]*":[[:space:]]*"\(\/[^"]*\)".*/\1/p' <<<"$map")
if [ -z "$targets" ]; then
  printf 'ERROR importmap-empty: no module paths extracted from %s (the extraction is broken, or the page lost its importmap)\n' "$page" >&2
  exit 1
fi
# A module script's attributes may span lines.
entries=$(tr '\n' ' ' <"$page" \
  | { grep -o '<script[^>]*type="module"[^>]*>' || [ $? -eq 1 ]; } \
  | { grep -o '[[:space:]]src="[^"]*"' || [ $? -eq 1 ]; } \
  | sed 's/^[[:space:]]src="//; s/"$//')
if [ -z "$entries" ]; then
  printf 'ERROR module-script-missing: %s loads no module script by src\n' "$page" >&2
  exit 1
fi

# resolve <importer path> <reference>: the path a browser requests from the
# page's origin, so a query or fragment is dropped and ".." stops at the root.
resolve() {
  local path seg segs out=()
  case $2 in
    /*) path=$2 ;;
    *) path=${1%/*}/$2 ;;
  esac
  IFS=/ read -ra segs <<<"${path%%[?#]*}"
  for seg in "${segs[@]}"; do
    case $seg in
      '' | .) ;;
      ..) [ ${#out[@]} -eq 0 ] || unset 'out[-1]' ;;
      *) out+=("$seg") ;;
    esac
  done
  local IFS=/
  printf '/%s\n' "${out[*]}"
}

status=0
declare -A seen=()
queue=()
visit() { # <path> <who loads it> <reference>
  [ -z "${seen[$1]+x}" ] || return 0
  seen[$1]=1
  if [ -f "$root$1" ] && [ -s "$root$1" ]; then
    queue+=("$1")
  else
    printf 'ERROR module-missing: %s loads %s but %s is absent or empty\n' "$2" "$3" "$root$1" >&2
    status=1
  fi
}
while IFS= read -r e; do
  visit "$(resolve / "$e")" "$page" "$e"
done <<<"$entries"
while IFS= read -r t; do
  visit "$(resolve / "$t")" "the importmap in $page" "$t"
done <<<"$targets"

q=\"\'
static_re="s/^(import|export)\\b[^$q]*\\bfrom [$q]([^$q]+)[$q].*\$/\\2/p; s/^import [$q]([^$q]+)[$q].*\$/\\1/p; s/^\\}[[:space:]]*from [$q]([^$q]+)[$q].*\$/\\1/p"
dynamic_re="(^|[^.[:alnum:]_\$])import\\([[:space:]]*[$q][^$q]+[$q][[:space:]]*[,)]"
specifiers() { # <file>
  sed -nE "$static_re" "$1" \
    && { grep -oE "$dynamic_re" "$1" || [ $? -eq 1 ]; } \
    | sed -E "s/^.*import\\([[:space:]]*[$q]//; s/[$q][[:space:]]*[,)]\$//"
}

found=0
i=0
while [ "$i" -lt "${#queue[@]}" ]; do
  p=${queue[$i]}
  i=$((i + 1))
  specs=$(specifiers "$root$p" | sort -u)
  while IFS= read -r s; do
    [ -n "$s" ] || continue
    found=1
    case $s in
      ./* | ../* | /[!/]*) visit "$(resolve "$p" "$s")" "$root$p" "$s" ;;
      *)
        if ! grep -qxF -- "$s" <<<"$keys"; then
          printf 'ERROR importmap-unmapped: %s imports %s, which the importmap in %s does not map\n' "$root$p" "$s" "$page" >&2
          status=1
        fi
        ;;
    esac
  done <<<"$specs"
done
if [ "$found" -eq 0 ]; then
  printf 'ERROR imports-empty: no import found in the modules %s loads; the page always imports its libraries, so the import lines changed form or the extraction broke\n' "$page" >&2
  exit 1
fi
exit "$status"
