# Changelog

Notable changes to memex, newest first. The version is the git tag (IMPLEMENTATION.md,
"Packaging"); a build that is not a release reports `0.0.0-dev`. A change to the shape of
text output is an interface change and is listed under "Changed output" (SPEC.md §17.3).

## Unreleased

### Added

- `memex show ID… --path` prints one line per entry, `<absolute path> (<N> bytes)`, and nothing
  of its contents, so that a long entry can be opened as a file where a long command output would
  be cut. With `--json`: `id`, `type`, `path`, `file` (the absolute path) and `bytes`.

- The config key `record_seen`, `false` by default. With `record_seen = true`, `preflight` and
  `show` record each entry they print, one JSON line with the time, the command,
  the entry's path and the store, in `$XDG_STATE_HOME/memex/seen.jsonl` or
  `~/.local/state/memex/seen.jsonl`: outside the store and never synced. Above 50 MB the file
  is renamed to `seen.jsonl.1`, over an older one, and a new one begins. When it cannot be
  written, the output and the exit code are as before. A memex before this one refuses a config
  file with this key (exit 2).

### Changed output

- The usage line of `show` is `memex show ID… [--path] [--json]`.

### Changed

- The flake no longer has packages or a dev shell for `x86_64-darwin` (Macs with an Intel
  processor): the nixpkgs it is pinned to dropped that system. `go build ./cmd/memex` does not
  depend on it.

- `check`'s `W-SECRET` reports a token with a known issuer prefix (GitHub's `ghp_`,
  `github_pat_` and the rest, every GitLab prefix such as `glpat-`, Slack's `xoxb-` and
  `xoxp-`, and `sk-` for OpenAI and Anthropic keys) without a credential word on the line,
  and no longer reports a URL or file path (`/api/v1/repos/Owner/repo/actions/runs/1234`)
  as a base64 run. The `password=`, `token=` and `secret=` rule is unchanged.

- `check --workspace` accepts a pointer file that names another memex store (a directory
  holding `memex.toml`) and does not enter another store in the workspace, so a workspace
  with two stores no longer reports `E-POINTER` for the other store's repositories and
  `W-NO-POINTER` for the other store itself. The leak scan and `doctor` accept such a pointer
  as a tool's global pointer too. A pointer to a directory that is not a store is still
  `E-POINTER`.

- `memex list` orders entries created on the same day by the commit that added each file,
  newest first (an entry not yet committed first), then by id, instead of by id alone, which
  is the title: the newest of two same-day handovers now lists first. It reads one `git log`
  for the same-day groups it prints; without git history the order is by id as before.

- `new journal` and `capture` refuse a body with a `[[…]]` shaped like a link that names no
  entry (what `check` reports as `W-BROKEN-LINK`), as they refuse an alias link, with one line
  per link naming the entry meant when it is found: a journal body cannot be corrected once
  it is committed. Other types and `import` are not checked.

## 0.6.0 (2026-11-25)

### Added

- Store format 2. This memex reads and writes formats 1 and 2; `init` and `import` write 2.
  Format 2 adds `due`, `due_when` and `stale_days`, and refuses control characters in
  `title`, `summary` and `due_when`. A format 1 store reads and validates as before. A memex
  that reads only format 1 refuses a format 2 store as a whole ("upgrade memex"), so upgrade
  memex on every machine that uses a store before migrating it.
- `memex migrate [--to N]` moves a store to format 2 (writing `stale_days = 14`) or back to
  1 (refused while an entry carries `due` or `due_when`), in one commit, after checking that
  every entry is valid at the new format.
- `due` and `due_when`, optional fields on tasks and plans in a format 2 store: the day the
  work is owed, and the event it waits for when it has no date. `new --due DATE --due-when W`,
  `update --due DATE --due-when W` (the new section records why a date moved) and
  `memex set <id> due=<date>` write them.
- `memex due [--days N] [--hints] [--json]`: open tasks and plans past due, due within N days
  (default 7), waiting on a condition, and blocked tasks with their reason; exit 0 always,
  reads no git. A task or plan it cannot read or classify is skipped with a line on standard
  error, a `skipped, not valid: <k>` count line and a `skipped` list in the JSON. Control
  characters are escaped in its text output. A date written only in a task's title or body
  is counted as a hint, a guess from the wording, and `--hints` lists the `memex set` line
  that would move it into `due`.
