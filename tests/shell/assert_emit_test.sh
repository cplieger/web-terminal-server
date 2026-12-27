#!/usr/bin/env bash
# scripts/assert-emit.sh gates the image build on the module graph the page
# loads. A healthy build never takes its refusal branches, so each case plants a
# page and a static tree and checks the exit status and the findings printed.

# SC2015: `[ cond ] && ok || no` cannot mis-fire, because lib.sh's ok/no return 0
# unconditionally by design.
# shellcheck disable=SC2015
set -u

# shellcheck source-path=SCRIPTDIR
. "$(dirname -- "$0")/lib.sh"
new_workdir >/dev/null
if [ ! -d "${WORK:-}" ]; then
  printf 'harness error: no scratch directory\n' >&2
  exit 1
fi

# Overridable so a red-check can point the test at a mutated /tmp copy.
ASSERT_EMIT="${WT_ASSERT_EMIT:-$REPO_ROOT/scripts/assert-emit.sh}"
if [ ! -r "$ASSERT_EMIT" ]; then
  printf 'harness error: assert-emit.sh is not readable at %s\n' "$ASSERT_EMIT" >&2
  exit 1
fi

page_html() {
  cat <<'HTML'
<script type="importmap">
  {
    "imports": {
      "lib-a": "/vendor/lib-a/a.js",
      "lib-b": "/vendor/lib-b/b.js"
    }
  }
</script>
<script
  type="module"
  src="/app.js"
></script>
HTML
}

# plant <case> <lib-b text>: a page mapping lib-a and lib-b and loading /app.js;
# an app.js importing lib-a over several lines, as a hand-written one may, and
# its sibling sib.js; a lib-a module importing lib-b; and a lib-b module holding
# the given text.
plant() {
  local dir=$WORK/$1
  mkdir -p "$dir/static/vendor/lib-a" "$dir/static/vendor/lib-b" || exit 1
  page_html >"$dir/index.html" || exit 1
  printf 'import {\n  a,\n} from "lib-a";\nimport { s } from "./sib.js";\n' >"$dir/static/app.js" || exit 1
  printf 'export const s = 1;\n' >"$dir/static/sib.js" || exit 1
  printf 'import "lib-b";\nexport const a = 1;\n' >"$dir/static/vendor/lib-a/a.js" || exit 1
  printf '%s\n' "$2" >"$dir/static/vendor/lib-b/b.js" || exit 1
}

