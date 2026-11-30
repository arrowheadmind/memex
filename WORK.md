# memex work ledger

One row per block of work. `scripts/next-block.sh` reads this file: at session start it tells
the agent which block is current and who owns it, and `scripts/next-block.sh done <id>` closes
a block and prints the handoff to the next one. Edit the table only through the script, or keep
its shape exactly: the status column is one of `todo`, `doing`, `done`.

`owner` and `review` name a role, never a model or a tool: `implement` (specified work: a
spec section with its cases), `judge` (design slices and reviews) or `operator`. Which model or
tool fills a role is the operator's choice at the time, from what is available; it is recorded
outside this repository. The reviewer is always an independent session that did not do the
block's work, preferably a different model family than the one that did. Rows B0 to B9 predate
this and name the models that did them (`opus`, `fable`, `sonnet`). The operator decides at
every gate.

| id | block | owner | review | done when | status | done at |
|---|---|---|---|---|---|---|
| B0 | Scaffold: go.mod, cmd/memex, internal/spec table, jsonx writer, conformance runner skeleton, CI checks | opus | fable | `go build`, `go vet` and the runner pass with zero cases; `memex version` and `memex help` work | done | 4023dc0, reviewed fable |
| B1 | Store read path: §3 config, §4 layout, §5 entries, §6 links, §7 check (text and --json) | opus | fable | §3–§7 Implemented with conformance cases; `check` runs on a fixture store | done | 2a1aedb, reviewed fable |
| B2 | Importer §13 against the pinned brain revision, with --leak | fable | opus | `memex check` on the output has zero errors; the report balances; the counts in the plan are reproduced | done | 583c573, reviewed opus+fable |
| B3 | Search and read commands: §8, search, list, show, preflight --no-sync | opus | fable | §8 and §11.3–11.6 Implemented; snippet and rounding cases green | done | d3ad24f, reviewed opus+fable |
| B4 | Replay harness and gate G1: 40 real queries plus known misses, scored against brainctl preflight | fable | operator | Report captured in the brain; operator decides whether retrieval is good enough to continue | done | eb8f9a2, gate G1: operator chose A (2026-10-14) |
| B5 | Write path: §9, new/capture, set, save, sync, promote, fmt, init, hooks, preflight with sync | opus | fable | §9 and the rest of §11 Implemented; dirty-tree, timeout and hook-environment cases green | done | 37ce4f9, reviewed opus+fable |
| B6 | Help: §16 pages, help agents, help --json, executed examples; cold-agent test | fable | opus | A fresh session of a different model captures correctly with only `memex help agents` | done | 9f963ae, reviewed opus+fable; 3 cold rounds |
| B7 | Curation of the imported store: every rule carrying a `marker-*` tag reviewed in batches by a read-only Sonnet curator, operator-approved changes applied; Always tier given summaries | sonnet | operator | Marker backlog reviewed, at most 10 Always rules, preflight under 4,000 characters | done | 5186fbc |
| B8 | Cutover: deployments hook, Nix package, pointer files, auto-memory fold-in, retire app .brain dirs | opus | fable | SessionStart runs `memex preflight`; old brain renamed; brainctl no longer on PATH | done | c395ca3 |
| B9 | Batch form of `set`: one commit for many assignments | opus | fable | `memex set --batch` applies N lines in one §9.1 unit with conformance cases | done | bbd7487 |
| B10 | Summary currency: `memex update`, a status change that crosses visibility needs a new summary in `set`, `W-STALE-SUMMARY` in `check` (SPEC §7, §9.2, §11.7, §11.17) | implement | judge | The four Planned rows of the §0 table are Implemented with conformance cases (each refusal and both finding forms, a section added by hand, a status closed by hand, `--staged`, a shallow clone); help pages for `update`, `set` and `check`, `help agents` teaches `update` for status notes; §11.2's "To add to it" line names `memex update` | done | 8a0af7d |
| B11 | Refusal order for `new`, `capture` and `promote`: inputs read under the lock, the `capture --from` alias no-op before PATH is read, `promote`'s source checks in `set`'s order (SPEC §9.1, §11.2, §11.8) | implement | judge | The three Planned rows of the §0 table are Implemented with conformance cases 234–237 (each checked to fail on the 0.2.0 binary where it pins a change) and unit tests for the §9.1 phases with the lock held; the `new`, `capture` and `promote` pages say when `--body` is read and that a repeat `capture --from` of a removed file is the no-op; CHANGELOG Unreleased lists each change under Changed or Changed output | done | 9498155 |
| B12 | Actionable check warnings: `W-SHORT-BODY` and `W-ALIAS-LINK` on a journal whose body is locked (committed and intact) are immutable findings, counted apart from warnings on the summary line and listed with `check --immutable`; `new journal` and `capture` refuse an alias link (SPEC §5.6, §6, §7, §11.2, §11.12, §11.13) | implement | judge | The four Planned rows of the §0 table are Implemented with conformance cases 238–246 (each checked to fail on the binary at 92e148c, except 244 and 246, which guard the import counts and the no-commit boundary), with the intentional existing-fixture changes recorded in the B12 note; the `check`, `new` and `capture` pages and `help check-codes` carry the text of the B12 note; `--immutable` is in `internal/spec`; CHANGELOG Unreleased lists `--immutable` under Added, the alias-link refusal and the `--strict` outcome under Changed, and the summary line, the two journal messages, the JSON key and the doctor row under Changed output | done | 50f2f1d |
| B13 | Required repository attribution: `require_repos` in `memex.toml`; `new`, `capture` and `update` refuse an entry without `repos` unless `--no-repo`, which writes `repos = []`; the refusal lists the workspace's repositories; `check` reports `W-NO-REPO` (SPEC §2, §3.2, §4, §5.1, §5.5, §7, §11.2, §11.7, §11.17, §12) | implement | judge | The six Planned rows of the §0 table are Implemented with conformance cases 247–252 (each checked to fail on the binary at d39ef5e, except where the B13 note says a step pins unchanged behaviour), the seven `update` usage lines of cases 224 and 229 that gain `[--no-repo]` updated and nothing else in the suite changed; `update --no-repo` is in `internal/spec`; the `new`, `capture`, `update` and `check` pages, `help config` (the manifest keys) and `help check-codes` carry the B13 note's text; CHANGELOG Unreleased lists `require_repos`, `update --no-repo` and `W-NO-REPO` under Added and the kept `repos = []` under Changed | done | 38f9a0e |
| B14 | `promote` and required repository attribution: in a store with `require_repos = true`, `promote` refuses a new entry without `repos` unless `--no-repo`, which writes `repos = []`; the source is not concerned (SPEC §4, §5.5, §11.8) | implement | judge | The Planned row of the §0 table is Implemented with conformance cases 253–254 (253 checked to fail on the binary at af6a1b1 except the steps the B14 note says pin unchanged behaviour; 254 pins the unset key) and nothing else in the suite changed; the `promote` page and `help config` carry the B14 note's text; CHANGELOG Unreleased lists the refusal under Changed | done | ade710b |
| B15 | `set field=[]` writes the empty array (`repos = []`); `[]` as an element is a usage error; `W-NO-REPO` names `memex set <id> repos=[]` (SPEC §5.5, §7, §11.7) | implement | judge | The two Planned rows of the §0 table are Implemented with conformance case 255 (checked to fail on the binary at e56f500 except the steps the B15 note says pin unchanged behaviour) and the `W-NO-REPO` lines of case 251 updated, nothing else in the suite changed; the `set` page and `help check-codes` carry the B15 note's text; CHANGELOG Unreleased lists `field=[]` under Added, the `[]` element refusal under Changed and the `W-NO-REPO` message under Changed output | done | fc36984 |
| B16 | v0.5.1 follow-ups of the second reviews of B14 and B15: an empty array element is an error (`--repo=`, `set repos=,`); `[]` as a comma-separated part is malformed with every operator, as built; `--no-repo` and the `set` usage lines name `repos = []` and `field=[]` (SPEC §0, §5.3, §7, §11.7) | implement | judge | The Planned row of the §0 table is Implemented with conformance case 256 (checked to fail on the binary at ce76570 except the steps the B16 note says pin unchanged behaviour) and the usage lines of cases 159 and 220 that gain `field=[]` updated, nothing else in the suite changed; the `--no-repo` option row, the `set` page and `help check-codes` carry the B16 note's text; CHANGELOG Unreleased lists the empty-element refusal under Changed and the help and usage texts under Changed output | done | 6e46dfb |
| B17 | `check` reports a broken link: a `[[…]]` shaped like a link that names no entry and is not `E-LINK` is `W-BROKEN-LINK`, with the entry meant when it can be found; an immutable finding in a locked journal body (SPEC §0, §6, §7, §13.1, §13.5) | implement | judge | The Planned row of the §0 table is Implemented with conformance case 257 (checked to fail on the binary at 9a5973a) and unit tests of the shape and of the entry meant; `help links`, `help check-codes`, `help importing` and the `check` page carry the B17 note's text; CHANGELOG Unreleased lists `W-BROKEN-LINK` under Added and the `--strict` outcome under Changed | done | bb4b345 (merge), reviewed judge (fresh Claude Opus): pass with findings, fixed once |
| B18 | Dates somebody reads and open tasks that went quiet: `due` and `due_when` on tasks and plans; `memex due`; `W-PAST-DUE` and `W-OPEN-STALE` in `check`; `stale_days` in `memex.toml`; `new` and `update` take `--due` and `--due-when` (SPEC §0, §4, §5.3, §7, §11.2, §11.7, §11.17, §11.18; design note `docs/due-and-stale.md`) | implement | judge | The six Planned rows of the §0 table are Implemented with conformance cases 259–263 (each checked to fail on the binary at bb4b345; numbered 258–262 before the rebase onto 0.5.2) and unit tests of the hint pattern and the last change; usage lines of existing cases that gain `--due` updated, nothing else in the suite changed; the `due` page, the `new`, `capture`, `promote`, `update` and `check` pages, `help entries`, `help config` and `help check-codes` carry the B18 note's text; CHANGELOG Unreleased lists the fields, `due`, the two warnings and `stale_days` under Added, the `--strict` outcome under Changed and the usage lines under Changed output; `memex due` measured on a 5,000-entry store | done | a038cf6, reviewed judge (Codex round 1 fail, revised; fresh Claude Opus pass with findings, fixed once; Codex recheck) |

Rules of the ledger:

- One block per session where possible. A block is closed only when its "done when" holds and
  the reviewer has signed off in the closing commit message.
- Closing a block: `scripts/next-block.sh done <id>`, then `memex capture` with what was
  learned. The closing commit message names the review: who reviewed (role and the model or
  tool that filled it) and the verdict.
- The session-start hook names the current block's roles. A session working on a block says
  which role it fills; the review is never done by the session that did the work.

Open items for later blocks:

- B6, closed: capture's `--title`, `--summary` and `--body` are marked optional in
  `internal/spec`, because `capture --from PATH` makes them so; `help --json` gives them
  `"required": "unless --from"` (SPEC §16.7, since 351ff88, 2026-10-14; pinned by
  `cmd/memex/help_json_test.go`, W-152).
- B6: preflight's "search options" are taken to exclude `--json`, because SPEC defines no
  preflight JSON shape although §17.3 says every command that prints data accepts `--json`.
- B6: option summaries are Go code in `internal/spec`, so another implementation would have to
  copy them. Operator leans towards a language-neutral `help/interface.json` that
  `internal/spec` loads and the conformance suite compares with `help --json`.
