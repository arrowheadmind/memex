#!/usr/bin/env bash
# go-lint.sh: golangci-lint with .golangci.yml's function rules, against .golangci-baseline.tsv:
# the functions that were over a limit when the rules came, with their numbers. A new function over
# a limit fails, and so does an old one above its row. One below its row fails until --lower, so
# the list only shrinks. The comparing is cmd/go-lint-baseline. Run from inside the checkout.
#
#   --lower   lower the rows that are too high and remove those no longer needed; never raises or
#             adds one. Commit the file with the change that made the function shorter.
#   --print   today's rows on stdout; changes no file
#
# A function renamed or moved to another package is a new one. A row raised by hand passes, and
# shows in the diff. Exit 0, or not 0 with the findings or the reason.
set -euo pipefail
# A hook exports GIT_DIR: the repository read is the one we stand in.
# shellcheck disable=SC2046 # one word per variable name is the point
unset $(git rev-parse --local-env-vars)
program=$(cd "$(dirname "$0")/../cmd/go-lint-baseline" && pwd)/main.go
cd "$(git rev-parse --show-toplevel)"
go run "$program" "$@"
