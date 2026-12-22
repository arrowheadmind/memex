#!/usr/bin/env bash
# lint.sh: ruff (its default rules and its function rules), shellcheck, statix and deadnix over this
# checkout's Python, shell and Nix, against .lint-baseline: a row for each file and rule that had
# findings when the linters came, with their count. A finding over its row fails, and so does a row
# over its findings until --lower, so the list only shrinks. Run it in the dev shell.
#
#   --lower   lower the rows that are too high and remove those no longer needed; never raises or
#             adds one. Commit the file with the change that took the findings out.
#   --print   today's rows on stdout; changes no file
#
# conformance/ is not read: its scripts and Nix files are stores' contents, compared byte by byte.
# A file renamed is a new one. Exit 0, or not 0 with the findings or the reason.
set -euo pipefail
# A hook exports GIT_DIR: the repository read is the one we stand in.
# shellcheck disable=SC2046 # one word per variable name is the point
unset $(git rev-parse --local-env-vars) SHELLCHECK_OPTS
cd "$(git rev-parse --show-toplevel)"
baseline=.lint-baseline

die() { echo "lint.sh: $*" >&2; exit 1; }

mode=${1:-check}
case $#:$mode in
0:check | 1:--lower | 1:--print) ;;
*) die "usage: scripts/lint.sh [--lower | --print]" ;;
esac
for tool in ruff shellcheck statix deadnix jq; do
  command -v "$tool" >/dev/null || die "$tool is not on PATH: run nix develop -c scripts/lint.sh"
done

w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT

# By suffix, or by the #! line of a file that has none.
python=() shell=() nix=()
git ls-files -z --cached --others --exclude-standard -- . ':!conformance/' | sort -zu >"$w/files"
while IFS= read -r -d '' file; do
  [[ -f $file && ! -L $file ]] || continue
  first=
  [[ ${file##*/} == *.* ]] || IFS= read -r first <"$file" || true
  case $file:$first in
  *.py: | *:'#!'*python*) python+=("$file") ;;
  *.sh: | *:'#!'*[/\ ]sh* | *:'#!'*[/\ ]bash*) shell+=("$file") ;;
  *.nix:) nix+=("$file") ;;
  esac
done <"$w/files"

# These comments hide findings and the linters have no switch against them. A shellcheck comment
# that names single codes is the way through for a false alarm; but SC1071 to SC1073 say that a
# file could not be read.
no_way_round() { # no_way_round PATTERN FILE...
  local rc=0
  grep -nHE -- "$@" /dev/null >&2 || rc=$?
  ((rc == 1)) || die "such a comment hides findings: take it out"
}
no_way_round '#[[:space:]]*shellcheck[[:space:]](.*[[:space:]])?disable=[^[:space:]]*(all|-|107[123])' "${shell[@]}"
no_way_round 'deadnix: skip' "${nix[@]}"

# answer TOOL HIGHEST COMMAND...: its output to $w/TOOL. An exit status over HIGHEST, or a word on
# stderr, is no answer: statix and deadnix exit 0 on a file they cannot read.
answer() {
  local tool=$1 highest=$2 rc=0
  shift 2
  "$@" >>"$w/$tool" 2>"$w/stderr" || rc=$?
  if ((rc > highest)) || [[ -s $w/stderr ]]; then
    cat "$w/stderr" >&2
    die "$tool failed (exit $rc)"
  fi
}

# Each linter without the settings a file in the tree could give it, and ruff without noqa.
touch "$w"/{ruff,shellcheck,statix,deadnix}
if ((${#python[@]})); then
  answer ruff 1 ruff check --quiet --isolated --no-cache --ignore-noqa \
    --extend-select C901,PLR0912,PLR0913,PLR0915 --output-format json -- "${python[@]}"
fi
((${#shell[@]} == 0)) || answer shellcheck 1 shellcheck --norc --format json -- "${shell[@]}"
for file in "${nix[@]}"; do
  answer statix 1 statix check --config /dev/null --format json "$file"
  answer deadnix 0 deadnix --output-format json "$file"
done

# One line for each finding: file, rule, line, message.
{
  jq -r --arg root "$PWD/" '.[] | [(.filename | ltrimstr($root)),
    (if .code == null or .code == "invalid-syntax" then "does not parse" else .code end),
    .location.row, .message] | @tsv' "$w/ruff" &&
    jq -r '.[] | [.file, (if .code >= 1071 and .code <= 1073 then "does not parse" else "SC\(.code)" end),
      .line, .message] | @tsv' "$w/shellcheck" &&
    jq -r '.file as $file | .report[] | [$file,
      (if .code == 0 then "does not parse" elif .code < 10 then "W0\(.code)" else "W\(.code)" end),
      .diagnostics[0].at.from.line, .diagnostics[0].message] | @tsv' "$w/statix" &&
    jq -r '.file as $file | .results[] | [$file,
      (if .line then .message | sub(": [^:]*$"; "") else "does not parse" end),
      .line // 1, (if .line then .message | sub("^[^:]*: "; "") else .message end)] | @tsv' "$w/deadnix"
} >"$w/unsorted" || die "a linter's output cannot be read"
LC_ALL=C sort -t $'\t' -k1,2 -k3,3n "$w/unsorted" >"$w/found"

# A linter reads nothing more in such a file, so no row can hold it.
if awk -F'\t' '$2 == "does not parse" { print $1 ":" $3 ": " $2 ": " $4; bad = 1 } END { exit !bad }' "$w/found" >&2; then
  exit 1
fi

if [[ $mode == --print ]]; then
  cut -f1,2 "$w/found" | uniq -c | sed -E 's/^ *([0-9]+) (.*)$/\2\t\1/'
  exit
fi

[[ -f $baseline ]] || die "there is no $baseline"
awk -F'\t' -v name="$baseline" 'NF != 3 || $3 !~ /^[1-9][0-9]*$/ || seen[$1 FS $2]++ {
    print "lint.sh: " name " line " FNR ": not a row, or twice: " $0; bad = 1
  } END { exit bad }' "$baseline" >&2 || exit 1

# Every file and rule with findings or a row: file, rule, found, allowed.
awk -F'\t' -v OFS='\t' 'FILENAME == ARGV[1] { allowed[$1 FS $2] = $3; next } { found[$1 FS $2]++ }
  END {
    for (k in allowed) print k, found[k] + 0, allowed[k]
    for (k in found) if (!(k in allowed)) print k, found[k], 0
  }' "$baseline" "$w/found" | LC_ALL=C sort >"$w/counts"

if [[ $mode == --lower ]]; then
  awk -F'\t' -v OFS='\t' '{ n = $3 < $4 ? $3 : $4 } n > 0 { print $1, $2, n }' "$w/counts" >"$w/lowered"
  cat "$w/lowered" >"$baseline"
fi

# Over its row: with each finding of that file and rule. Below it: only when --lower did not mend it.
awk -F'\t' -v lower="$([[ $mode != --lower ]] || echo 1)" '
  FILENAME == ARGV[1] {
    if ($3 == $4 || ($3 < $4 && lower)) next
    print $1 ": " $2 ": " $3 " found, " $4 " allowed" ($3 < $4 ? ": run scripts/lint.sh --lower" : "")
    if ($3 > $4) over[$1 FS $2] = 1
    bad = 1
    next
  }
  ($1 FS $2) in over { print "  " $1 ":" $3 ": " $2 ": " $4 }
  END { exit bad }' "$w/counts" "$w/found" >&2 || exit 1
echo "lint.sh: ruff, shellcheck, statix and deadnix: $(wc -l <"$w/found") findings, each in its row"