- B2 pin (2026-10-13): the importer source was pinned to one commit of the primary predecessor
  brain and one of each secondary repository (the exact pins are operator narrative, kept in the
  operator's store). Every importer run in B2 uses these.
- B2 facts for the real run: the pinned brain has 463 investigations and 480 INDEX rows (the
  plan's 457 and 474 were a week older), and no `.brain/dispatch-logs/` directory at all, so
  the dispatch-log attachment rule has no real input yet. Most path references in bodies are
  wrapped in single backticks; §13.5 now unwraps them when it rewrites.
- B4 replay (2026-10-13): `scripts/replay/` holds the harness; since B8 its data (the 62-query
  set, normalized results, blind grades, `REPORT.md`, the gate G1 evidence, and the B7 reruns)
  lives in the store as the attachments of the reference entry
  `2026-10-14-memex-retrieval-replay-queries-blind-grades-and-results-gate-g1-evidence`, and
  every script takes that directory as `--data DIR` (default `$REPLAY_DATA`);
  `scripts/replay/README.md` says how. Re-run it after any change to §8: build memex, set
  `MEMEX_STORE` and `REPLAY_DATA`, run `rerun.py` (memex only; `run.py` also needs brainctl and
  `--brain`). New entries in the top-10 start ungraded; `packets.py` builds blind packets for
  them. Spec candidates recorded in the data's `REPORT.md`, to try with the harness before
  adopting: coverage bonus on k/n, b = 0.5, reverse prefix matching.
- B7 (2026-10-14): the original "under 200 active rules" target was dropped with the operator's
  agreement. Four batches reviewed 144 marker-tagged rules and closed 27, about one in five:
  a closure word in a body is usually the lesson's subject, and the real closures carry a date
  or name a tool that no longer exists. `scripts/replay/rerun.py` (memex-only, B4 grades)
  showed no retrieval loss after batches 1–3; every top-10 item lost was a closed entry graded
  "related". Summaries and keywords for governing rules continue through B8, measured the same
  way. Each batch is recorded as a journal entry in the store.
- B7 close (2026-10-14): six batches, 284 rules reviewed, 46 closed (37 retired, 9 superseded),
  5 rules extracted, 8 Always summaries written. Store at the close: 649 active rules, 8 Always,
  preflight 2,485 characters, 0 check errors. `rerun-2026-10-14-final.md` (replay data, now in the store): the
  only grade-2 result lost is the retired brainctl INDEX.md defect for two old-brain queries.
  Left for later: 121 kept rules still carry `marker-*` tags (strip in bulk when a batch form of
  `set` exists or history noise is acceptable); 636 active rules have no summary; the Always
  rules "Sub-task preflight" and "The brain is the memory" name brainctl and `.brain/` and
  need rewording at cutover; the `roaming` Always line restates the fleet-alerting rule.
  Lesson for the curators: Sonnet read accurately but proposed retire+extract far too often
  (18 of 35 rejected in the last batch); every closure needs a manager check against the entry
  and earlier decisions.
- History rewritten 2026-10-14 (operator decision, before the GitHub mirror): the runner binary
  committed by accident, the replay data files (now attachments of a reference entry in the
  store) and the stray `.brain/` directory were removed from every commit, and two host names
  in an old test string replaced. Every sha changed; the ledger's "done at" column was remapped
  from the filter-repo commit map. Shas cited in brain captures and the plan are the old ones:
  B0 00ccd9d→987a24e; B1 7822a9a→2a1aedb; B2 81b86b3→583c573; B3 2210083→d3ad24f; B4 gate f3ebc8e→07b030f; B5 70999f2→37ce4f9; B6 f5be017→9f963ae; B7 377a2b5→5186fbc; B8 fix round 58cb357→35ba766.
- B8: `doctor` (§11.13) and all of §12 (`check --workspace`, the leak scan, the tool-memory
  check) moved here from B5, because they need the fleet configuration to test against. §11
  is marked Implemented except 11.13; `doctor` still answers "not implemented yet". §12 stays
  Planned until then.
- B6: §10's help bullet (`memex COMMAND --help` prints the page and exits 0) holds only once
  the §16 pages exist; until then `--help` on a command without a page is the §16.2 usage
  error. §10 was marked Implemented in B5 on the strength of every other bullet.
- B6: the output lines of init, init --pointers, set, promote, fmt and save are now in
  §11.1 and §11.7–11.10 (decided after B5's questions); the help pages show them from there.

- B6 (2026-10-14): help pages, `help topics/--all/--json`, the §16.9 runner checks and the help
  fixture are in; §15, §16 and §17 are Implemented. The cold-agent rounds (§17.1) are prepared
  in `scripts/cold-agent/` but not run: the implementing fork could not spawn fresh agents. The
  manager runs two rounds and records them before B6 closes.
- B8: `doctor` and `check --workspace` re-enter `internal/spec`, get pages, and the `neutrality`
  topic grows the leak scan and the tool-memory check; the §17.4 rows that depend on §12 get
  their cases then.
- Future, not scheduled: a language-neutral `help/interface.json` generated from
  `internal/spec` for a second implementation; today `help --json` is that artifact at run time.

- B8 (2026-10-14): `doctor` (§11.13) and all of §12 are in; §11 and §12 are Implemented.
  Decisions written into SPEC.md, for review: every doctor message and result (PASS/WARN/FAIL)
  is now in the §11.13 table, `hooks` is WARN, and PASS messages carry no host-specific text
  except paths that §15 placeholders cover (the git version and the config path are left out
  so that cases and help examples stay exact); the store-dependent checks are omitted, not
  printed, when `store` or `format` fails, and the git ones also when `git` fails. §12: depth
  counts visited directories (workspace = 0, down to 4); a pointer-file name that is a symlink
  is `E-POINTER` (and `init --pointers --force` now replaces a symlink instead of writing
  through it); `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md` and `~/.gemini/GEMINI.md` holding
  exactly the pointer are that tool's global pointer, not a leak; finding paths are absolute;
  `check --workspace` combines with `--staged`; the E-POINTER, W-NO-POINTER and W-LEAK
  message templates are in §7. Settings files of rule 5 are read through symlinks (NixOS
  installs `/etc/claude-code/managed-settings.d/*.json` as links). The tool-memory WARN has a
  unit test rather than a case, because the runner cannot hide the host's `/etc/claude-code`.
- B8: delta import is `memex import brain-v3 SRC… --into DIR` (§13.7). Decisions: identity is
  the alias set (an id-shift-proof key; the id alone is not, because later revisions shift
  `-2` suffixes and re-date the attachments entry), then id+type+body; a new entry whose id the
  store holds gets the next free `-N`; present entries are compared by body only (curation
  owns frontmatter) and never written, `changed` ones are listed; links, `superseded_by`,
  `parent`, `sources` and `files/<id>/` prefixes of new entries are mapped to store ids; new
  attachment files are copied only where no file exists; the store must be clean (one diff to
  review); the fresh import runs outside the lock, the merge under it; the report is
  `import-report-<today>[-n].json` = the §13.6 object plus `delta`; §4 ignores those names. An
  entry deleted from the store comes back on the next delta (nothing remembers it).
- B8 real-data proof (2026-10-14), on a scratch clone of the store with its origin removed and
  scratch clones of the sources (HOME pointed at the scratch tree so the `~/…` prefixes match):
  delta at the pinned revisions adds 0 and finds 1664 unchanged, 0 changed (B7 curation
  touched only frontmatter); delta at brain@13b4b199 (apps unchanged) adds 21 (plans 12,
  journal 8, tasks 1), 1655 unchanged, 9 changed (left alone: 7 plans updated in the brain on
  10-12/10-13, the operator to-do index and one backlog item), 1 moved (the attachments entry,
  re-dated), 0 attachments, 0 aliases dropped; `check` on the result: 0 errors, 2467 warnings.
  The cutover's step 1 reruns this on the real store.
- B8: `flake.nix` builds memex with `go_1_27`, `vendorHash` pinned, nixpkgs pinned in
  `flake.lock`; the built binary passes all conformance cases. A flake cannot read git tags, so
  the version is a line in `flake.nix` (`0.0.0-dev`) that the release commit sets.
- B8: `docs/cutover.md` is the operator's runbook (not run). It names no machine or path; the
  operator fills shell variables. It drops the suggested `--store "$(git rev-parse
  --show-toplevel)"` hook form: that would make the session's repository the store, which
  Principle 6 forbids; the hook is `memex preflight --max-chars 4000` with the store from the
  config file or `MEMEX_STORE`.
- B8 cutover progress (2026-10-14, manager): store-side steps 1, 2, 6 done (delta import from
  brain@b627487: 21 new, 9 updated; Always rules and AGENT.md reworded; 18 leaks captured or
  already present, files deleted by the operator); on the first workstation steps 0, 3 (session
  form), 5, 7, 8, 9a done; the fleet change (hook, config file, package, brainctl removal,
  auto memory off) is deployments branch `memex-cutover` at 7f7f66e, evaluated for
  two workstations, not merged or deployed. Open for the B8 close: step 10 (GitHub
  mirror) and the deploy; `capture --from` should store the alias in the `~/` form when the
  file is under HOME (the importer did; today `show` resolves only the form stored).
- B8 findings for the manager: (1) a 3.7 MB conformance-runner binary was committed at the repo
  root in fea9ec4; removed from the tree in B8, still in history. (2) The repository is to be
  mirrored to GitHub, but WORK.md, `scripts/replay/` (queries, grades and results built from
  the real store) and `scripts/cold-agent/` carry operator names, hosts and paths; Principle 11
  covers the tool, spec, help and cases, and the mirror would publish the rest. The runbook's
  step 10 says to audit and rewrite history before the mirror exists. (3) The real
  `doctor` run finds 18 leak files; 14 were imported by the first import's `--leak`.
- B8 fix round (2026-10-14), after the review: doctor sets `GIT_OPTIONAL_LOCKS=0` and writes
  nothing (checked: the index mtime is unchanged where a plain `git status` refreshes it);
  `git version` runs in `/`; a store root that is not the top of its own repository is one
  `upstream` WARN, `<root> is not a git repository; run memex init <root>`, with fetch-age,
  clean and hooks omitted (decided: a store nested in another repository's tree counts too,
  since its git checks would describe the other repository); an unreadable `memex.toml` is
  `store <root>: <reason>`. The workspace must be listable and not inside the store. The store
  path is cleaned lexically in §3.1 (so `~/../store` now equals the store: case 151 steps 03–04
  became `unchanged`, case 013 names the cleaned path), pointers compare cleaned paths and the
  pointer text drops a trailing `/`. `--into ""`/`--out ""` are usage errors. `capture --from`
  of a path that is already an alias (as given, absolute, or `~/…`) is the no-op `exists` +
  `nothing to commit`. Cases 211–214 added. The replay data moved to the store (manager); the
  scripts take `--data`.
- B8 close (2026-10-16, manager): the photo/book migration session finished, so the cutover
  completed. Second delta import from brain@b6a6f01: 6 new (5 handover plans, 1 rule), 14
  changed; 9 changed only in the brain (plans, the alerting reference, the to-do index) took
  the brain's body plus 3 attachments, 5 changed only in the store (the reworded Always rules,
  the network reference) kept the store's. Brain renamed to brain-v3 with memex pointer files.
  Deployments `memex-cutover` rebased onto a moved main (clean), evaluated for all four
  workstations, merged by the operator and deployed to the first workstation: system memex only
  (user-profile copy removed), brainctl off PATH, managed drop-in `50-memex.json` (hook +
  auto memory off), `~/.config/memex/config.toml` written by activation, hook command exits 0
  with the Always rules, `doctor` all PASS, no failed units. Pending outside the block: the
  other hosts converge on their daily auto-upgrade or the next deploy; the deployments
  pre-commit hook still names `brainctl work start` in its message (it runs nothing from
  brainctl); brain-kit's `.brain/` is not imported; `capture --from` alias form. Found at the
  close: the store's Always rule forbids Co-Authored-By trailers and this repository's commits
  carried them; no further commit adds one (history left as is, it is already mirrored).
- post-B8 fix (2026-10-16): `capture --from` alias form, at e647f3f. A file path is recorded
  as an alias in one form (§11.2): expanded as in §3.1, made absolute and cleaned lexically,
  the home directory written `~/`; outside HOME it stays absolute. `capture --from` and the
  importer's `--leak` both write it, and `capture --from` compares PATH as given or, for an
  alias that is itself a file path, in that form, so `~/x`, `$HOME/x`, an absolute path and a
  relative path to one file are the same alias; delta import also matches an older absolute
  alias in that form (§13.7). Cases 215 (absolute, then `~/` and `$HOME`), 216 (`~/`, then
  absolute and an uncleaned path), 217 (outside HOME) and 218 (relative) added; 157 now
  expects `~/` aliases. All four fail on the previous binary.
- Second history rewrite (2026-10-16, operator decision): every Co-Authored-By trailer removed
  from the commit messages (168 lines over 182 commits; every tree unchanged), because the
  store's Always rule forbids them in any repository. Shas above are remapped to the new
  history; the previous map's left-hand sides are the original shas. Block closes before and
  after: B0 d8793e5→987a24e; B1 6dd3da5→2a1aedb; B2 3fc8827→583c573; B3 af1a646→d3ad24f; B4
  gate 1d2da16→07b030f; B5 fc60251→37ce4f9; B6 e327057→9f963ae; B7 82a4eed→5186fbc; B8 fix
  round 648d99e→35ba766; B8 close 198eed4→c395ca3. Backup mirror of the pre-strip history kept
  by the manager outside the repository.
- Trailer strip in the two other repositories (2026-10-16, operator decision, same rule): the
  deployments and brain histories lost every Co-Authored-By and Claude-Session line (157 and
  294 lines; every tree on every branch unchanged; branch protection lifted by the operator for
  the push). Shas this ledger names move with them: deployments 896b9ef→9dd792c,
  5cd405c→0aa8771; brain b627487→5c78630, b6a6f01→7c8bc33, 4544db4→e24b495, 59790e6→48d02e3,
  15e5f87→c4cc3c9. The store's journal entries quote the old shas and stay as written.
- Night curation and replay (2026-10-16/17): the operator ran four scripts against the store
  (121 `marker-*` tag strips, 18 captured entries triaged and 8 retitled, 4 rules extracted,
  637 rule summaries; every active rule now has one). Summaries sit in the keywords field at
  weight 8, so the replay reshuffled 59 of 62 top-10 lists and put 38 ungraded items in graded
  top 10s. Three Sonnet judges graded them blind (71% agreement with the implementer grades on
  252 controls); `rerun.py` now overlays `DATA/grades-additions-*.json` on both grade sets.
  Graded result: mean nDCG@10 0.764 before and after under the implementer grades, 0.803→0.791
  under Sonnet's; grade-2 top result 27→25; a grade-2 in the top 10 44→44; expected-id hits
  unchanged. The queries that fell are old-brain vocabulary (brain plan commits, the Pi rebuild
  script); `git commit` and `git commit backlog` rose. Reports and grades are attachments of
  the replay reference entry (`rerun-2026-10-17.md`, `rerun-2026-10-17-graded.md`).
- B9 batch `set` (2026-10-17): the night curation needed 637 separate `memex set` calls, each
  its own commit and push, 45 minutes. `memex set --batch FILE|-` reads one `ID ASSIGNMENT…`
  line per entry (shell-style quoting, blank and `#` lines skipped) and runs the whole batch as
  one §9.1 unit: every line resolved and computed first, the changed entries validated together,
  one commit `memex: set <n> entries` whose body is the single form's message per changed entry,
  one push. The first bad line refuses the batch as `memex: --batch line <n>: <single-form
  message>`, exit 1, also for what the single form calls a usage error; naming one entry twice
  is refused. SPEC §9.2 and §11.7, help (set page with an executed example, agents and writing
  topics), cases 219 and 220; 219 checks the commit body with `git rev-parse :/<regex>`, since
  `expect/commits` holds subjects only. Left out: `help --json` still marks `ID` and
  `ASSIGNMENT` required (§16.7 has no condition string for positionals); the subject says
  `1 entries` for one entry, as `fmt` does. Timing: 300 lines against a local copy of the
  store (no upstream) took 5.5 s; each line runs one `git status`, not profiled further.
- Post-cutover housekeeping (2026-10-17): the ten `W-SECRET` findings were all false positives
  (placeholders such as `?token=VALUE`, field names, a Python `password=None`, an SSH key
  fingerprint); eight entries carry `<!-- memex: allow-secret -->` now. The two left are in one
  journal entry, whose body cannot take the marker without breaking `body_sha256`: a spec gap,
  since W-SECRET's only suppression is a body line. Candidates: honour the marker in a
  front-matter field, or treat an all-caps word such as `VALUE` as a placeholder. All 58
  `W-RAW-OLD` journals reviewed by a Sonnet curator (read-only) and set `kept`; its one
  promotion (an empty-2xx-body JSON lesson) was kept as a journal, not fleet knowledge.
  brain-kit's `.brain/constraints.md` captured, its `.brain/` removed (brain-kit e7c6b34).
  Keywords added to three entries for replay misses; the "ssh access review" expected entry is
  an 18,000-word plan that length normalization keeps at rank 30, and the SSH access runbook at
  rank 1 is the better answer. Search candidates measured on branch `search-exp` (e42f23c):
  none adopted, §8.3 unchanged; report and grades are replay attachments.
- Fleet (2026-10-17): deployments 362512e pins memex 2b9e62a (B9's `set --batch`) and renames
  the sync check to `workspace-sync-check` (discovery skips linked worktrees); deployed to the
  three push targets, laptops on their daily converge. Open elsewhere: `check-brain-pointers.sh`
  reports 37 bare pointers on deployments main; two app repos still mention `brainctl work`.
- `allow_secret` (2026-10-17): closes the gap the housekeeping note found. A boolean frontmatter
  field, allowed on every type and placed beside `always`, suppresses `W-SECRET` like the body
  line does; it is how a journal entry, whose body cannot change, clears a false positive. The
  message names `memex set <id> allow_secret=true`. SPEC §5.3 and §7, help (entries and check
  codes topics), case 076's expected messages, new case 221.
- Fixes landed (2026-10-17, later): `allow_secret` applied to the one journal with false
  positives, the store has 0 `W-SECRET`. deployments 28c67d3 qualifies the 37 bare store
  pointers as `memex show <path>` (every target checked to resolve) and 6b86498 pins memex
  1c711be; deployed to the three push targets. Both page repos' `release.sh` describe the
  worktree and `fleet/images.nix` flow instead of `brainctl work`. Nothing is left open from
  the cutover.
- Release v0.1.0 (2026-10-17): the first tag. 77b801f sets `flake.nix` to 0.1.0 and adds
  `CHANGELOG.md`; the Nix build prints `memex 0.1.0 (store format 1)` and passes the 137
  conformance cases; the tag is on Gitea and the GitHub mirror. This commit sets the flake
  version back to `0.0.0-dev` (IMPLEMENTATION.md, "Packaging"). The fleet pins the release
  commit, not this one.
- Refusal reason (2026-10-21, branch `refusal-reason`, not merged): the store task of 2026-10-20
  asked that `refused: the result would not validate` name the failing rule and field. It
  already does: `validationFailed` (internal/commands/write.go, since B5) prints every error
  finding as `memex: <path>: <CODE> <message>` before the refusal line, for `new`, `capture`,
  `promote`, `set` (both forms), `save` and `fmt`. Reproduced on HEAD and on the installed
  0.1.0, against a scratch store and a clone of the real store, with a 501-character summary,
  a bad tag and both together: the finding line is there every time. The 2026-10-20 reports
  (two long summaries, one unsupported flag) could not be reproduced; the store holds no
  transcript, and an unsupported flag is a usage error (exit 2) that names the option. Done
  instead: case 222 (`new` and `capture` with a 501-character summary: exit 1, the
  E-FIELD-VALUE line, the refusal line, store unchanged; checked to fail on a binary without
  the finding loop and on a wrong expectation), SPEC §9.1 step 5 states the format and §11.2
  and §11.7 point to it, the `new`, `capture` and writing pages say it, CHANGELOG Unreleased.
  Decision: every error finding stays printed (§11.7 already says so for `--batch`; one line
  per entry would be a "Changed output" that says less). If it recurs: record the exact
  command, `memex version` and the full standard error before filing.
- B10 summary currency (spec written 2026-10-25, operator request): in the operator's store,
  14 of 27 open tasks and active plans had a summary older than their newest status section,
  and a backlog list built from summaries passed finished work off as open twice in one day.
  82 earlier closes were `set status=done` without a summary change. Design: memex cannot write
  a summary, so it refuses or reports when one was not touched. `update` appends a dated
  section and replaces the summary in one commit; `set` refuses a close or reopen of a task or
  plan without a new summary; `check` reads first-parent history (and the working tree or the
  index) to find a section added, or a visibility change, after the summary's last change.
  Expect the first full `check` after B10 to warn on most of those 82 closed entries: they are
  genuinely stale; clean them up with one `memex set --batch` pass, reviewed by the operator.
  For the implementer: history reading must stay fast on a store of about 1,000 entries (one
  `git log --name-only` pass, not one `git log` per entry; record the time in this note); a
  shallow clone treats its oldest commit as the creation.
- B10 implemented (2026-10-25): history is one `git log --first-parent --raw -z` over `tasks/`
  and `plans/` plus one `git cat-file --batch` for the blobs it names. Measured on a scratch
  copy of the operator's store (2,104 entries, 536 tasks and plans, 1,840 commits, 1,778 file
  versions read): the history read alone takes 0.14 s, and a full `memex check` 1.57 s against
  1.35 s before B10 (+0.22 s, history plus parsing every version). The write path's validation
  reads no history. That copy gets 182 `W-STALE-SUMMARY` findings, all checked to be genuinely
  stale: 105 plans and 77 tasks; 163 for a close (`active`→`done` 97, `open`→`done` 48,
  `in-progress`→`done` 9, others 9) and 19 for a section added by hand (11 of them on entries
  still open, blocked, in progress or draft). The cleanup is one reviewed `memex set --batch`
  pass. Spec decisions made while implementing: history follows a path without renames and
  ends at an add or a delete; an unreadable version is skipped; heading lines compare exactly;
  removing the summary does not satisfy the close rule; an empty `--summary` is a usage error;
  the `exists` refusal is type-aware; `expect/git-exit` may be 0 so that a case can check what
  the pre-commit hook prints.
- B10 fix round (2026-10-25, after an independent review returned "request changes"): code
  fixes for `update --status=` (now a usage error), `update` reading `--body` before resolving
  its ID, deleted or unparseable dirty entries resolving to `no entry` in `set` and `update`,
  and `check --staged` skipping type changes (`T`). Spec decisions: one refusal order for `set`
  and `update` (§11.7); the visibility rule looks at final values; a version with an invalid
  summary is left out; the named heading is the first extra occurrence; a history read failure
  is `check` exit 2 and `doctor` FAIL, with git's first error line as the reason; a CR in
  `--heading` is a usage error. The runner gained `expect/stderr` (exact) and `<SHA>`. Cases
  229-232. The store copy still gets 182 `W-STALE-SUMMARY` findings, the same set as before.
  Left as is: `new`, `capture` and `promote` still read `--body` before the lock (§11.2 does
  not order it), unlike `update` now.
- B10 second fix round (2026-10-25, re-review "approve with fixes"): an unborn `HEAD` is "no
  commits", any other `HEAD` that does not resolve is the §7 history failure (case 233); case
  229 pins `update`'s value order (a short `--body` before an unknown `--status`) and targets
  turned into a symbolic link or a directory. Every `stderr-contains` in the suite (119 files,
  48 cases) is now an exact `expect/stderr`; none stays a substring check. Two of them hold
  text that is not memex's own: 170 git's index-lock message, 171 the pre-commit hook's
  output, both deterministic in the runner's sandbox. The `stderr-contains` form stays in §15
  for a case whose standard error carries text that varies.
- B11 refusal order (spec drafted 2026-10-25, judged in three rounds; the operator's go
  2026-10-26, with the four open questions decided as drafted: a repeat `capture --from` of a
  removed file omits `remove <PATH> after review`; `promote` refuses a deleted, unparseable or
  replaced source as `set` does; holding the lock while standard input is read is accepted;
  the unfixable warnings on hash-locked journals are a separate block, B12, not part of
  B11): closes the gap the B10
  fix round left open. `new`, `capture` and `promote` read `--body` (and `capture --from` its
  file) and check the content measure before §9.1 step 1, while §9.1 orders the lock first
  and `update` reads `--body` only after resolving its id. Seen on the 0.2.0 binary: a short
  body against a store that does not exist exits 1 with the content-measure message, where
  `update` exits 2 with the store message; a short body against a store with no commits gives
  the body message, not `store has no commits yet`; a store with an unparseable entry prints
  no `skipped` line before the body refusal. Two smaller faults found while reading: a repeat
  `capture --from PATH` after the file was removed, as the first run's `remove <PATH> after
  review` told, is the usage error `cannot read --from` instead of the §11.2 no-op, because
  the file is read before the alias check; `promote` checks a rewritten source's fields before
  its uncommitted changes (the reverse of §11.7 step 4), its `promote cannot keep` message was
  in no case or spec text, and a deleted or unparseable source is `no entry` where `set`
  resolves it since B10. Decisions written into SPEC.md, for review: §9.1's four phases, the
  command line, then the store checks that need no lock (format, `memex.toml` in `HEAD`, as
  §11.7 step 2 already orders them), then the lock and freshen, then every other input
  (`--body` FILE or `-`, `set --batch` FILE or `-`, the `--from` file), so `set --batch` reads
  its FILE under the lock too (§11.7 step 1 and the batch paragraph say so, Planned); the
  lock is held while standard input is read; step 1 of §11.2 and §11.8 has a total order (the
  arguments left to right, `TYPE` or `SOURCE-ID` and `--to` or the `--from`/`--body`
  conflict, the missing `--title`/`--summary`/`--body`, the values that need no store), which
  is the order the 0.2.0 parser already uses: `cmd/memex/main.go` takes the global options
  before the command first, `parseArgs` (`cmd/memex/args.go`) then parses the command's
  arguments left to right and checks the positional count last, and `parseCommand`
  (`main.go`) detects a `--store` given before and after the command only after that parse;
  `set --batch` reads the store's entries (their `skipped` lines) before FILE; a journal
  already `promoted` is only cited, never rewritten or checked, as `promote.go` does (the
  §11.8 behavior list said otherwise and is corrected); `<problems>` is defined in §11.7 step 4 as the
  code builds it (the §8.1 problem, or the `E-FIELD-UNKNOWN`/`E-FIELD-VALUE` messages in byte
  order of field name joined by `; `); the alias no-op is decided before PATH is read and
  drops the `remove` line when PATH no longer exists; `promote`'s source is checked between
  the store and the values, only when it is rewritten or its file cannot be read as an
  entry. The judges' reviews (2026-10-26, two rounds, request changes) found the lock boundary
  contradictory, step 1 unordered, `<problems>` unspecified and the cases short; this note
  and the cases below are the fixed draft.
  Cases to add (numbers are the next free ones; "fails on 0.2.0" means it must be shown to):
  - 234-new-refusal-order. 01 `--store <HOME>/nostore` with a short body on stdin: exit 2,
    the §3.1 store message, not the content-measure refusal (fails on 0.2.0). 02 git step
    removes `memex.toml` from `HEAD` (`rm --cached`, `commit --no-verify`), short body: exit 1,
    `store has no commits yet; run memex save` (fails on 0.2.0); git step restores it. 03
    overlay adds an unparseable plan, short body: the `memex: skipped …` line, then the
    content-measure refusal (fails on 0.2.0). 04 unreadable `--body` file and an unknown
    `--parent`: usage error with usage and `Run:` lines (body before parent). 05 short body
    and unknown `--parent`: the content measure. 06 good body, unknown `--parent`, title of an
    existing entry with another body: `no entry "<value>"` with candidates (values before the
    id). 07 the existing title with a 501-character summary: the `exists` refusal, not the
    E-FIELD-VALUE finding (id before validation). 08 `--body <HOME>/missing.md` (no such file)
    against `<HOME>/nostore`: the store message, not `cannot read --body` (fails on 0.2.0;
    this, not standard input, is what shows that no input is read before the store). 09 a
    command-line failure with a bad store: `new rule --title=T --body - --store
    <HOME>/nostore` (no `--summary`): `missing --summary` with usage and `Run:` lines, not the
    store message (command line before store). 10 `new rule --status=bogus --body -` with
    neither `--title` nor `--summary`: `missing --title` (missing options before values). 11
    `new` with no `TYPE` and no `--title`: `missing TYPE`. 12 `new rule
    --verified=2026-13-01` with a good title, summary and body: the option not allowed on a
    rule, not the malformed date (not-allowed before form). 13 `new bogus --body -` (no
    `--title`): the unknown TYPE, not `missing --title`. 14 argv `--store <STORE> new rule
    --store <STORE> --bogus` (the runner supplies the executable): the unknown option `--bogus`, not `option --store given more
    than once` (the cross-position `--store` check follows the command's parse).
    `expect/store` unchanged after every step, `expect/stderr` exact.
  - 235-capture-from-refusal-order. 01 missing `--from` file against `<HOME>/nostore`: exit 2,
    the store message, not `cannot read --from` (fails on 0.2.0). 02 seeded entry whose alias
    is `~/old/notes.md`, no such file in `home/`: `capture --from <HOME>/old/notes.md` prints
    `exists <path>` and `nothing to commit`, no `remove` line, exit 0 (fails on 0.2.0). 03 the
    same with the file present in `home/`: `exists`, `remove … after review`, `nothing to
    commit` (unchanged behavior, pins the line's condition). 04 unreadable `--from` with a
    store: usage error with usage and `Run:` lines. 05 `capture --from <HOME>/x.md --body -`
    against `<HOME>/nostore`: the `--from and --body cannot be combined` usage error, not the
    store message.
  - 236-promote-refusal-order. 01 nostore and a short body: exit 2, store message (fails on
    0.2.0). 02 unknown SOURCE-ID and a short body: `no entry` (fails on 0.2.0). 03 raw journal
    source with an uncommitted frontmatter edit that also adds an unknown field: `has
    uncommitted changes; run memex save first` (fails on 0.2.0: fields first). 04 the same
    edit committed by a git step, with two unknown fields, `zeta` written above
    `aardvark` (so byte order differs from file order): `has fields that promote cannot keep
    (<problem of aardvark>; <problem of zeta>); edit the file, then memex save`, exact. 05
    source deleted from the working tree (`git rm`): uncommitted changes, not `no entry`
    (fails on 0.2.0). 06 a rule source with an uncommitted edit and a good body: created, the
    rule untouched (step 4 only for a rewritten source). 07 repeat of a successful promote:
    `exists <path>`, `nothing to commit`, exit 0. 08 the same repeat with a 501-character
    `--summary`: still the `exists` no-op, not the E-FIELD-VALUE finding (step 6 before step
    7). 09 the same repeat with an unknown `--source`: `no entry` (step 5 before step 6). 10 a
    raw journal source made unparseable by an overlay (no opening `+++`): the `skipped` line,
    then uncommitted changes (fails on 0.2.0: `no entry`). 11 that file committed by a git step
    (`commit --no-verify`): the `skipped` line, then `promote cannot keep (<§8.1 problem>)`
    (fails on 0.2.0). 12 a raw journal source replaced by a symbolic link (an overlay that
    lists it in `.remove` and carries the link, as 229 step 12 does): uncommitted changes
    (fails on 0.2.0). 13 one replaced by a directory, as 229 step 13: uncommitted changes
    (fails on 0.2.0). 14 the deleted source of 05 named by its
    store-relative path `journal/<id>.md`: uncommitted changes (fails on 0.2.0). 15 the same
    source named by an alias it had: `no entry`, because an alias is read from the file. 16
    `promote` with no `SOURCE-ID` and no `--to`: `missing SOURCE-ID`. 17 a SOURCE-ID and
    neither `--to` nor `--title`: `missing --to`. 18 a SOURCE-ID, `--to bogus` and no
    `--title`: the unknown `--to` type, not `missing --title`. 19 a journal source already
    `promoted`, with an uncommitted edit (overlay) that adds an unknown field and keeps
    `status = "promoted"`: created, one commit holding only the new entry, the source untouched
    and still uncommitted (it is only cited, so neither checked nor validated).
  - Unit tests beside `preflight_lock_test.go` (the runner cannot hold a lock): with the lock
    held by another process, `new`, `capture` and `promote` with an unreadable `--body`, and
    `capture --from` with a missing file, wait and exit 4 (a short wait in the test), not the
    usage error; `new --body -` and `set --batch -` with the lock held leave standard input
    unread (a pipe whose writer is still open, so a read would block); `set --batch` with a
    missing FILE and the lock held exits 4.
  - 237-set-batch-file-order. 01 an overlay adds an unrelated unparseable plan; `set --batch
    <HOME>/missing.txt`: the `memex: skipped …` line, then the usage error `cannot read
    --batch <HOME>/missing.txt: no such file or directory` with usage and `Run:` lines, exit
    2 (fails on 0.2.0, which reads FILE first and prints no `skipped` line).
- B12 actionable check warnings (spec drafted 2026-10-26, operator decision of the same day to
  make it its own block, split out of B11; judged once, request changes, this is the fixed
  draft). The scenario: a store whose journal entries hold a short body or a link written as
  an alias, typical of entries imported from a predecessor or captured before the target was
  renamed. `memex check` reports them as warnings on every run, no one can clear them, because
  a committed journal body is immutable (§5.6; an edit is `E-HASH`), and a warning count that
  never reaches 0 hides the next warning that can be acted on. Worse, `W-SHORT-BODY` tells the
  reader to `edit the file`, the one change that is an error on a committed journal.
  Which findings: `W-SHORT-BODY` and `W-ALIAS-LINK`, because the documented correction that
  keeps what the entry says and what its links resolve to is an edit of the body (removing the
  target's alias also clears `W-ALIAS-LINK`, but turns the link into plain text or an
  `E-LINK`). Every other journal warning has a correction outside the body: `W-NO-TERMS`,
  `W-NO-SUMMARY`, `W-RAW-OLD` (`set`), `W-CANONICAL` (`fmt` keeps journal bodies),
  `W-PROMOTED-UNCITED` (another entry's `sources`), and `W-SECRET`, whose false positive
  `allow_secret` clears (a real credential is not remedied by it, but that is a history
  matter, not `check`'s). Errors stay errors: an `E-LINK`, or an `E-FILE-LINK` with a missing
  target, can be cleared by creating the target, but a non-plain or escaping `files/` path can
  be cleared only by a body edit; it still blocks, because a broken link is worse than noise.
  Designs weighed:
  (a) skip the two findings on journals. Simplest, but silent: nothing would ever show that a
  journal is a one-liner or links an alias, a later curation pass (supersede a thin journal
  with a fuller entry) has no list to start from, and a mistake in the class would go unseen.
  (c) a per-entry acknowledgement field (say `ack = ["W-SHORT-BODY"]`). Explicit, but it costs
  one reviewed write per entry for something no one can change, the count stays wrong until
  someone writes it, every new such journal raises it again, it adds a §5.3 field holding
  codes that every implementation must validate, and it would mute a later finding of the
  same code on that entry.
  (b) chosen: keep them, as a third class, **immutable findings**, same codes, counted apart on
  the summary line (`check: 0 errors, 0 warnings, 3 on immutable journal bodies (memex check
  --immutable lists them)`) and listed with `--immutable`. The warning count is then only what
  can be acted on, `--strict` sees only it, and nothing is hidden: the line says how many
  there are and which command lists them. No new field, no writes, and the two journal
  messages stop giving harmful advice. Rejected variants of (b): printing them by default
  under a heading (the output grows with every journal and breaks one line per finding); a
  new code prefix such as `N-` (every reader of codes would need a third kind for two codes).
  Decisions written into SPEC.md (§5.6, §6, §7, §11.2, §11.12, §11.13, all Planned):
  - The lock boundary (operator decision after the first review, made view-local after the
    second): a body is locked when the entry is a journal, `HEAD` holds a regular file at its
    path, the body in the view `check` reads (the index under `--staged`, the working tree
    otherwise) equals `HEAD`'s body (frontmatter may differ; the other view is not consulted,
    so the pre-commit hook never depends on an unstaged edit and `--staged` stays index-only),
    and its `body_sha256` is present, well-formed and matches. A journal not yet committed, one
    whose body differs from `HEAD`'s and one with a missing, malformed or mismatched hash keep
    both codes as ordinary warnings
    with their ordinary messages: they can still be corrected, before the first commit or by
    restoring the body. Status does not matter (`superseded` included). Reading `HEAD`'s
    journal files joins summary currency as a use of commits; a `HEAD` that cannot be read is
    that history failure. For the implementer: compare blob ids where possible (`git ls-tree`
    of `HEAD` over `journal/` and the index's entries, once each), and read a `HEAD` blob only
    for a journal that has one of the two findings; record the time on a store of about 1,000
    entries in this note. Implemented 2026-10-27: one `ls-tree` over `journal/` and one
    `cat-file --batch` containing only candidate blobs; a synthetic committed store of 1,000
    locked short-body journals took 0.163 s for a full `check`. Fix-round case 240 step 09
    pins the mismatched-hash boundary with a body equal to `HEAD` and a well-formed but wrong
    hash: it stays an ordinary `W-SHORT-BODY` alongside `E-HASH`. That step fails an
    implementation that checks only the hash format and passes the implementation under
    review.
  - Exit code: 1 when `N` > 0, or with `--strict` when `M` > 0, else 0; `L` never enters it
    and `--immutable` only changes what is listed. The reclassification does change outcomes:
    a store whose only warnings are these exits 0 under `--strict` where it exited 1 (CHANGELOG
    Changed).
  - `--errors-only` suppresses ordinary warning lines only; with `--immutable` it prints the
    errors and the immutable findings, in text and in `--json`. Without `--immutable` an
    immutable finding is in no `more` line and not in `truncated`. With `L` = 0 every text
    output is as today; `--json` always carries `"immutable":L` (a stable shape, §17.3), so
    the eight existing `check --json` expectations gain `"immutable":0` (cases 027 step 01,
    074 steps 01–03, 075, 077 step 03, 208 step 02, 226 step 04). `doctor`'s check row appends
    the count and never FAILs or WARNs for it. Other existing fixture changes are intentional:
    cases 025 (steps 01 and 03), 026 (steps 01–02) and 027 (steps 02 and 04–07) print the
    `check` synopsis for usage errors, so adding `--immutable` changes that synopsis; case 095
    step 05 commits the delta-imported short journal, so §7 locks it and `check` reports
    `1 on immutable journal bodies`. The import report itself, including its warning counts,
    is unchanged, as is case 090.
  - Creation (proposed after the judge's review; confirmed by the operator 2026-10-26, as
    drafted): `new journal`, `capture` and `capture --from` refuse a body with
    a link that resolves through an alias, resolved against the store as it would be after the
    write (so the new entry's own `--alias` counts), exit 1, nothing written, empty standard
    output. It is a validation failure like any other: standard error gets one line per such
    link in body order, `memex: [[<target>]] on line <line> of the body resolves through an
    alias; a journal body cannot change once it is committed, so link [[<target id>]]
    instead`, then the validation's error findings as §9.1 step 5 prints them, then §9.1's
    `memex: refused: the result would not validate; nothing was changed`. It sits
    with validation, §11.2 refusal order step 6 (step 7 since B13), after the id step (coordinator decision after
    the second draft): a repeat whose existing entry matches stays the `exists` no-op, as B11
    decided for `promote` (a result that only validation would refuse is the no-op), while a
    fresh entry is still refused before anything is written. A short body is already refused there by the content
    measure, so these commands can create neither finding in a journal. The pre-commit hook's
    output is discarded by a successful commit (`gitx.RunInput`), so a warning after the
    commit would come too late. A repeat `capture` of a journal written before B12 with an
    alias link is therefore still the no-op. `import` is not affected.
  Help changes, exact, made when B12 is implemented (none before, §0):
  - `help/cmd-check.md`: the Usage line and `internal/spec`'s usage become
    `memex check [--staged] [--workspace] [--strict] [--errors-only] [--limit N] [--immutable] [--json]`.
    Description gains, as its last two lines: "A short body or an alias link in a committed
    journal cannot be fixed, because the body is immutable: it is an immutable finding,
    counted on the summary line and listed only with `--immutable`." (within 15 lines). The
    `--errors-only` row becomes `Suppress ordinary warning lines (the summary still counts
    them)`, and `internal/spec`'s summary `Suppress ordinary warning lines`. A row after
    `--limit`: `| `--immutable` | | | Also list the findings on immutable journal bodies; they
    never count as warnings |`, the same summary in `internal/spec`. The `--json` row's meaning
    becomes `Print one JSON object: findings, errors, warnings, immutable, truncated`, names in
    backticks as now. Output gains, after `check: N errors, M warnings`: "followed by `, L on
    immutable journal bodies` when there are any, and ` (memex check --immutable lists them)`
    without `--immutable`". Exit code 0 becomes `No errors (no warnings either, with
    --strict); immutable findings never count`. Mistakes to avoid gains: "- Editing a
    committed journal body to clear `W-SHORT-BODY` or `W-ALIAS-LINK`: the body is immutable
    (`E-HASH`). If knowledge is missing, capture a fuller entry and supersede the old one."
    Examples unchanged (the help fixture's journals have no such finding).
  - `help/topic-check-codes.md`: the first paragraph's summary-line sentence becomes "then
    `check: N errors, M warnings`, and `, L on immutable journal bodies` when there are any."
    The `W-ALIAS-LINK` and `W-SHORT-BODY` rows' usual fix gains "; in a committed journal,
    none: an immutable finding, counted apart". The Options list's `--errors-only` bullet says
    "suppresses ordinary warning lines", and it gains "- `--immutable` also lists the immutable
    findings: `W-SHORT-BODY` and `W-ALIAS-LINK` in a committed, intact journal, whose body
    cannot change; they never count as warnings, for `--strict` or the exit code." The `--json`
    bullet names `immutable` between `warnings` and `truncated`.
  - `help/cmd-capture.md` and `help/cmd-new.md`, Mistakes to avoid gains: "- Linking an alias
    in a journal body (`[[notes/x.md]]`): it is refused, because the body cannot change once
    committed; link the id the message gives."
  - `help/cmd-doctor.md`: unchanged (its example's store has no journal finding).
  Cases to add (the next free numbers; 246 is listed after 240, which it completes; "fails"
  means it MUST be shown to fail on the binary at
  92e148c, the current main; seeds are committed by the runner, so a seeded journal with a
  valid hash is locked):
  - 238-check-immutable. Seed: a rule `target` with the alias `notes/target.md`; a rule with a
    short body; a rule whose full body links `[[notes/target.md]]`; a `kept` journal with
    summary, keywords, a valid hash and a short body; a `kept` journal likewise whose full body
    links `[[notes/target.md]]`. 01 `check`: the two rule lines, then `check: 0 errors, 2
    warnings, 2 on immutable journal bodies (memex check --immutable lists them)`, exit 0
    (fails). 02 `check --immutable`: four lines in path order, the journal ones with the §7
    immutable messages, then `check: 0 errors, 2 warnings, 2 on immutable journal bodies`
    (fails: unknown option). 03 `check --strict`: exit 1, 01's output (fails). 04 `check
    --errors-only`: only 01's summary line (fails). 05 `check --errors-only --immutable`: the
    two journal lines, 02's summary (fails). 06 `check --immutable --limit 3`: the two journal
    lines and the rule's `W-ALIAS-LINK`, `W-SHORT-BODY: 1 more (raise --limit)`, 02's summary
    (fails). 07 `check --limit 1`: the rule's `W-ALIAS-LINK`, `W-SHORT-BODY: 1 more (raise
    --limit)`, 01's summary (fails). 08 `check --json`: the two rule findings,
    `"errors":0,"warnings":2,"immutable":2,"truncated":0` (fails). 09 `check --json
    --immutable --limit 3`: three findings, the journal ones `"severity":"immutable"`,
    `"truncated":1` (fails). 10 `check --json --errors-only --immutable`: `findings` holds only
    the two journal findings, `"warnings":2,"immutable":2` (fails). 11 `check --strict
    --immutable`: exit 1, 02's output (fails).
  - 239-check-immutable-only. Seed: a store whose only findings are a locked journal's short
    body and another locked journal's alias link. 01 `check --strict`: exit 0, `check: 0
    errors, 0 warnings, 2 on immutable journal bodies (memex check --immutable lists them)`
    (fails: exit 1). 02 `check --strict --immutable`: exit 0, the two lines, the summary
    without the hint (fails; pins that listing does not make them count). 03 `doctor`, set up
    as case 200's all-PASS step: `PASS check 0 errors, 0 warnings, 2 on immutable journal
    bodies` (fails). 04 `doctor --json`: the `check` object is
    `{"id":"check","result":"PASS","message":"0 errors, 0 warnings, 2 on immutable journal
    bodies","details":[]}`, `"failed":0` (fails). 05 an overlay adds a rule with an `E-LINK`:
    `doctor` row `FAIL check 1 errors, 0 warnings, 2 on immutable journal bodies; run memex
    check`, exit 1 (fails).
  - 240-check-immutable-unlocked (decision 1). Seed: a locked short-body journal S and a
    locked alias-link journal A, a rule with the alias. 01 `check`: L = 2 (fails). 02 an
    overlay changes one character of each body, keeping S short and A's link: `check` lists
    both `E-HASH` lines and `W-SHORT-BODY` and `W-ALIAS-LINK` with their ordinary messages,
    `check: 2 errors, 2 warnings`, exit 1 (the broken-hash boundary for both codes; passes on
    92e148c, guards an over-broad class). 03 the bodies restored, S's frontmatter given an
    extra keyword in the working tree: `check`, L = 2 again (frontmatter does not unlock;
    fails). 04 an overlay changes S's body and writes the matching `body_sha256`: S's
    `W-SHORT-BODY` is an ordinary warning, no `E-HASH` (a body that differs from `HEAD`'s is
    not locked; fails through A's count). 05 crossed state one: a git step stages that change
    of S, an overlay restores S's working-tree file to `HEAD`'s bytes: plain `check` counts S
    as immutable (working tree equals `HEAD`; fails), and `check --staged` shows S's ordinary
    `W-SHORT-BODY` (index differs; passes on 92e148c). 06 crossed state two: a git step resets
    the index to `HEAD` (`reset -q -- <S path>`) and stages a rule R2 whose body links
    `[[<S id>]]`, the working tree keeping S's changed body: `check --staged` selects S through
    R2 and counts it as immutable (index equals `HEAD`; fails), while plain `check` shows S's
    ordinary warning. 07 the bodies restored, S's `body_sha256` removed: S has
    `E-FIELD-MISSING` and an ordinary `W-SHORT-BODY` (missing hash: not locked; passes on
    92e148c). 08 S's `body_sha256` set to `"ABC"`: `E-FIELD-VALUE` and an ordinary
    `W-SHORT-BODY`, A still counted (malformed hash; fails through A's count). 09 S's body is
    restored to `HEAD`'s while its `body_sha256` is 64 lowercase hex digits but does not
    match: `E-HASH` and an ordinary `W-SHORT-BODY`, A still counted. This fails an
    implementation that tests only the hash's format when deciding whether the body is locked.
  - 246-check-immutable-no-commits. Seed: a locked short-body journal and a locked alias-link
    journal. 01 a git step `update-ref -d HEAD` (an unborn branch, §7 "no commits"): `check`
    lists both as ordinary warnings, `check: 0 errors, 2 warnings`, no immutable part (passes
    on 92e148c; pins "no commits, nothing locked"). 02 `check --store <HOME>/plain`, a copy of
    the same store under `home/` that is no git repository: the same output (nothing locked).
    Both pass on 92e148c; the case guards an implementation that classifies by type alone,
    and is the one besides 244 that may pass the old binary.
  - 241-check-immutable-staged. Seed: a rule with the alias `notes/target.md`; a locked
    journal J1 whose body links `[[notes/target.md]]`. 01 `check`: L = 1 (fails). 02 an
    overlay adds a journal J2 with a valid hash and a short body and a rule R whose body links
    `[[<J1 id>]]`; a git step stages both: `check --staged`: J2's `W-SHORT-BODY` as an ordinary
    warning (not in `HEAD`), J1 counted as immutable because R links it, `check: 0 errors, 1
    warnings, 1 on immutable journal bodies (memex check --immutable lists them)` (fails). 03
    `check --staged --immutable`: J1's immutable line and J2's warning (fails). 04 `check`:
    the same counts from the working tree (fails). 05 `memex save`: J2 and R committed. 06
    `check`: `check: 0 errors, 0 warnings, 2 on immutable journal bodies (…)` (the commit
    locks J2; fails).
  - 242-check-immutable-scope. Seed: a locked `raw` journal created more than 90 days before
    `MEMEX_TODAY`, with no summary, no tags or keywords, a line `token=abc123def`, a short body
    and an alias link; a locked `promoted` journal that no entry cites; a locked `superseded`
    journal (with `superseded_by`) whose body is short and links an alias; a locked journal
    whose frontmatter is out of canonical order. 01 `check`: `W-RAW-OLD`, `W-NO-SUMMARY`,
    `W-NO-TERMS`, `W-SECRET`, `W-PROMOTED-UNCITED` and `W-CANONICAL` as warnings with today's
    messages, no `W-SHORT-BODY` or `W-ALIAS-LINK` line, L = 4 (fails). 02 `check --immutable`:
    the four immutable lines added (fails).
  - 243-check-immutable-none. Seed: one rule with a short body, no journal. 01 `check
    --immutable`: the rule's line and `check: 0 errors, 1 warnings` exactly, no `, 0 on` part
    (fails: unknown option). 02 `check --json --immutable`: `"immutable":0` (fails).
  - 244-import-journal-warnings. `import brain-v3 SRC --out <STORE>` whose source has a short
    investigation and one whose link stays an alias: the report's `warnings` and the output's
    `warnings:` line count both journals under `W-SHORT-BODY` and `W-ALIAS-LINK` (a store
    `--out` writes has no commits, so they are ordinary warnings). Passes on 92e148c; it
    guards the import counts against an implementation that drops journal findings. Delta
    import accounting (§13.7) is unchanged by B12 and not pinned here: its report is the fresh
    import's, so a locked journal already in the store does not enter it.
  - 245-journal-alias-link-refused (decision 2). Seed: a rule with the alias
    `notes/target.md`. 01 `capture` with a full body that links `[[notes/target.md]]` on its
    third line: exit 1, empty `expect/stdout`, `expect/stderr` exactly the §11.2 line naming
    line 3 and the rule's id followed by `memex: refused: the result would not validate;
    nothing was changed`, `expect/store` and `expect/commits` unchanged (fails: 92e148c
    creates it). 02 `new journal` with two such links, on lines 2 and 5: the two lines in body
    order, then the refused line; empty stdout, exit 1, store and commits unchanged (fails). 03 the same links inside a
    fenced block and an inline code span: created (passes on 92e148c; pins the §6 exclusions).
    04 `new rule` with the alias link: created, and `check` then shows its ordinary
    `W-ALIAS-LINK` (other types are not refused). 05 `capture --from <HOME>/note.md`, a file
    with the alias link: empty stdout, the alias line and the refused line exactly, exit 1,
    store and commits unchanged, the file left in `home/` (fails). 06 a short body with an alias link: the
    content-measure refusal (content measure first; passes on 92e148c). 07 an alias link and
    an unknown `--source`: `no entry`, not the alias refusal (values before validation; passes
    on 92e148c). 08 a link to a missing id:
    not this refusal, the `E-LINK` validation refusal (passes on 92e148c). 12 a body with an alias link on line 2 and a link to a missing id on line 4: the
    alias line, then `memex: journal/<id>.md: E-LINK [[<missing>]] on line <n> is not the id of
    an entry` (`<n>` the file line, as §7 counts), then the refused line, exactly in that
    order (fails). 09 a seeded journal
    (as written before B12) whose body has an alias link, captured again with the same title
    and body: `exists <path>` and `nothing to commit`, exit 0, not the alias refusal (passes
    on 92e148c; pins the step order against an implementation that checks earlier). 10 the
    same title with a different body that has an alias link: the `exists` refusal (the id step
    before validation; passes on 92e148c). 11 an alias link together with a 501-character
    `--summary`: the alias line, the `E-FIELD-VALUE` finding line, the refused line, exit 1
    (fails). 13 `new journal --alias notes/self.md` whose body links `[[notes/self.md]]`: the
    alias line naming the new entry's id as `<target id>`, the refused line, exit 1, nothing
    written (the prospective store; fails).
  Open for the operator: a journal that is not locked keeps the ordinary `W-SHORT-BODY` message, `edit the file`,
  which on an uncommitted journal also means rewriting `body_sha256`, and memex has no command
  for that (recommendation: leave it, `E-HASH` then names the fix; revisit if it bites).
- B13 required repository attribution (spec drafted 2026-10-31 from the operator's task of
  2026-10-28; the operator's go of 2026-10-31 covers the task as written). The scenario: a
  store that holds knowledge about source repositories, where cross-repository work is done
  from a directory that is not itself a repository (a parent directory of several
  checkouts). `new`, `capture` and `update` there attribute an entry to no repository, and
  nothing says so; a later `search --repo <name>` misses it. A habit ("remember `--repo`")
  is what Principle 1 says fails, so the store declares it: `require_repos = true` in
  `memex.toml`, a store setting, not a config-file one, because it is a property of what the
  store holds and every clone and every host must see the same rule.
  Decisions written into SPEC.md (§2, §3.2, §4, §5.1, §5.5, §7, §11.2, §11.7, §11.17, §12, all
  Planned in §0):
  - The refusal is a refusal-order step after the id (`new`, `capture`: step 6, before
    validation, so a repeat of an existing entry is still the `exists` no-op) and after the
    values (`update`), exit 1, nothing written, two lines on standard error: the refusal,
    naming the store root, the manifest key and both retries; then a line listing the
    workspace's repositories, or saying why none can be listed. The workspace problem never
    turns the refusal into exit 2: the list only helps the retry.
  - The repository list reuses the §12 walk (git top-level directories down to depth 4, the
    same exclusions, the store skipped), named by basename, sorted and deduplicated.
    Coordinator's default, for the operator's review at the go: the task said "one level"
    under the workspace, but the repositories such a store is about usually sit one level
    deeper than the workspace root (under a parent directory of checkouts), where a
    one-level list would not show them; the §12 walk already finds them and is the one
    definition of "a repository under the workspace".
  - `--no-repo` in such a store writes an explicit `repos = []`, and `W-NO-REPO` fires only
    when the `repos` key is absent, so the warning can be cleared honestly for an entry that
    concerns no repository. This needs §5.1's canonical form to keep an empty `repos` (it
    omits every other empty array); `repos = []` was `W-CANONICAL` before and `fmt` removed
    it. Coordinator's default, for the operator's review at the go; the alternative was a
    new key, rejected (one more §5.3 field for a single bit the array already carries).
    Without `require_repos`, `--no-repo` writes no field, as before, so a store that does
    not set the key sees no change in what `new` and `capture` write.
  - `update` gains only `--no-repo` (coordinator's default, for the operator's review at the
    go): the refusal points to `memex set <id> repos=<name>`, the one command that sets
    fields; `update --no-repo` writes `repos = []` in the same commit. An entry whose
    `repos` is present, empty or not, is never refused.
  - `W-NO-REPO` is frontmatter-only, so it applies to journals too and is never an immutable
    finding (§7). Its message names `memex set <id> repos=<name>` and, for an entry that
    concerns none, a hand edit to `repos = []` and `memex save` (`set repos=` removes the
    field, as for every optional field, and is not changed).
  - Not affected: `set`, `fmt`, `save`, `import`, and `promote`.
  Implemented 2026-10-31 (implement role). Cases, run against the binary at d39ef5e:
  - 247-require-repos-new, from the runner's home, which is no repository, with
    `workspace = "~/ws"`. 01 `capture` without `--repo`, the workspace holding no repository:
    exit 1, the refusal and `no repositories in the workspace <HOME>/ws`, store and commits
    unchanged. 02 after `git init` of `ws/zeta`, `ws/group/alpha`, `ws/group/beta`,
    `ws/alpha`, `ws/node_modules/hidden` and `ws/a/b/c/d/deep` (depth 5): the list is
    `alpha, beta, zeta` (sorted, deduplicated, the §12 depth and exclusions). 03 `--repo
    alpha`: created and pushed. 04 the repeat without `--repo`: the `exists` no-op. 05
    `--no-repo`: created with `repos = []`. 06 `new rule --no-repo --repo beta`: `repos =
    ["beta"]`. 07 `new task` without `--repo`: refused like `capture`. 08 `check`: 0 warnings,
    the `repos = []` entry included. 09 (fix round) `memex.toml` edited to `require_repos =
    false` without committing: `new task` is still refused, because the commit would carry
    `HEAD`'s manifest (fails on the binary at 6b5fb3a, which committed the task). All fail on
    d39ef5e except 04, which pins the order.
  - 248-require-repos-no-workspace: 01 no `workspace` key: the second line is `no repository
    names to list: no workspace configured; set workspace = "..." in <HOME>/config.toml`,
    exit 1 (fails). 02 (review round 2) the home made a repository, as case 158 does: a
    `capture` without `--repo` is created with `repos = ["home"]`, the implicit attribution
    satisfying the requirement (passes on d39ef5e, which never refuses; pins that the
    requirement reads the computed `repos`).
  - 249-require-repos-update. 01 `update` of a task with no `repos` field: exit 1, the two
    lines, nothing changed. 02 the same with `--status=`: the usage error (values first).
    03 `--no-repo`: pushed, `repos = []` written with the section. 04 a task with `repos =
    []`: not refused. 05 a task with `repos = ["alpha"]` and `--no-repo`: updated, `repos`
    unchanged. 06–07 `set repos=alpha`, then `update`: pushed. Steps 01, 03 and 05 fail on
    d39ef5e (02 fails there too: an older binary knows no `--no-repo` usage line).
  - 250-require-repos-unset, the key absent: `capture` without `--repo` and with
    `--no-repo` both write no `repos` field, `update` with and without `--no-repo` succeeds
    and adds none, `check` reports nothing; 06 (fix round) `require_repos = false` committed:
    `capture` without `--repo` is created with no `repos`. Steps 01–03 and 06 pass on d39ef5e
    (they pin unchanged behaviour); 04 (`update --no-repo`) fails there.
  - 251-check-no-repo, the other-answer case: 01 `W-NO-REPO` on a rule and on a locked
    journal with no `repos` (an ordinary warning), none on `repos = []` (no `W-CANONICAL`
    either) or on named repos; 02 (fix round) `fmt`: `nothing to commit`, `repos = []` kept;
    03 `--staged` reports it for a staged entry only; 04 the same entries with the key
    removed: 0 warnings; 05 `require_repos = false`: 0 warnings. 01, 02, 03 and 05 fail on
    d39ef5e (it reports the key as unknown, `repos = []` as `W-CANONICAL`, and `fmt` removes
    it); 04 passes there only because that `fmt` already removed the empty array.
  - 252-manifest-require-repos: `require_repos = "yes"` is `require_repos must be a
    boolean`, `require_repo` is the unknown key with `did you mean "require_repos"` (fails).
  Unit tests: `neutral.TestRepositories` (the walk's depth, exclusions, store and worktree
  `.git` file) and `entry.TestRenderEmptyRepos`. `scripts/check.sh`: conformance 168
  passed, 0 failed.
  Review round 1 (judge role: Codex, `codex exec` read-only through agent-run), request
  changes, four findings, all handled in the fix round:
  1. major, accepted: `require_repos` was read from the working tree only, and a write
     commits only its own paths, so an uncommitted edit to `false` let `new`, `capture` or
     `update` commit an entry without `repos` into a store whose `HEAD` requires them. Now the
     requirement holds when either the working tree's or `HEAD`'s `memex.toml` sets it (SPEC
     §5.5); case 247 step 09.
  2. minor, accepted as a spec fix: the refusal is preceded by `memex: fetch failed:
     <reason>` when the freshen fetch failed, like every refused write (`writing.end`); §5.5
     said "two lines". It now says standard error ends with the two lines, after that
     advisory. Behaviour unchanged, consistent with the other refusals.
  3. minor, accepted: §4 and `help config` said "every new entry", but `promote` and
     `import` are not affected and `update` creates nothing; both now name the commands.
  4. minor, partly accepted: added `require_repos = false` committed for writes (250 step
     06), `fmt` keeping `repos = []` (251 step 02) and the dirty-manifest regression (247
     step 09). First rejected, a case for implicit attribution from inside a repository, on
     the claim that the runner's home has a random basename; round 2 showed that wrong (the
     home is `<tmp>/home`, and case 158 makes it a repository), so 248 step 02 adds it.
  Review round 2 (Codex, same setup), approve with fixes: (1) minor, accepted: the implicit
  attribution case above; (2) nit, accepted: the B12 note's "refusal order step 6" for the
  alias-link validation now says "(step 7 since B13)". Code: no findings.
  Review round 3 (Codex, same setup) on c630cd7: approve, no findings. The block stays
  `doing` until the operator has reviewed the three coordinator's defaults above at the go
  and the branch is merged; the close is `scripts/next-block.sh done B13` then.
  Open for the operator: `promote` creates an entry and attributes it from the current
  directory like `new`, but the task named only `new`, `capture` and `update`; recommendation:
  a follow-up that applies the same refusal and `repos = []` to `promote` (coordinator's
  default: out of scope here).
- B14 `promote` and required repository attribution (operator's go 2026-11-03, the follow-up
  the B13 note left open). Decisions written into SPEC.md (§4, §5.5, §11.8, Planned in §0):
  - `promote` refuses as `new` does, with `new`'s two lines, at a new refusal-order step 7
    after the id (step 6) and before validation (now step 8), so a repeat of a successful
    `promote` is still the `exists` no-op. Nothing is written, the source included.
  - Only the new entry is concerned. A journal source marked `promoted` is rewritten as `set`
    rewrites it; its `repos` is neither required nor changed.
  - The new entry does not inherit the source's `repos` (implement role's default, for the
    judge and the operator): §5.5 says attribution comes from the current directory and the
    options only, and a promote from the store's own directory would otherwise silently copy
    a journal's repository into a rule that may be broader. The refusal names the retry.
  Edge cases listed before building: the repeat no-op; `--repo` with `--no-repo` (`--repo`
  wins); an uncommitted `require_repos = false` (HEAD's manifest still holds, reusing B13's
  `requireRepos`); a cited non-journal source; the key unset (unchanged, `--no-repo` writes no
  field); a refused promote leaves the source `raw`.
  Cases, run against the binary at af6a1b1 (v0.4.0's tree):
  - 253-require-repos-promote, from the runner's home, `workspace = "~/ws"` with no
    repository. 01 promote a raw journal to a rule without `--repo`: exit 1, the two lines,
    store and commits unchanged, the journal still `raw`. 02 `--no-repo`: created with
    `repos = []`, the journal `promoted` and its `repos = ["alpha"]` kept. 03 the repeat of 01:
    the `exists` no-op. 04 `--no-repo --repo beta` on the now promoted journal: `repos =
    ["beta"]`, the journal only cited. 05 `memex.toml` edited to `require_repos = false`
    without committing, promoting a rule (a cited source): still refused. 06 (judge round 1) a
    501-character summary without `--no-repo`: the repos refusal, not the validation findings
    (step 7 before step 8). 07 (judge round 1) the committed manifest restored, `git init` of
    the runner's home: created with `repos = ["home"]`, the requirement met by attribution.
    01, 02, 05, 06 and 07 fail on af6a1b1; 03 and 04 pin the order and `--repo` winning.
  - 254-require-repos-promote-unset: the same store without the key. 01 promote without
    `--repo`: created, no `repos` field. 02 `--no-repo`: no `repos` field. Passes on af6a1b1,
    by design: it pins unchanged behaviour.
  Open for the operator, not in B14: `set` cannot write `repos = []` (`repos=` removes the
  field), so clearing `W-NO-REPO` for an entry that concerns no repository is a hand edit and
  `memex save`; met 2026-11-03 backfilling 19 entries of the programming store. A `set`
  form for an empty array (for example `repos=[]`) would make it one command.
  Review round 1 (judge: a fresh Claude Opus session through agent-run, read-only, because
  Codex had reached its usage limit until 2026-11-06; operator's choice) on b1ed911: approve,
  two minor (no step for step 7 before validation; none for attribution meeting the
  requirement) and four nits (the `help config` sentence, the `--no-repo` sentence of the
  `promote` page, §11.8's "for `new`", a fixture title with `--repo beta`), all applied.
- B15 `set field=[]` (operator's go 2026-11-03, the open item of the B14 note). Before B15,
  `set <id> repos=[]` wrote `repos = ["[]"]`, a junk repository name that validates (repos
  elements have no pattern), and clearing `W-NO-REPO` honestly was a hand edit. Decisions
  written into SPEC.md (§5.5, §7, §11.7, Planned in §0):
  - `field=[]`, the value exactly `[]`, on an array field is the empty array: `repos = []` for
    repos; on other arrays the canonical form drops it, so it is `field=`. Commit text
    `field=[]`.
  - `[]` is never an element: among comma-separated values, after `+=` or `-=`, it is a
    malformed assignment, exit 2, at refusal-order step 1.
  - Not an array: `[]` stays an ordinary value (`title=[]`), unchanged.
  - `-=` of the last element still removes the field (unchanged; leaving `repos = []` would
    claim "concerns no repository" without anyone saying so).
  - `W-NO-REPO`'s remedy names `memex set <id> repos=[]` instead of the hand edit: Changed
    output, so case 251's expected lines change.
  Cases, run against the binary at e56f500:
  - 255-set-empty-array, a store with `require_repos = true`. 01 `check`: W-NO-REPO with the
    new remedy. 02 `set <id> repos=[]` on an entry without repos: `repos = []`. 03 the repeat:
    `nothing to commit`. 04 `repos=[] tags=[]` on an entry with both: `repos = []`, tags
    gone, commit text `repos=[] tags=[]`. 05 `check`: 0 warnings. 06 `repos=[],alpha`, 07
    `repos+=[]`, 08 `repos-=[]`: exit 2 with the element line, the usage and `Run:` lines,
    nothing changed. 09 `repos=alpha title=[]`: the title is the string `[]` (unchanged
    behaviour). 10 `repos-=alpha`, the last element: the field removed (unchanged). 11
    `--batch` with `repos=[]`: `repos = []`. 01, 02, 04 and 06–08 fail on e56f500 (02 wrote
    `repos = ["[]"]`); 03, 09 and 10 pin behaviour, and later steps differ only by the
    earlier ones' store.
  - 251-check-no-repo: steps 01 and 03 expect the new W-NO-REPO remedy; nothing else changed.
  Review round 1 (judge: a fresh Claude Opus session through agent-run, read-only; Codex at
  its usage limit until 2026-11-06) on 1c30566: approve with fixes, all applied. (1) minor:
  `repos-=x` on `repos = []` removed the field although x was not there (since B13); now a
  `-=` of an absent element changes nothing (§11.7), checked by hand on a scratch store: the
  e56f500 binary pushed the removal, this one prints `nothing to commit`. (2) minor: steps
  12 `repos=alpha,[]` (exit 2), 13 `tags=[]` with no tags and 14 `sources=[] aliases=[]`
  (both `nothing to commit`, no id resolution), 15 a `--batch` line with `repos+=[]` (exit 1,
  `--batch line 1: …`, no usage lines), 16 `repos-=beta` on `repos = []` (`nothing to
  commit`, the field kept). (3) nit: §11.7 says only the exact `[]` is special. (4) nit: the
  `set` page lists all three element forms.
- B16 v0.5.1 follow-ups (operator's go 2026-11-04) of the second reviews of B14 and B15 (fresh
  Claude Fable 5.1 sessions through agent-run, read-only, Codex offline; journal
  2026-11-04-second-reviews-of-memex-b14-and-b15-…). Decisions written into SPEC.md (§0, §5.3,
  §7, §11.7, Planned in §0):
  - An array element that is the empty string is an error on every array field (§5.3),
    `E-FIELD-VALUE` `<field> element "" is empty`; on `tags` the pattern's message stays. One
    validation rule instead of the reviewer's usage error for `--repo=` and `--host=`
    (implement role's default, for the judge and the operator): it also covers `set repos=,`,
    `repos=alpha,`, `repos+=` and hand edits, and both real stores had no such element
    (counted 2026-11-04). `promote --repo=` under `require_repos` is now refused at validation
    (step 8), after the repos step it passes.
  - B15 review 2 finding 1 (`tags+=a,[]` refused although after `+=` the value is one
    element): the code is kept and the spec says so. A value with `[]` as one comma-separated
    part is malformed with every operator, since `repos+=alpha,[]` is almost surely a typo for
    two assignments.
  - B15 review 2 finding 2 (`repos+=beta repos-=beta` on `repos = []` removes the field): kept,
    as B15 decided for `-=` of the last element; §11.7 now says so.
  - Help: the shared `--no-repo` row says it writes `repos = []` under `require_repos`; the
    `set` usage messages list `field=[]`; the `set` page says to quote `repos=[]` in zsh,
    where an unquoted `[]` is a glob.
  - §0 wording: "Refusal of `promote`'s new entry without repos".
  Cases, run against the binary at ce76570 (v0.5.0):
  - 256-empty-array-element, `require_repos = true`, from the runner's home as in 253. 01
    `new rule --repo=` and 02 `new rule --no-repo --host=`: exit 1, `E-FIELD-VALUE repos
    element "" is empty` (`hosts …`). 03 promote a raw journal with no `repos` with
    `--no-repo`: the rule has `repos = []`, the journal `promoted` with still no `repos`. 04
    promote a raw journal with `repos = []` with `--repo beta`: the rule `["beta"]`, the
    journal keeps `repos = []` (03 and 04: B14 review 2 finding 2). 05 `promote` of a cited
    rule with `--repo=`: refused at validation. 06 `set repos=,`, 07 `repos=alpha,`, 08
    `repos+=`: exit 1, nothing changed. 09 `repos+=alpha,[]`: exit 2, the element line. 10
    `repos+=beta repos-=beta` on `repos = []`: the field removed. 11 `check` with a
    hand-written `repos = [""]`: the `E-FIELD-VALUE` finding, exit 1. 01, 02, 05–08 and 11
    fail on ce76570 (each wrote or accepted `[""]`); 03, 04, 09 and 10 pin behaviour.
  - 159-set step 19 and 220-set-batch-refusals step 08: the usage line names `field=[]`.
  Review round 1 (judge: a fresh Claude Fable 5.1 session through agent-run, read-only;
  Codex offline) on 8709238: approve with fixes. (1) minor: `set <id> repos-=` was an
  unspecified no-op; §11.7 now says `field-=` with an empty value is the no-op of removing an
  absent element (kept, not refused: a usage error there would differ from `repos+=`'s
  validation refusal). (2) minor: steps 12 `save` of the step 11 hand edit (refused, exit 1;
  ce76570 pushed it), 13 the hand fix to `["alpha"]` and `save` (pushed, pins), 14 `capture
  --repo=` and 15 `set --batch -` with `repos=,` (the `--batch line 1:` form): 12, 14 and 15
  fail on ce76570. (3) nit: CHANGELOG names `save`. (4) nit: `help check-codes` says to edit
  the file and `memex save`. (5) nit, not taken: whitespace-only names such as `[" "]` stay
  valid; §5.3 forbids only the empty string.
  Review round 2 (judge: another fresh Claude Fable 5.1 session, read-only) on 6d0e1f5:
  approve; every round 1 item checked, case 256 fails on ce76570 exactly where the note says.
  Nits applied: the `--no-repo` rows of the `new`, `capture` and `promote` pages backtick
  `require_repos` and `repos = []`; §5.3 says an empty `sources` id is refused at id
  resolution. Kept by decision: whitespace-only names.
- B17 broken links (the operator's go 2026-11-16, from a retrospective of the operator's two
  real stores: 26 and 1 `[[…]]` that name no entry while `check` reported 0 errors; counted
  again for B17, they are paths like `[[tasks/<id>]]` and `[[journal/<id>.md]]`, ids written
  out beyond the 120-character cap, and former names of an earlier tool). §6 made each of
  them plain text, because none matches the id pattern. Decisions written into SPEC.md (§0,
  §6, §7, §13.1, §13.5, Planned in §0):
  - A new warning `W-BROKEN-LINK`, not an extension of `E-LINK`: the shape is a guess about
    text §6 calls plain, and an error would make the pre-commit hook refuse every edit of an
    entry that already holds such a link (`--staged` checks a staged entry whole), so both
    stores would stop accepting ordinary `memex set` on those entries.
  - The shape: only ASCII letters, digits, `-`, `_`, `.` and `/`, with at least one `-`, `_`
    or `/`. Measured on both stores: it keeps shell tests (`[[ -x … ]]`), `[[:space:]]`,
    `[[link]]` and `[[links]]` out, and finds every path-shaped and over-long link and the
    former names. `[[[<id>]]` (a typo with three brackets) stays plain text: its target
    starts with `[`.
  - The entry meant: a type-directory prefix and a `.md` suffix removed, then an id or a
    single alias; else the §5.4 cap applied as far as it goes without the title (111
    characters, trailing `-` trimmed, `-`, then any 8 hex digits) and exactly one match.
  - In a locked journal body it is an immutable finding, as `W-ALIAS-LINK` is: only a body
    edit corrects it. Most of the hits in the real stores are in old journals.
  - Not in B17 (follow-up for the operator): `new journal` and `capture` could refuse a
    `W-BROKEN-LINK` as they refuse an alias link (§11.2), since a journal body is the one
    place it can never be corrected later. The import keeps such links as the source held
    them and §13.1 allows the warning.
  - The one existing fixture that changes: case 060's `[[2026-1-10-x]]` (a date without its
    zeros, under "Plain text, not links") is still plain text but is now `W-BROKEN-LINK`: a
    mistyped id is what the warning is for. Its stdout gains that line and one warning.
  Review round 1 (judge: a fresh Claude Opus 5.5 session in its own copy, read-only; Codex not
  used) on bce1163: pass with findings, none blocking; gate 173/0 and case 257 failing on the
  binary at 9a5973a confirmed by the judge. Applied once: (1) §6 step 2 says "exactly one id"
  (entries that share an id count as one, as in step 1), with a unit test row; (2) `save`,
  `help writing`, `help concepts` and the `E-LINK` row of `help check-codes` say a link to a
  missing id instead of "a broken link"; (3) `help links` names the single alias and ASCII;
  (4) case 257's plain-text line gains `[[café-x]]`.
- B18 dates and stale tasks (a colleague's brief of 2026-11-17, from two passes over the
  operator's stores that found dates written in titles passing in silence and done tasks left
  open). Design note: `docs/due-and-stale.md`, with the alternatives rejected. Decisions
  written into SPEC.md (Planned in §0): `due` is a date only, on tasks and plans only (the
  brief said any entry; only those two have a status that means "still owed"); `due_when` is
  free text that never fires; `memex due` is a command, not `list --due`; parked is the
  existing `blocked` status (statuses are fixed by §5.2, and a new one would be `E-STATUS` for
  every older memex); the date-in-text hint lives in `memex due`, not in `check` (no third
  severity); `W-OPEN-STALE` reads the last change from the `git log` summary currency already
  runs; `update` gains `--due` and `--due-when` so that a moved date carries its reason in one
  commit. No store format change.
  Implemented on the branch: conformance cases 258 (fields, `new` and `set`), 259 (`memex due`
  text, `--days`, `--hints`, `--json`, the hint pattern), 260 (`W-PAST-DUE`), 261
  (`W-OPEN-STALE`, the commit's own offset, `stale_days` 13/14/0/invalid, a working-tree and a
  staged change), 262 (`update --due`); all five fail on the binary at bb4b345. The usage
  lines of cases 154, 180, 224, 229, 234 and 249 gain `[--due DATE] [--due-when W]` (23
  expect files), nothing else in the suite changed. The help fixture's task "Replace rsync on
  beta" gains `due = 2026-01-20` and its plan a `due_when`, for the `due` page's examples.
  Unit tests: the hint pattern (22 rows), the last-change date and its offset (made to fail by
  reading the date in UTC: the unit test and case 261 both fail), `stale_days` parsing.
  Measured: `memex due` 235–290 ms on 5,000 made-up entries (`scripts/due-bench.sh`), the
  same as `list`; `check` time unchanged. On copies of the operator's two stores: hints 19 and
  0, all 19 real deadlines (one names the first of several dates its body later replaces);
  `W-OPEN-STALE` 20 and 8 with the default 14 days. Found while testing: the pre-commit hook
  runs the `memex` on PATH, so a host with an older memex refuses to commit an entry with
  `due` (`E-FIELD-UNKNOWN`): every machine needs the new version before the first `due`.
  Review round 1 (judge: a fresh Claude Opus 5.5 session in its own worktree, read-only;
  Codex owed, not run) on c908485: pass with findings, none blocking; the judge's gate 178/0
  and the five cases failing on bb4b345 confirmed. Applied once: (1) in a shallow clone a
  parentless commit is the boundary, not a change (§7 "Last changed", unit test); (2) the hint
  ignores inline code and heading lines that end in a date, the form `update` writes (§11.18,
  four rows in the unit test); (3) `due` prints `memex: skipped <path>: due is not valid; run
  memex check` for an invalid `due` or `due_when` instead of dropping it silently (§11.18,
  case 259 step 05); (4) §4 says an invalid `stale_days` keeps the default; (5) §11.17 says
  why a wrong type is exit 1 for `update` (as for `set`); (6) case 258 steps 13–16 pin the
  refusal order of `--due` and `--due-when`, case 259 gains equal dates in two directories and
  a `due_when` task whose body names a date (checked: dropping the `due_when` test from the
  hint fails the case), and case 261 loses the task whose result depended on the clock of the
  seed commit; (7) the `check` page says an uncommitted change counts as today; (8) `due`
  opens the store once.
  Codex review round 1 (on bb4b345..45b1b5d): FAIL, one blocking, five should fix, three
  notes. Revision, once, before a fresh look at the design if it fails again:
  (1, blocking) the fields are store format 2: this memex reads and writes 1 and 2, a format 1
  store reads as before (`due`, `due_when` `E-FIELD-UNKNOWN` "needs store format 2; run memex
  migrate", `stale_days` `E-MANIFEST` the same way), `init` and `import` write 2, and the new
  `memex migrate [--to N]` (§11.19) moves a store to 2 or back to 1; an older memex fails fast
  on a format 2 store. The answer (format 2, not a sidecar file) and what it costs are in the
  design note, "Compatibility". (2) An absent `stale_days` is off; `init` and `migrate` write
  14 (case 264). (3) In a shallow clone a task last changed at the boundary is reported once
  the boundary is old enough, "or earlier" (case 268, unit test). (4) `due` checks every field
  it reads and reports what it skips: stderr, a count line, `skipped` in the JSON (case 265,
  unit test). (5) Control characters in `title`, `summary`, `due_when` are E-FIELD-VALUE in a
  format 2 store and escaped in `due`'s text output (case 266, unit test). (6) `W-OPEN-STALE`
  skips a task with `due` or `due_when` (case 267); no other exemption. (7) Today per machine,
  in §2, the `due` page and the note. (8) Hints labelled as guesses, the two past-date
  examples in case 269 and the unit test. (9) `scripts/due-bench.sh` checks exit codes and
  output before timing, which found the made-up store's due tasks unreadable (fixed).
  Cases 264–269 checked to fail on the binary at 45b1b5d with their stores at format 1 (that
  binary refuses format 2 as a whole), 263 (`migrate`) fails there on every step. Existing
  cases changed on purpose: the version line (format 2) in the runner and its tests; 035 and
  204 use format 3 as the newer format; 090, 150, 203 and 244 expect `format = 2` and
  `stale_days = 14` from `init`/`import`; 258–262 and the help fixture are format 2 stores
  (261 messages gain the `--due` clause); 259 the hint labels and `skipped`.
  Review round 2 (judge: a fresh Claude Opus 5.5 session in its own worktree, read-only;
  Codex owed, not run) on 3e9737b: pass with findings, none blocking; gate 185/0 and four
  Codex fixes confirmed by mutation (cases 264, 265, 266, 267, 268). Applied once: (J1)
  `migrate` refuses a store with uncommitted changes, and `check --staged` validates the whole
  store when `memex.toml` is staged (case 263 steps 14–16); (J2) moving to 2 does not count
  the "stale_days needs store format 2" finding (step 17); (J3) the importer makes a summary
  with a control character one line (unit test); (J4) `migrate` says when it wrote
  `stale_days = 14`; (J5) `1 entry carries`.
  Rebased onto v0.5.2 (a10e07b) on 2026-11-22 for its merge: main's case 258 (the save
  guard) took B18's first number, so B18's cases 258–269 are now 259–270 (each one up); the
  case numbers in the notes above are the ones before the rebase. The SPEC §0 rows and the
  CHANGELOG entries of both sides are kept (B18's under Unreleased, after 0.5.2).