# took <file> <text> [<gone text>]: a fixture edit took effect, since an edit
# that matched nothing would let its case pass without its input.
took() {
  if ! grep -qF -- "$2" "$1" || { [ $# -eq 3 ] && grep -qF -- "$3" "$1"; }; then
    printf 'harness error: a fixture edit did not take in %s\n' "$1" >&2
    exit 1
  fi
}

# run_case <case>: runs assert-emit.sh on the planted case, leaving its exit
# status in $rc and its stderr in $err.
run_case() {
  local dir=$WORK/$1
  err=$(bash "$ASSERT_EMIT" "$dir/index.html" "$dir/static" 2>&1 >/dev/null)
  rc=$?
}

passes() { # <case> <what>
  run_case "$1"
  [ "$rc" -eq 0 ] && [ -z "$err" ] \
    && ok "$2 passes" \
    || no "$2" "exit $rc, want 0 and no output: $err"
}

# refused <case> <code> <detail> <what>: the case, which plants one fault, exits
# 1 printing that one finding.
refused() {
  run_case "$1"
  [ "$rc" -eq 1 ] && [ "$(printf '%s\n' "$err" | wc -l)" -eq 1 ] \
    && printf '%s' "$err" | grep -qF "ERROR $2: $3" \
    && ok "$4 is refused as $2" \
    || no "$4" "exit $rc, want 1 with the one line \"$2: $3\": $err"
}

unmapped() { # <case> <module path under static> <specifier> <what>
  refused "$1" importmap-unmapped "$WORK/$1/static/$2 imports $3, which" "$4"
}

plant mapped 'export const b = 1;'
passes mapped "a page whose modules are all emitted and whose imports are all mapped"

plant comment 'import { x } from "unmapped"; // a trailing comment'
unmapped comment vendor/lib-b/b.js unmapped "an unmapped import followed by a comment"

plant attribute "import data from 'unmapped-json' with { type: \"json\" };"
unmapped attribute vendor/lib-b/b.js unmapped-json "an unmapped import with an import attribute"

plant reexport 'export * from "unmapped-reexport"'
unmapped reexport vendor/lib-b/b.js unmapped-reexport "an unmapped re-export with no semicolon"

plant sideeffect 'import "unmapped-side"'
unmapped sideeffect vendor/lib-b/b.js unmapped-side "an unmapped side-effect import with no semicolon"

plant dynamic 'const m = await import("unmapped-dynamic", { with: { type: "json" } });'
unmapped dynamic vendor/lib-b/b.js unmapped-dynamic "an unmapped dynamic import with an options argument"

plant wrapper 'import "imports";'
unmapped wrapper vendor/lib-b/b.js imports "an import of the map's \"imports\" wrapper name"

plant url 'import "https://example.com/x.js";'
unmapped url vendor/lib-b/b.js https://example.com/x.js "an unmapped URL import"

plant app 'export const b = 1;'
printf 'import "unmapped-app";\n' >>"$WORK/app/static/app.js" || exit 1
unmapped app app.js unmapped-app "an unmapped import in app.js"

plant multiline 'export const b = 1;'
printf 'export {\n  m,\n} from "unmapped-multiline";\n' >>"$WORK/multiline/static/app.js" || exit 1
unmapped multiline app.js unmapped-multiline "an unmapped re-export whose named list spans lines"

plant spaced 'export const b = 1;'
mkdir -p "$WORK/spaced/static/vendor/lib c" || exit 1
printf 'import "unmapped-spaced";\n' >"$WORK/spaced/static/vendor/lib c/c.js" || exit 1
printf 'import "./vendor/lib c/c.js";\n' >>"$WORK/spaced/static/app.js" || exit 1
unmapped spaced "vendor/lib c/c.js" unmapped-spaced "an unmapped import in a module whose path holds a space"

plant nested 'import "./nested/n.js";'
mkdir -p "$WORK/nested/static/vendor/lib-b/nested" || exit 1
printf 'import "unmapped-nested";\n' >"$WORK/nested/static/vendor/lib-b/nested/n.js" || exit 1
unmapped nested vendor/lib-b/nested/n.js unmapped-nested "an unmapped import in a module reached by a relative import"

plant forms 'import { a } from "/vendor/lib-a/a.js";
import "/vendor/lib-a/a.js";
import "./b.js?v=1";
import "../../../vendor/lib-a/a.js#x";
const m = await import("/vendor/lib-a/a.js");'
passes forms "absolute, query, fragment and above-root imports of emitted modules, resolved as a browser does,"

plant computed 'const p = import("./parts/" + name);
const t = loader.import("unmapped-method");
const u = obj._import("unmapped-underscore");'
passes computed "a computed import() and a method named import"

plant stale 'export const b = 1;'
printf 'import "unmapped-stale";\nimport "./gone.js";\n' >"$WORK/stale/static/old.js" || exit 1
passes stale "a module the page never loads, whatever it imports,"

plant pathkey 'export const b = 1;'
sed -i 's#"lib-a": "/vendor/lib-a/a.js",#&\n      "/vendor/alias.js": "/vendor/lib-a/a.js",#' "$WORK/pathkey/index.html" || exit 1
took "$WORK/pathkey/index.html" '"/vendor/alias.js": "/vendor/lib-a/a.js",'
passes pathkey "a page whose importmap key is itself a path"

plant datasrc 'export const b = 1;'
printf '<script type="module" data-src="/gone.js"></script>\n' >>"$WORK/datasrc/index.html" || exit 1
passes datasrc "a module script with only a data-src attribute"

plant absmissing 'import "/vendor/lib-a/gone.js";'
refused absmissing module-missing "$WORK/absmissing/static/vendor/lib-b/b.js loads /vendor/lib-a/gone.js but $WORK/absmissing/static/vendor/lib-a/gone.js is" "an absolute-path import of a module never emitted"

plant relmissing 'import { g } from "./gone.js?v=1";'
refused relmissing module-missing "$WORK/relmissing/static/vendor/lib-b/b.js loads ./gone.js?v=1 but $WORK/relmissing/static/vendor/lib-b/gone.js is" "a relative import with a query of a module never emitted"

plant dynmissing 'const m = await import("../lib-a/gone.js");'
refused dynmissing module-missing "$WORK/dynmissing/static/vendor/lib-b/b.js loads ../lib-a/gone.js but $WORK/dynmissing/static/vendor/lib-a/gone.js is" "a dynamic relative import of a module never emitted"

plant sibmissing 'export const b = 1;'
rm "$WORK/sibmissing/static/sib.js" || exit 1
refused sibmissing module-missing "$WORK/sibmissing/static/app.js loads ./sib.js but $WORK/sibmissing/static/sib.js is" "app.js importing a sibling that was never emitted"

plant targetabsent 'export const b = 1;'
sed -i 's#"lib-b": "/vendor/lib-b/b.js"#&,\n      "lib-c": "/vendor/lib-c/c.js"#' "$WORK/targetabsent/index.html" || exit 1
took "$WORK/targetabsent/index.html" '"lib-c": "/vendor/lib-c/c.js"'
refused targetabsent module-missing "the importmap in $WORK/targetabsent/index.html loads /vendor/lib-c/c.js but $WORK/targetabsent/static/vendor/lib-c/c.js is" "an importmap target that was never emitted"

plant targetempty 'export const b = 1;'
: >"$WORK/targetempty/static/vendor/lib-b/b.js" || exit 1
refused targetempty module-missing "the importmap in $WORK/targetempty/index.html loads /vendor/lib-b/b.js but $WORK/targetempty/static/vendor/lib-b/b.js is" "an importmap target emitted empty"

plant entrymissing 'export const b = 1;'
rm "$WORK/entrymissing/static/app.js" || exit 1
refused entrymissing module-missing "$WORK/entrymissing/index.html loads /app.js but $WORK/entrymissing/static/app.js is" "a module script the page loads that was never emitted"

plant relentry 'export const b = 1;'
printf '<script type="module" src="extra.js"></script>\n' >>"$WORK/relentry/index.html" || exit 1
refused relentry module-missing "$WORK/relentry/index.html loads extra.js but $WORK/relentry/static/extra.js is" "a module script with a relative src that was never emitted"

plant both 'import "unmapped-both";'
: >"$WORK/both/static/sib.js" || exit 1
run_case both
[ "$rc" -eq 1 ] && [ "$(printf '%s\n' "$err" | wc -l)" -eq 2 ] \
  && printf '%s' "$err" | grep -qF "ERROR importmap-unmapped: $WORK/both/static/vendor/lib-b/b.js imports unmapped-both, which" \
  && printf '%s' "$err" | grep -qF "ERROR module-missing: $WORK/both/static/app.js loads ./sib.js but" \
  && ok "every finding is reported before the exit, not only the first" \
  || no "two findings" "exit $rc, want 1 with both findings: $err"

plant nomap 'export const b = 1;'
printf '<script type="module" src="/app.js"></script>\n' >"$WORK/nomap/index.html" || exit 1
refused nomap importmap-empty "no module paths extracted from $WORK/nomap/index.html (" "a page with no importmap"

plant noentry 'export const b = 1;'
sed -i '/<script$/,$d' "$WORK/noentry/index.html" || exit 1
took "$WORK/noentry/index.html" '<script type="importmap">' 'type="module"'
refused noentry module-script-missing "$WORK/noentry/index.html loads no module script" "a page that loads no module script"

plant noimports 'export const b = 1;'
printf 'export const a = 1;\n' >"$WORK/noimports/static/vendor/lib-a/a.js" || exit 1
printf 'export const s = 1;\n' >"$WORK/noimports/static/app.js" || exit 1
refused noimports imports-empty "no import found in the modules $WORK/noimports/index.html loads;" "a graph in which no import is found"

run_case_args() {
  err=$(bash "$ASSERT_EMIT" "$@" 2>&1 >/dev/null)
  rc=$?
}
run_case_args "$WORK/mapped/index.html"
[ "$rc" -eq 2 ] && printf '%s' "$err" | grep -qF 'usage: assert-emit.sh <index.html> <static-root>' \
  && ok "one argument is refused with the usage line" \
  || no "one argument" "exit $rc, want 2 with the usage line: $err"

run_case_args "$WORK/no-such-page.html" "$WORK/mapped/static"
[ "$rc" -eq 1 ] && [ "$err" = "ERROR page-missing: $WORK/no-such-page.html" ] \
  && ok "a page that does not exist is refused as page-missing" \
  || no "missing page" "exit $rc, want 1 with page-missing alone: $err"

report
