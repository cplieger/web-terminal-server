#!/usr/bin/env bash
# scripts/assert-emit.sh fails the image build when the page asks for a file that is
# not served. A healthy build never takes its refusals, so each case plants a page and a
# tsc that says what the real one says; the real tsc is held to those words by the
# script itself, which takes a module away at the end of each build.

# SC2015: `[ cond ] && ok || no` cannot mis-fire, because lib.sh's ok/no return 0
# unconditionally by design.
# shellcheck disable=SC2015
set -u

# shellcheck source-path=SCRIPTDIR
. "$(dirname -- "$0")/lib.sh"
new_workdir >/dev/null

# Overridable so a red-check can point the test at a mutated copy.
ASSERT_EMIT="${WT_ASSERT_EMIT:-$REPO_ROOT/scripts/assert-emit.sh}"
[ -r "$ASSERT_EMIT" ] || {
  printf 'harness error: assert-emit.sh is not readable at %s\n' "$ASSERT_EMIT" >&2
  exit 1
}

mkdir -p "$WORK/static/vendor/lib-a"
printf 'body{}\n' >"$WORK/static/style.css"
printf 'import "lib-a";\n' >"$WORK/static/app.js"
printf 'export const a = 1;\n' >"$WORK/static/vendor/lib-a/a.js"
page() {
  printf '<link rel="stylesheet" href="/style.css">\n%s\n<script type="module" src="/app.js"></script>\n' "$1" >"$WORK/index.html"
}
MAP='<script type="importmap">
  {
    "imports": {
      "lib-a": "/vendor/lib-a/a.js"
    }
  }
</script>'

# A tsc that resolves the one import by the map it is given, as the real one does.
cat >"$WORK/tsc" <<'SH'
#!/usr/bin/env bash
dir=$(dirname "$2")
grep -qF '"lib-a": ["./static/vendor/lib-a/a.js"]' "$2" && [ -s "$dir/static/vendor/lib-a/a.js" ] && exit 0
printf "static/app.js(1,8): error TS2882: Cannot find module or type declarations for side-effect import of 'lib-a'.\n"
exit 2
SH
printf '#!/usr/bin/env bash\nexit 0\n' >"$WORK/tsc-silent"
chmod +x "$WORK/tsc" "$WORK/tsc-silent"

# try <tsc>: leaves the exit status in $rc and what was said in $err.
try() {
  err=$(bash "$ASSERT_EMIT" "$WORK/$1" "$WORK/index.html" "$WORK/static" 2>&1 >/dev/null)
  rc=$?
}
refused() {
  [ "$rc" -eq 1 ] && grep -qF "$1" <<<"$err" && ok "$2" || no "$2" "exit $rc, want 1 with $1: $err"
}

page "$MAP"
try tsc
[ "$rc" -eq 0 ] && ok "a page whose files are all served passes" || no "a whole page" "exit $rc, want 0: $err"

try tsc-silent
refused check-silent "a tsc that finds nothing missing is not believed"

page '<script>1</script>'
try tsc
refused importmap-empty "a page without an import map"

page "$MAP"
mv "$WORK/static/vendor/lib-a/a.js" "$WORK/a.js"
try tsc
refused "page-import-missing" "a module that is not served"
grep -qF "lib-a" <<<"$err" && ok "the refusal names the import" || no "the import's name" "$err"
mv "$WORK/a.js" "$WORK/static/vendor/lib-a/a.js"

: >"$WORK/static/style.css"
try tsc
refused "page-file-missing: $WORK/index.html names /style.css" "a stylesheet that is empty"

report
