#!/usr/bin/env bash
# scripts/assert-emit.sh gates the image build on the served page's module graph:
# every module the import map names is emitted, and every bare specifier an
# emitted vendor module imports is a key of that map. A healthy build never takes
# its refusal branches, so each case plants a page and a vendor tree and checks
# the exit status and the code it prints.

# SC2015: `[ cond ] && ok || no` cannot mis-fire, because lib.sh's ok/no return 0
# unconditionally by design.
# shellcheck disable=SC2015
set -u

# shellcheck source-path=SCRIPTDIR
. "$(dirname -- "$0")/lib.sh"
new_workdir >/dev/null

# Overridable so a red-check can point the test at a mutated /tmp copy.
ASSERT_EMIT="${WT_ASSERT_EMIT:-$REPO_ROOT/scripts/assert-emit.sh}"
if [ ! -r "$ASSERT_EMIT" ]; then
  printf 'harness error: assert-emit.sh is not readable at %s\n' "$ASSERT_EMIT" >&2
  exit 1
fi

# plant <case> <module text>: a page mapping lib-a and lib-b, a lib-a module
# importing lib-b, and a lib-b module holding the given text. lib-a's
# mapped import keeps the extraction non-empty, so a missed line passes.
plant() {
  local dir=$WORK/$1
  mkdir -p "$dir/static/vendor/lib-a" "$dir/static/vendor/lib-b"
  cat >"$dir/index.html" <<'HTML'
<script type="importmap">
  {
    "imports": {
      "lib-a": "/vendor/lib-a/a.js",
      "lib-b": "/vendor/lib-b/b.js"
    }
  }
</script>
HTML
  printf 'import { b } from "lib-b";\n' >"$dir/static/vendor/lib-a/a.js"
  printf '%s\n' "$2" >"$dir/static/vendor/lib-b/b.js"
}

# run_case <case>: runs assert-emit.sh on the planted case, leaving its exit
# status in $rc and its stderr in $err.
run_case() {
  local dir=$WORK/$1
  err=$(bash "$ASSERT_EMIT" "$dir/index.html" "$dir/static" 2>&1 >/dev/null)
  rc=$?
}

# refused <case> <specifier> <what>: the case exits 1 naming the specifier.
refused() {
  run_case "$1"
  [ "$rc" -eq 1 ] && printf '%s' "$err" | grep -qF "importmap-unmapped: a vendored module imports $2," \
    && ok "$3 is refused as importmap-unmapped" \
    || no "$3" "exit $rc, want 1 naming $2: $err"
}

plant mapped 'import { a } from "lib-a"; // the mapped sibling'
run_case mapped
[ "$rc" -eq 0 ] \
  && ok "a page whose modules import only mapped specifiers passes" \
  || no "mapped page" "exit $rc, want 0: $err"

plant comment 'import { x } from "unmapped"; // a trailing comment'
refused comment unmapped "an unmapped import followed by a comment"

plant attribute "import data from 'unmapped-json' with { type: \"json\" };"
refused attribute unmapped-json "an unmapped import with an import attribute"

plant reexport 'export * from "unmapped-reexport"'
refused reexport unmapped-reexport "an unmapped re-export with no semicolon"

plant sideeffect 'import "unmapped-side"'
refused sideeffect unmapped-side "an unmapped side-effect import with no semicolon"

plant dynamic 'const m = await import("unmapped-dynamic", { with: { type: "json" } });'
refused dynamic unmapped-dynamic "an unmapped dynamic import with an options argument"

plant wrapper 'import "imports";'
refused wrapper imports "an import of the map's \"imports\" wrapper name"

plant absolute 'import { a } from "/vendor/lib-a/a.js";
import "/vendor/lib-a/a.js";
const m = await import("/vendor/lib-a/a.js");'
run_case absolute
[ "$rc" -eq 0 ] \
  && ok "an absolute-path import in any form is not taken for a bare specifier" \
  || no "absolute-path import" "exit $rc, want 0: $err"

report
