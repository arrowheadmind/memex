#!/usr/bin/env bash
# go-lint-test.sh: scripts/go-lint.sh on a throwaway Go module with this repository's own
# .golangci.yml and a baseline written by hand. Each check is one line; the last says `go-lint: ok`.
#
#   a function at the limit passes, and an old one at its row's number, moved to another file of its
#   package too;
#   an old one past its number fails; one below it, or under the limit, fails until --lower;
#   a new function over the statements' limit fails, in a test file too, and so does one over the
#   complexity's limit and one over the nesting's; two findings on one line are both printed;
#   a method's row has its type and an external test package its own rows; nestif's number is the
#   function's sum; from funlen's lines to statements is growth, the other way a shrink;
#   --lower leaves a grown or new function alone and still fails; --print changes no file;
#   run as a hook runs it, from a linked worktree with GIT_DIR exported, it reads that worktree;
#   a missing or malformed baseline, code that does not parse, a linter that fails, or whose answer
#   is no report: each fails and says why.
set -euo pipefail
# This test may itself run from a hook: never act on the caller's repository.
# shellcheck disable=SC2046 # one word per variable name is the point
unset $(git rev-parse --local-env-vars)
here=$(cd "$(dirname "$0")" && pwd)
script=$here/go-lint.sh
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GOLANGCI_LINT_CACHE=$w/cache

