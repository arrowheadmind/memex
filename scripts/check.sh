#!/usr/bin/env bash
# check.sh: every check CI runs (IMPLEMENTATION.md, "Checks in CI"), in order:
# gofmt, go vet, golangci-lint's function rules over .golangci-baseline.tsv (scripts/go-lint-test.sh,
# then scripts/go-lint.sh), ruff, shellcheck, statix and deadnix over .lint-baseline
# (scripts/lint-test.sh, then scripts/lint.sh), item-number over .item-number-baseline, go test,
# go build, then the conformance runner against the built binary.
# Needs go, git and the linters on PATH (`nix develop -c scripts/check.sh` has them).
# item-number is a command of the operator's machines that no package here provides: without it
# that check is left out with a note, and in CI (the variable CI is set) it fails.
set -eu
cd "$(dirname "$0")/.."

unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
  printf 'gofmt: these files need formatting:\n%s\n' "$unformatted" >&2
  exit 1
fi
go vet ./...

if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  command -v golangci-lint >/dev/null || {
    echo "check.sh: golangci-lint is not on PATH: run nix develop -c scripts/check.sh" >&2
    exit 1
  }
  bash scripts/go-lint-test.sh
  bash scripts/go-lint.sh
  bash scripts/lint-test.sh
  bash scripts/lint.sh
else
  echo "linters: not a git checkout, the function rules, Python, shell and Nix not checked"
fi
if command -v item-number >/dev/null; then
  item-number
elif [ -n "${CI:-}" ]; then
  echo "check.sh: item-number is not on PATH, and CI needs it" >&2
  exit 1
else
  echo "item-number: not checked: the command is not on PATH (it is on the operator's machines; CI runs it)"
fi

go test ./...
go build -o memex ./cmd/memex
go run ./conformance/runner --memex ./memex

# Every conformance fixture file must be tracked, ignored ones included: a case's own
# store/.gitignore can hide files from `git add`, and a clean clone would then run a different
# case. Skipped with a note when this is not a git checkout (an archive copy).
if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  untracked=$(git ls-files --others --exclude-standard conformance/cases)
  ignored=$(git ls-files --others --ignored --exclude-standard conformance/cases)
  if [ -n "$untracked$ignored" ]; then
    printf 'conformance: untracked fixture files (use git add -f):\n%s\n%s\n' "$untracked" "$ignored" >&2
    exit 1
  fi
else
  echo "conformance: not a git checkout, fixture tracking not checked"
fi