- `check` reports `W-PAST-DUE` for an open task or plan whose `due` has passed, and
  `W-OPEN-STALE` for an open or in-progress task with neither `due` nor `due_when` unchanged
  in git for more than `stale_days` days (in a shallow clone, from the boundary's date, "or
  earlier"), each with the commands that clear it.
- `stale_days` in a format 2 `memex.toml` (0 to 36500; absent or 0 turns `W-OPEN-STALE` off;
  `init` and `migrate` write 14).

### Changed

- `check --staged` validates the whole store when `memex.toml` is staged (so the pre-commit
  hook catches a format change that makes a committed entry invalid).
- A brain v3 import makes a summary with a control character one plain line.
- In a migrated or new (format 2) store, `check --strict` exits 1 on an open task unchanged
  for more than `stale_days` days (`W-OPEN-STALE`) or a past `due` (`W-PAST-DUE`); `doctor`'s
  `check` row counts them. A format 1 store gets neither until it is migrated.

### Changed output

- The usage lines of `new`, `capture`, `promote` and `update` list `--due` and `--due-when`;
  `help --all` ends with the `due` and `migrate` pages.
- `memex version`, `memex help` and `help --json` say `store format 2`; `doctor`'s `format`
  row says the store's own format.

## 0.5.2 (2026-11-21)

### Added

- `memex save --all`: with no paths, save every changed file (see Changed).

- `check` reports `W-BROKEN-LINK` for a `[[…]]` that is shaped like a link (letters, digits,
  `-`, `_`, `.` and `/`, with a `-`, `_` or `/`) but names no entry and is not `E-LINK`:
  `[[tasks/<id>]]`, `[[<id>.md]]`, an id longer than 120 characters, a former name. The
  message names the entry meant when there is exactly one. In a committed, intact journal
  body it is an immutable finding, counted apart and listed with `check --immutable`.

- `SECURITY.md`: what matters most for memex's security, and how to report a vulnerability
  privately (security@arrowheadmind.com); linked from the README.

### Changed

- A bare `memex save` refuses (exit 1, nothing committed) when more than one file has
  changes, and lists them on standard error: name your files with `memex save PATH…`, or give
  the new `--all` to save them all. One changed file, and the first save of a store with no
  commits, are saved as before. Two sessions sharing one checkout no longer commit each other's
  edits.
- The `AGENT.md` that `init` and `import` write says `memex save <path>`.
- `check --strict` exits 1 on a store whose only new findings are `W-BROKEN-LINK` outside
  locked journal bodies, where before it exited 0; `doctor`'s `check` row counts them.

## 0.5.1 (2026-11-04)

### Changed

- An array element that is the empty string is refused at validation on every array field:
  `--repo=`, `--host=`, `memex set <id> repos=,` and `repos+=` no longer write `repos = [""]`
  or `hosts = [""]`; `memex save` refuses a hand edit that writes one, and `check` reports
  it as `E-FIELD-VALUE`.

### Changed output

- The `--no-repo` option of `new`, `capture` and `promote` says that under `require_repos` it
  writes `repos = []`; the `set` usage messages list `field=[]`.

## 0.5.0 (2026-11-03)

### Added

- `memex set <id> field=[]` sets an array field to the empty array: `repos=[]` writes
  `repos = []`, the entry concerns no repository; on other arrays it is `field=`.

### Changed

- `promote` in a store with `require_repos = true` refuses a new entry that would have no
  `repos`, unless `--no-repo` is given, which writes `repos = []`, as `new` and `capture` do.
  The source is not concerned, and the new entry does not take its `repos`.
- `set` refuses `[]` as an array element (`repos=[],x`, `repos+=[]`, `repos-=[]`) as a usage
  error; `repos=[]` used to write `repos = ["[]"]`.
- `set <id> field-=value` whose value is not in the array changes nothing; on an entry with
  `repos = []` it used to remove the field.

### Changed output

- `W-NO-REPO`'s remedy is `memex set <id> repos=[]` for an entry that concerns no repository,
  instead of a hand edit and `memex save`.

## 0.4.0 (2026-10-31)

### Added

- `require_repos = true` in `memex.toml`: `new` and `capture` refuse an entry that would have
  no `repos`, and `update` an entry with no `repos` field, unless `--no-repo` is given, which
  writes `repos = []`. The refusal names the store and lists the repositories found in the
  configured `workspace` (the git top-level directories `check --workspace` visits).
- `memex update --no-repo`.
- `W-NO-REPO`: in a store with `require_repos = true`, an entry with no `repos` field.

### Changed

- An empty `repos = []` is canonical and kept by `fmt` and every write; it was `W-CANONICAL`
  and removed. Other empty arrays are still left out.

### Changed output

- The `update` usage line ends with `[--no-repo]`.

## 0.3.0 (2026-10-27)

### Added

- `memex check --immutable` lists `W-SHORT-BODY` and `W-ALIAS-LINK` findings on committed,
  intact journal bodies without making them warnings or changing the exit code.

### Changed

- `new journal`, `capture` and `capture --from` refuse a body that links through an alias,
  before writing it; links in fenced code blocks and inline code spans remain ignored.
- `check --strict` does not fail for `W-SHORT-BODY` and `W-ALIAS-LINK` on a committed, intact
  journal body, because those findings cannot be corrected without violating immutability.
- Mutating commands read file and standard-input values only after the store checks, write
  lock and freshen phase. In particular, `set --batch FILE` reads entries (and reports their
  `skipped` lines) before it reads `FILE`.
- A repeat `capture --from PATH` is decided from the stored alias before PATH is read, without
  trying to read PATH.

### Changed output

- `check` counts locked-journal `W-SHORT-BODY` and `W-ALIAS-LINK` findings separately on its
  summary line and gives each a journal-specific message when listed with `--immutable`.
- `check --json` always includes `"immutable":N`, and listed immutable findings have
  `"severity":"immutable"`.
- `doctor` appends the immutable-journal count to its `check` row without making the row fail.
- `new` and `capture` use the refusal order specified in §11.2: command line, store and lock,
  entries and command-specific targets, values, id, then validation.
- A repeat `capture --from PATH` after PATH has been removed exits 0 as a no-op and drops the
  `remove <PATH> after review` line.
- `promote` uses the §11.8 refusal order, and source checking now reaches deleted, replaced
  and unparseable sources as `set` does. For a rewritten source, uncommitted changes are
  refused before fields that promote cannot keep.

## 0.2.0 (2026-10-25)

### Added

- `memex update ID --summary=S --body FILE|- [--heading=H] [--status S]` (SPEC.md §11.17)
  appends `## <heading> <today>` and the text to an entry's body and replaces its summary, with
  an optional status, in one commit (`memex: update <id>[ status=<value>]`). A journal entry,
  an unchanged summary and a section under 80 characters of content are refused.
- `W-STALE-SUMMARY` (SPEC.md §7, summary currency): `check`, `check --staged` (and so the
  pre-commit hook) and `doctor`'s check report a task or plan whose summary did not change when
  a section was added to its body or when it was closed or reopened. It reads `HEAD`'s
  first-parent history in one `git log` and one `git cat-file --batch`, plus the working tree
  or the index; a shallow clone's oldest commit counts as the creation.
- A CI workflow (`.gitea/workflows/ci.yml`) runs `nix develop -c scripts/check.sh` on every push.
- A release workflow (`.gitea/workflows/release.yml`): pushing a `v*` tag, or running it by hand
  with an existing tag, creates the release page from the tag's CHANGELOG section and attaches
  `memex-<tag>-linux-amd64` and its `.sha256` file, using only the run's own token.

### Changed

- `memex set` refuses a status change that closes or reopens a task or plan (crosses default
  visibility) unless the same command gives a new, non-empty `summary=` (SPEC.md §11.7), also as
  a `--batch` line. Scripts that close tasks with `status=done` alone must add `summary=`.

### Changed output

- The `exists` refusal of `new` and `capture` (SPEC.md §11.2) says
  `To add to it: memex update <id> --summary=<sentence> --body -.` instead of
  `To add to it: edit the file, then memex save.`; for a journal entry it says
  `A journal body is immutable; to add to it, capture a new entry.`
- `memex check` and `doctor` count `W-STALE-SUMMARY` warnings; a store whose tasks and plans
  were closed with `set status=done` alone shows one per such entry.
- `help --all`, `help topics` and the overview list `update` after `version` (§11 order).
- `set` and `update` check in one defined order (SPEC.md §11.7, refusal order): the command
  line, the store and lock, the id, the entry, the values, the visibility rule, validation.
  `update` now resolves its ID before reading `--body`, and refuses uncommitted edits before
  comparing the summary. `set` reports uncommitted edits before fields it cannot keep.
- `set` and `update` on an entry deleted from the working tree, or whose file cannot be
  parsed, say `<path> has uncommitted changes; run memex save first` (or, for a committed file
  that cannot be parsed, that its fields cannot be kept) instead of `no entry "<id>"`.
- A history `check` cannot read is reported with git's first error line only
  (`memex: check needs the store's git history: <reason>`), and `doctor`'s `check` FAILs with
  the same text; both printed the git command and its whole standard error before.

### Fixed

- `memex update --status=` (an empty status) is a usage error; it committed the update with the
  status unchanged. A CR in `--heading` is a usage error, as an LF is; it failed validation.
- `check` and `doctor` treat a `HEAD` that does not resolve, other than an unborn branch, as a
  history that cannot be read (exit 2; `doctor` FAILs `check`); they treated it as a store
  with no commits and skipped `W-STALE-SUMMARY`.
- `check --staged` checks an entry whose type changed in the index (a symbolic link replaced
  by a file); it skipped it.
- `W-STALE-SUMMARY` leaves out a version whose summary is not valid (not a string, or not one
  line of at most 500 characters), and does not check an entry whose current summary is not
  valid; such summaries were compared as empty.

- `nix develop` now enters a dedicated dev shell (Go 1.27 and git, what `scripts/check.sh`
  needs). It previously fell back to the package's build environment, which sets
  `-mod=vendor` without a vendor directory, so every `go` command failed.

### Documented

- A write refused by validation names its findings before the refusal line, each as
  `memex: <path>: <CODE> <message>` (the `memex check` line), then
  `memex: refused: the result would not validate; nothing was changed`. The lines were printed
  since 0.1.0, but SPEC.md §9.1 and the `new` and `capture` pages did not say so. Conformance
  case 222 pins it: a 501-character summary on `new` and `capture`.
- The README states the status after the 0.1.0 release and names the check command
  (`scripts/check.sh`), the documentation entry points and the licence.

## 0.1.0 (2026-10-17)

First release: the tool, its specification (SPEC.md) and the conformance suite (137 cases)
as they stood when memex replaced brainctl v3 as the shared memory of one operator and
their coding agents.

### Added

- Store format 1: one git repository of Markdown entries with TOML frontmatter; seven
  types (`rules`, `decisions`, `runbooks`, `reference`, `tasks`, `plans`, `journal`), one
  status vocabulary per type, journal bodies immutable once committed, and every write a
  commit that is pushed.
- Commands: `init`, `new`, `capture`, `search`, `preflight`, `list`, `show`, `set`
  (single entry or `--batch`), `promote`, `fmt`, `save`, `sync`, `check`, `doctor`,
  `import` (brain v3), `help`, `version`. Every command that prints data takes `--json`;
  mutating commands end with one outcome line; exit codes carry meaning.
- Search: BM25 over title, keywords and summary, tags, aliases and body with field and type
  weights, prefix terms, current statuses by default and `--all` for the rest.
- `check`: error and warning codes for frontmatter, links, hashes, pointers, secrets and
  curation debt; `--workspace` checks the pointer files of every repository under the
  workspace; the `allow_secret` field and the `<!-- memex: allow-secret -->` body line
  clear a secret false positive.
- `doctor`: installation, configuration, store, upstream, hooks, the conformance of the
  store, and a leak scan of coding tools' own memory directories.
- Agent integration: `preflight` as the session-start hook, `memex help agents` as the
  rules of engagement, pointer files written by `init --pointers`.
- Packaging: a Nix flake (`packages.default`, Go 1.27, `CGO_ENABLED=0`); `go install
  github.com/arrowheadmind/memex/cmd/memex@v0.1.0`.
- `scripts/replay/`: a retrieval replay harness with blind grading, for measuring search
  changes against a real store before adopting them.