fail() { echo "FAIL: $*" >&2; exit 1; }
ok() { echo "ok: $*"; }
lint() { (cd "$1" && bash "$script" "${@:2}") >"$w/out" 2>&1; }
passes() { lint "${@:2}" || fail "$1: refused: $(cat "$w/out")"; ok "$1: passes"; }
says() { # says WHAT WANT...: the last run's output has each WANT
  local what=$1 want
  for want in "${@:2}"; do
    grep -qF -- "$want" "$w/out" || fail "$what: the output does not say \"$want\": $(cat "$w/out")"
    ok "$what: $(grep -m1 -F -- "$want" "$w/out")"
  done
}
refused() { # refused WHAT WANT...: the check refuses the module, and the output has each WANT
  ! lint "$r" || fail "$1: not refused: $(cat "$w/out")"
  says "$@"
}
statements() { for ((i = 0; i < $1; i++)); do echo "	println($i)"; done; }
ands() { printf 'a'; for ((i = 0; i < $1; i++)); do printf ' && a'; done; }
func() { echo "func $1 {"; statements "$2"; echo "}"; }           # func SIGNATURE STATEMENTS
long() { echo "func $1 {"; printf '%*s' "$2" "" | tr ' ' '\n'; echo "}"; } # long SIGNATURE LINES
nests() { echo "func Nests(a bool) {"; for ((n = 0; n < $1; n++)); do echo "	if a { if a { if a { if a { println() } } } }"; done; echo "}"; }
fresh() { rm -f "$r"/*.go; : >"$b"; }                             # no code, no rows
code() { { echo "package ${2:-p}"; cat; } >"$r/$1"; }             # code FILE [PACKAGE] <GO
rows() { printf '%s\t%s\t%s\t%s\t%s\n' "$@" >"$b"; }              # rows PACKAGE FUNCTION LINTER NUMBER UNIT ...
holds() { # holds WHAT PACKAGE FUNCTION ...: the baseline is these rows
  printf '%s\t%s\t%s\t%s\t%s\n' "${@:2}" | cmp -s - "$b" || fail "$1: the baseline is: $(cat "$b")"
  ok "$1: the baseline is as expected"
}

module() { # module DIR: the part's own module, r, with its baseline, b
  w=$1 r=$1/repo b=$1/repo/.golangci-baseline.tsv
  git init -q -b main "$r"
  printf 'module throwaway\n\ngo 1.26\n' >"$r/go.mod"
  cp "$here/../.golangci.yml" "$r/"
  fresh
}

# An old function: at its number, moved, grown, shrunk, under the limit.
old_functions() {
  rows . Old funlen 43 statements
  code old.go < <(func "Old()" 43; func "At()" 40)
  passes "an old function at its number, and one at the limit" "$r"
  mv "$r/old.go" "$r/moved.go"
  passes "the old function moved to another file of its package" "$r"
  holds "after the move" . Old funlen 43 statements
  code moved.go < <(func "Old()" 44)
  refused "an old function past its number" "Function 'Old' has too many statements (44 > 40) (funlen)" \
    "Old: funlen 44 statements, its row says 43 statements"
  code moved.go < <(func "Old()" 42)
  refused "an old function below its number" "Old: funlen 42 statements, its row says 43 statements: run scripts/go-lint.sh --lower"
  passes "--lower" "$r" --lower
  holds "after --lower" . Old funlen 42 statements
  passes "the check after --lower" "$r"
  code moved.go < <(func "Old()" 40)
  refused "an old function under the limit" "Old: funlen within the limit, its row says 42 statements: run scripts/go-lint.sh --lower"
  passes "--lower" "$r" --lower
  [[ ! -s $b ]] || fail "the row is still there: $(cat "$b")"
  passes "the check after the row is gone" "$r"
}

# New functions.
new_functions() {
  code over.go < <(func "Over()" 41)
  refused "a new function of 41 statements" "Function 'Over' has too many statements (41 > 40) (funlen)" "Over: funlen 41 statements, and it has no row"
  fresh; code over_test.go < <(echo 'import "testing"'; func "TestOver(t *testing.T)" 41)
  refused "a new test of 41 statements" "Function 'TestOver' has too many statements (41 > 40) (funlen)"
  fresh; code complex.go < <(echo "func Complex(a bool) bool { return $(ands 30) }")
  refused "a new function of complexity 31" "cyclomatic complexity 31 of func \`Complex\` is high (> 30) (gocyclo)"
  fresh; code nested.go < <(nests 1)
  refused "a new function with deep nesting" "has complex nested blocks (complexity: 6) (nestif)"
  fresh; code both.go < <(echo "func Both(a bool) {"; statements 40; echo "	println($(ands 30))"; echo "}")
  refused "two findings on one line" "both.go:2:6: Function 'Both' has too many" "both.go:2:1: cyclomatic"
}

# What a row's function and number are.
what_a_row_is() {
  code fill.go < <(echo "type A struct{}"; echo "type B[T any] struct{}"; func "(A) fill()" 41; func "(b *B[T]) fill()" 43; func "Same()" 41)
  code fill_test.go p_test < <(func "Same()" 42)
  rows . A.fill funlen 41 statements . B.fill funlen 43 statements . Same funlen 41 statements ._test Same funlen 42 statements
  passes "two methods of one name, and one name in the package and its external test" "$r"
  sed -i 's/^func (A) fill() {$/&println()/' "$r/fill.go"
  refused "one of the two methods grown" "A.fill: funlen 42 statements, its row says 41 statements"
  fresh; rows . Nests nestif 12 complexity; code nests.go < <(nests 2)
  passes "a function with two nestif findings" "$r"
  code nests.go < <(nests 3)
  refused "a third nestif finding" "Nests: nestif 18 complexity, its row says 12 complexity"
  fresh; rows . Long funlen 70 lines; code long.go < <(func "Long()" 41)
  refused "funlen from 70 lines to 41 statements" "Long: funlen 41 statements, its row says 70 lines"
  ! grep -qF -- --lower "$w/out" || fail "growth asks for --lower: $(cat "$w/out")"
  rows . Long funlen 41 statements; code long.go < <(long "Long()" 70)
  refused "funlen from 41 statements to 70 lines" "Long: funlen 70 lines, its row says 41 statements: run scripts/go-lint.sh --lower"
  passes "--lower" "$r" --lower
  holds "after --lower" . Long funlen 70 lines
}

# --lower never raises or adds; --print writes to stdout only.
lower_and_print() {
  code long.go < <(long "Long()" 70)
  code mixed.go < <(func "Grown()" 43; func "New()" 41; func "Shrunk()" 42)
  rows . Grown funlen 42 statements . Long funlen 70 lines . Shrunk funlen 45 statements
  ! lint "$r" --lower || fail "--lower passes with a grown function"
  says "--lower with a grown function and a new one" "Grown: funlen 43 statements, its row says 42 statements" "New: funlen 41 statements, and it has no row"
  holds "only the shrunk row is lowered" . Grown funlen 42 statements . Long funlen 70 lines . Shrunk funlen 42 statements
  refused "the check after it" "Grown: funlen 43 statements, its row says 42 statements"
  rm "$b"
  refused "no baseline file" "there is no .golangci-baseline.tsv"
  (cd "$r" && bash "$script" --print) >"$w/rows"
  [[ ! -e $b ]] || fail "--print wrote the baseline"
  cp "$w/rows" "$b"
  holds "--print" . Grown funlen 43 statements . Long funlen 70 lines . New funlen 41 statements . Shrunk funlen 42 statements
  passes "the check on the rows of --print" "$r"
  head -n1 "$w/rows" >>"$b"
  refused "a row twice" "line 5: out of order or twice"
  rows . Grown funlen x statements
  refused "a row with no number" "line 1: not a row"
}

# As a hook: over.go is in the linked worktree only; the main checkout is clean.
from_a_hook() {
  code at.go < <(func "At()" 40)
  git -C "$r" add -A && git -C "$r" commit -qm base
  git -C "$r" worktree add -q -b new "$w/wt"
  { echo "package p"; func "Over()" 41; } >"$w/wt/over.go"
  GIT_DIR=$(git -C "$w/wt" rev-parse --absolute-git-dir)
  export GIT_DIR GIT_INDEX_FILE=$GIT_DIR/index
  ! lint "$w/wt" || fail "from a hook in a linked worktree: not refused"
  says "from a hook in a linked worktree" "Function 'Over' has too many statements"
  passes "with that GIT_DIR, from the main checkout" "$r"
  unset GIT_DIR GIT_INDEX_FILE
}

# No answer is never read as no findings.
no_answer() {
  code bad.go <<<"func Bad( {"
  refused "a file that does not parse" "bad.go:2" "(typecheck)"
  fresh; mkdir "$w/bin"
  fake() { printf '#!/bin/sh\necho '\''%s'\''\nexit %s\n' "$1" "$2" >"$w/bin/golangci-lint"; chmod +x "$w/bin/golangci-lint"; }
  PATH=$w/bin:$PATH
  fake '{"Issues":[{"FromLinter":"funlen"}],"Report":{}}' 3; refused "golangci-lint failed" "golangci-lint: exit status 3"
  fake '{"Issues":[],"Report":{}}' 1; refused "exit 1 with no finding" "golangci-lint: exit status 1 with 0 findings"
  fake 'all good' 0; refused "an answer that is not JSON" "golangci-lint's output is not its JSON report"
  fake '{}' 0; refused "JSON that is no report" "golangci-lint's output is not its JSON report"
}

# Each part in its own module, at the same time.
parts=(old_functions new_functions what_a_row_is lower_and_print from_a_hook no_answer)
pids=()
for part in "${parts[@]}"; do
  mkdir "$w/$part"
  (trap - EXIT; module "$w/$part"; "$part") >"$w/$part.log" 2>&1 &
  pids+=($!)
done
failed=0
for i in "${!parts[@]}"; do
  wait "${pids[$i]}" || failed=1
  cat "$w/${parts[$i]}.log"
done
((failed == 0)) || fail "see the lines above"
echo "go-lint: ok"
