#!/usr/bin/env bash
# lint-test.sh: scripts/lint.sh from its command line, each case in a throwaway repository with a
# baseline written by hand. Run in the dev shell. The last line says `lint: ok`.
set -euo pipefail
# This test may itself run from a hook: never act on the caller's repository.
# shellcheck disable=SC2046 # one word per variable name is the point
unset $(git rev-parse --local-env-vars)
script=$(cd "$(dirname "$0")" && pwd)/lint.sh
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1

sh=$'#!/bin/sh\n' py='import os' unused='{ b, c }: { inherit (b) a; }'
# In two words, or lint.sh would refuse this file for the comment it looks for.
off='disable=all'
row() { printf '%s\t%s\t%s\n' "$@"; } # row FILE RULE COUNT ...

# try DIR NAME pass|fail WORDS BASELINE [ARGUMENT...]: runs lint.sh in DIR, WORDS must be in the
# output. BASELINE "none": no file; "keep": the one that is there.
try() {
  local r=$1 name=$2 want=$3 words=$4 got=fail
  case $5 in
  none) rm -f "$r/.lint-baseline" ;;
  keep) ;;
  *) printf '%s' "${5:+$5$'\n'}" >"$r/.lint-baseline" ;;
  esac
  if (cd "$r" && bash "$script" "${@:6}") >"$r.out" 2>&1; then got=pass; fi
  if [ "$got" = "$want" ] && grep -qF -- "$words" "$r.out"; then
    echo "ok: $name"
  else
    echo "FAIL: $name: wanted $want with \"$words\", got $got: $(cat "$r.out")"
    return 1
  fi
}

# expect NAME pass|fail WORDS BASELINE [FILE TEXT]...: a repository of these files, in its own
# process; the results are read at the end.
n=0 pids=()
expect() {
  local r=$w/$((n += 1)) name=$1 want=$2 words=$3 baseline=$4
  git init -q "$r"
  shift 4
  while (($#)); do
    mkdir -p "$(dirname "$r/$1")"
    printf '%s\n' "$2" >"$r/$1"
    shift 2
  done
  try "$r" "$name" "$want" "$words" "$baseline" >"$r.log" &
  pids+=($!)
}

expect "nothing found, an empty baseline" pass "" "" a.nix '{ }' a.sh "${sh}ls" a.py 'print(1)'
expect "ruff, no row" fail "a.py:1: F401" "" a.py "$py"
expect "ruff's function rules, no row" fail "a.py:1: PLR0913" "" a.py 'def f(a, b, c, d, e, g): return a'
expect "shellcheck, no row" fail "a.sh:2: SC2086" "" a.sh "${sh}ls \$1"
expect "statix, no row" fail "a.nix:1: W08" "" a.nix '{ a = (1); }'
expect "deadnix, no row" fail "a.nix:1: Unused lambda pattern: c" "" a.nix "$unused"
expect "findings at their rows" pass "" \
  "$(row a.nix 'Unused lambda pattern' 1 a.py F401 1 a.sh SC2086 1)" \
  a.nix "$unused" a.py "$py" a.sh "${sh}ls \$1"
expect "a finding above its row" fail "a.py: F401: 2 found, 1 allowed" "$(row a.py F401 1)" a.py "$py"$'\nimport re'
expect "a finding below its row" fail "a.py: F401: 1 found, 2 allowed: run scripts/lint.sh --lower" "$(row a.py F401 2)" a.py "$py"
expect "a row whose finding is gone" fail "a.py: F401: 0 found, 1 allowed" "$(row a.py F401 1)" a.py 'print(1)'
expect "no baseline" fail "there is no .lint-baseline" none
expect "a malformed row" fail "line 1: not a row" "$(row a.py F401 x)"
expect "a row twice" fail "line 2: not a row" "$(row a.py F401 1 a.py F401 1)" a.py "$py"
expect "a script with no suffix" fail "tool:2: SC2086" "" tool "${sh}ls \$1"
expect "a Python script with no suffix" fail "tool:2: F401" "" tool $'#!/usr/bin/env python3\n'"$py"
expect "a conformance fixture is not read" pass "" "" conformance/cases/1/a.sh "${sh}ls \$1" conformance/cases/1/a.py "$py"
expect "a noqa comment" fail "a.py:1: F401" "" a.py "$py  # noqa"
expect "a ruff.toml that turns a rule off" fail "a.py:1: F401" "" a.py "$py" ruff.toml 'lint.ignore = ["F401"]'
expect "a statix.toml that turns a rule off" fail "a.nix:1: W08" "" a.nix '{ a = (1); }' statix.toml 'disabled = ["useless_parens"]'
expect "a .shellcheckrc that turns a rule off" fail "a.sh:2: SC2086" "" a.sh "${sh}ls \$1" .shellcheckrc 'disable=SC2086'
expect "a deadnix skip comment" fail "a.nix:1:# deadnix: skip" "" a.nix $'# deadnix: skip\n'"$unused"
expect "shellcheck turned off whole" fail "a.sh:2:# shellcheck $off" "" a.sh "$sh# shellcheck $off"$'\nls $1'
expect "one shellcheck rule turned off" pass "" "" a.sh "$sh"$'# shellcheck disable=SC2086\nls $1'
expect "Python that does not parse" fail "a.py:1: does not parse" "$(row a.py 'does not parse' 1)" a.py 'def ('
expect "shell that does not parse" fail "a.sh:2: does not parse" "$(row a.sh 'does not parse' 1)" a.sh "${sh}if"
expect "Nix that does not parse" fail "a.nix:1: does not parse" "$(row a.nix 'does not parse' 1)" a.nix '{ a = ; '

# --lower lowers and removes rows, never raises or adds one; --print changes no file.
lower_and_print() {
  local r=$w/lower
  git init -q "$r"
  printf '%s\n' "$py" >"$r/a.py"
  printf '%s\n' "$py" 'import re' >"$r/b.py"
  try "$r" "--lower with a grown file" fail "b.py: F401: 2 found, 1 allowed" "$(row a.py F401 3 b.py F401 1 c.py F401 1)" --lower
  diff <(row a.py F401 1 b.py F401 1) "$r/.lint-baseline"
  try "$r" "--print" pass "$(row b.py F401 2)" keep --print
  diff <(row a.py F401 1 b.py F401 1) "$r/.lint-baseline"
  cp "$r.out" "$r/.lint-baseline"
  try "$r" "the check on the rows of --print" pass "" keep
  try "$r" "an unknown argument" fail "usage" keep --raise
}

# A linter that fails is never read as no findings.
broken_linters() {
  local r=$w/broken tool
  git init -q "$r"
  printf '%s\n' "$py" >"$r/a.py"
  printf '%s\n' "$sh" >"$r/a.sh"
  printf '{ }\n' >"$r/a.nix"
  mkdir "$w/bin"
  for tool in ruff shellcheck statix deadnix; do
    printf '#!/bin/sh\necho broken >&2\nexit 3\n' >"$w/bin/$tool"
    chmod +x "$w/bin/$tool"
    PATH=$w/bin:$PATH try "$r" "$tool fails" fail "lint.sh: $tool failed" "$(row a.py F401 1)"
    rm "$w/bin/$tool"
  done
}

for part in lower_and_print broken_linters; do
  (trap - EXIT; "$part") >"$w/$part.log" 2>&1 &
  pids+=($!)
done
failed=0
for pid in "${pids[@]}"; do wait "$pid" || failed=1; done
cat "$w"/*.log
((failed == 0)) || { echo "lint: see the FAIL lines above" >&2; exit 1; }
echo "lint: ok"
