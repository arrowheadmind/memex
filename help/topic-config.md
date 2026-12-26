# memex help config

memex has one store, named by configuration. It never looks for a store in the current
directory or its parents.

## Store resolution

The store path is the first of these that is set:

1. the `--store PATH` option (accepted anywhere on the command line);
2. the `MEMEX_STORE` environment variable, if non-empty;
3. the `store` key in the config file.

Rules:

- A leading `~/`, `$HOME` followed by `/` or the end of the path, and `${HOME}` anywhere are
  expanded. Nothing else is, and symbolic links are not resolved. With `HOME` unset, a path
  that needs it is an error.
- A relative path is an error.
- The path must be a directory containing `memex.toml`; otherwise exit 2.
- With nothing set, every command except `init PATH`, `import`, `version` and `help` fails with
  exit 2 and
  `memex: no store configured; use --store, MEMEX_STORE, or store = "..." in <config path>`.

## Config file

`MEMEX_CONFIG` if set; otherwise `$XDG_CONFIG_HOME/memex/config.toml`, or
`~/.config/memex/config.toml`. A missing file is fine. A file that does not parse, or that has
an unknown key, is exit 2.

| key | type | default | meaning |
|---|---|---|---|
| `store` | string | none | Store path |
| `workspace` | string | none | Root for pointer checks and the leak scan, and for the repository names a `require_repos` refusal lists |
| `sync_on_preflight` | boolean | `true` | `preflight` syncs the store first |
| `search_limit` | integer ≥ 1 | `12` | Default `--limit` for `search` and `preflight` |
| `list_limit` | integer ≥ 1 | `50` | Default `--limit` for `list` |
| `network_timeout` | integer ≥ 1 | `20` | Seconds allowed for each `git fetch`, `pull` or `push` |
| `record_seen` | boolean | `false` | `preflight` and `show` record which entries they printed, in a local file (below) |

The config file holds settings only, never knowledge.

Example:

```
store = "~/memex-store"
search_limit = 12
network_timeout = 20
```

## Store manifest

Each store has `memex.toml` at its root, read by every command. It is part of the store, so
every clone sees the same settings. Unknown keys are `E-MANIFEST`.

| key | type | default | meaning |
|---|---|---|---|
| `format` | integer | none (required) | Store format, 1 or 2; `init` writes 2. Format 2 allows `due`, `due_when` and `stale_days`; a memex that reads only format 1 refuses a format 2 store as a whole. `memex migrate` moves a store between them |
| `name` | string | none | Store name, shown by `doctor` |
| `require_repos` | boolean | `false` | Entries name their repositories: `new`, `capture` and `promote` refuse to create, and `update` to rewrite, an entry without `repos` unless `--no-repo` (which writes `repos = []`); `check` reports `W-NO-REPO`. `set`, `fmt`, `save`, `import`, and the source that `promote` marks promoted, are not affected |
| `stale_days` | integer 0–36500 | absent: off | Format 2 only. Days an `open` or `in-progress` task with neither `due` nor `due_when` may go without a commit before `check` reports `W-OPEN-STALE`; `0` or absent turns it off. `init` and `memex migrate` write `stale_days = 14` |

Example:

```
format = 2
name = "projects"
require_repos = true
stale_days = 14
```

## Environment variables

| variable | meaning |
|---|---|
| `MEMEX_STORE` | Store path |
| `MEMEX_CONFIG` | Config file path |
| `MEMEX_TODAY` | Overrides today's date (`YYYY-MM-DD`); for tests and imports. Malformed: exit 2 |

Beside these, memex reads `XDG_CONFIG_HOME`, `XDG_STATE_HOME` and `HOME`, and no other variables
of its own.

## The record of entries shown

Off by default. With `record_seen = true` in the config file, `preflight` and `show` add one line
for each entry they print to
`$XDG_STATE_HOME/memex/seen.jsonl`, or `~/.local/state/memex/seen.jsonl`: a JSON object with
`time` (UTC), `command`, `path` (relative to the store) and `store` (its root). The file stays on
this host, outside the store, and is never synced; you may delete it. Above 50 MB it is renamed to
`seen.jsonl.1`, over an older one, and a new file begins. When it cannot be written, the command
prints and exits as usual.

## What memex passes to git

git runs with your environment, changed in these ways: `GIT_DIR`, `GIT_WORK_TREE`,
`GIT_INDEX_FILE` and the other repository-selecting variables are removed (so memex called
from another repository's hook still addresses the store; `check --staged` keeps
`GIT_INDEX_FILE` for the pre-commit hook); `GIT_TERMINAL_PROMPT=0`, `GIT_EDITOR=true` and ssh
`BatchMode=yes` are set, so git never prompts; `LC_ALL=C`, so git's messages are stable. Every
fetch, pull and push is bounded by `network_timeout`.
