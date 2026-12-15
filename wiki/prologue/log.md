---
id: log
title: Wiki Log
lifecycle: current
description: "Append-only timeline of wiki maintenance activity."
---
# Wiki Log

Append-only timeline of wiki maintenance activity.

## [2026-12-15] ops | bump Go 1.27.5, harden CI scans, and release v1.7.2

- Bumped `go.mod` to `go 1.27.5` and updated `.github/workflows/test.yml` and `.github/workflows/release.yml` to track Go `'1.27.x'` with `check-latest: true`.
- Removed the `govulncheck` stdlib filter in `test.yml` so Go standard library advisories fail CI, and switched `gosec` to `go run` on the runner toolchain.
- Updated `README.md`, `CONTRIBUTING.md`, and `CHANGELOG.md` for `v1.7.2`. See [release.md](../operations/release.md).

## [2026-12-04] ingest | add Antigravity skill support and selective --tools init

- Added six Antigravity skills (`wiki-seed`, `wiki-ingest`, `wiki-query`, `wiki-plan`, `wiki-save`, `wiki-upgrade`) under `.agents/skills/` in `scaffold/` and the repository root. Each skill points to `.wiki-instructions/wiki-maintainer.md` and its canonical workflow file.
- Added `--tools=<auto|all|list>` on `init` and `sync-prompts`, plus `tools = [...]` in `.wikirc` (supporting `antigravity`/`gemini`, `claude`, `copilot`, `pi`, `all`, and `auto` detection from repo markers and agent env vars). See [config.md](config.md) and [repo-map.md](repo-map.md).
- Wired `.agents/skills` into `init`, `sync-prompts`, root `AGENTS.md` shims, benchmark stripping (`prepare.sh` and `bench.py`), and safety, audit, and integration tests. See [repo-map.md](repo-map.md).

## [2026-11-23] audit | v3 audit — tilde-fence lint fix, performance passes, and .wikirc.example sync

- Updated `markers` and `duplicate-content` in `internal/lint/checkers_freshness.go` to use `model.FenceTracker` so `~~~` fenced code blocks are skipped consistently, and switched `duplicate-content` to iterate `shared` pairs directly (`O(|shared|)` instead of `O(P^2)`).
- Reduced redundant allocations and subprocess calls in `internal/engine/impact.go` (precomputed page lowercasing in fuzzy mode) and `internal/engine/check.go` (map lookup for `nonWikiChanged` and per-run `CommitExists` cache).
- Synced [.wikirc.example](../../.wikirc.example) with [config.md](config.md) (`base_ref`, `issue_pattern`, `schema_version`, `context_max_pages`, `context_max_bytes`, and path-segment `ignore` rules) and added regression tests in `internal/lint` and `internal/audit`.

## [2026-11-23] ingest | governance parity: benchmark skill, additive JSON, decision page

- `init` installs the `wiki-benchmark` skill in `.claude/skills/wiki-benchmark/`. `make bench-test` runs its Python tests. See [repo-map.md](repo-map.md).
- Every `--json` response carries `meta`, and a failure carries `error_code`. The richer fields are additive. See [schema.md](schema.md).
- The decision page [governance-parity](../decisions/governance-parity.md) records what was ported, the known limits, and the upgrade commands.

## [2026-11-23] refactor | prompt set aligned with sibling; four prompts retired

- The shipped prompts are now `seed`, `ingest`, `query`, `plan`, `save`, and `upgrade`. The prompts `onboard`, `lint`, `refresh`, and `watch` are retired. Their CLI commands stay. See [index.md](../index.md).
- `sync-prompts` and `init` delete a retired prompt only when it is unchanged. An edited retired prompt moves to `<name>.bak`. See [repo-map.md](repo-map.md).
- `/wiki-seed` records open questions in an `## Open questions` section of [repo-map.md](repo-map.md).

## [2026-11-23] ingest | governance parity: health command, why and stop-condition templates, markers

- Added `wiki-engine health`: advisory maintenance signals that exit `0` and never fail CI. See [repo-map.md](repo-map.md).
- Added `## Why` and `## Stops applying when` to the page templates, and `schema --section conventions` for the rationale marker, contradiction flag, writing language, data protection, and log rotation. See [schema.md](schema.md).
- The `markers` lint check now skips the open rationale marker and contradiction flag. See [lint.md](../operations/lint.md).

## [2026-11-23] ingest | controlled tag vocabulary

- Added the optional `<wiki_dir>/vocabulary.yaml` and the `vocabulary` lint check (`schema` group). `init` creates the file and never overwrites it. See [lint.md](../operations/lint.md).

## [2026-11-23] fix | second audit fixes — option injection, symlink write-through, ownership, upgrade trust

- Git calls now reject option-like ranges and `default_diff` values, and `init`/`sync-prompts` refuse to write through symlinks; `sync-prompts` deletes only engine-owned files. See [audit-v2-fixes](../decisions/audit-v2-fixes.md).
- `upgrade` verifies provenance only through `gh attestation verify`, validates the release tag, and refuses downgrades. See [release.md](../operations/release.md).
- Usage errors exit `2`, empty JSON lists encode as `[]`, and `refresh --json` emits one object. See [repo-map.md](repo-map.md) and [config.md](config.md).
- Integration tests no longer fail on `grep -q` closing the pipe early, and they cover the security fixes.
- The decision page also records the limits left in place.

## [2026-11-23] ingest | parity improvement plan implementation (Phases 0–9)

- Implemented strict path containment (`internal/paths`) across `.wikirc`, `init`, `sync-prompts`, `summary`, graph traversal, and source resolution.
- Replaced hand-written frontmatter parser with `gopkg.in/yaml.v3` in `internal/model`; added typed page IDs, page types (`concept`, `entity`, `incident`, `decision`, `runbook`), separate authority `lifecycle` vs workflow `status`, `related`/`depends_on`, structured `sources`/`references`, and single-read `WikiSnapshot`.
- Rebuilt linting into single-read `internal/lint` with grouped selectors (`schema`, `links`, `graph`, `freshness`, `security`) and idempotent `wiki-engine lint --fix`; migrated repo wiki pages to v2 frontmatter.
- Unified Git change discovery (`internal/git`) with merge-base, renames, deletions, working-tree, and untracked files; added `wiki-engine check` (exit 0/1/2), exact-by-default `impact` with match reasons (`--fuzzy` opt-in), field-weighted search ranker (`search --ranked` / `relevant`), graph `schema_version: "2"` with `--include-sources`, bounded `context`, embedded `wiki-engine schema`, idempotent `init` reconciliation + `--wiki-dir` rename, fail-closed `upgrade` (`--from-source`, provenance, size/path caps), and SHA-pinned CI + attested releases.

## [2026-09-20] test | coverage pass — cmd 14.3%→65.0%, engine 81.2%→86.5%, upgrade 69.9%→70.5%

- `cmd/wiki-engine`: stdout-capture table tests for every `runEngine` success path (list/search/stats/context/graph/summary/relevant/impact/lint/changed/candidates/refresh/watch --once), plus a subprocess re-exec harness for `main()` paths that `os.Exit` (usage, unknown command/flag, JSON envelope, version, strict graph failures). `usage`, `runInit`, `runSyncPrompts`, `runWatchCycle` covered directly.
- `internal/engine`: git-backed fixture (base branch + feature branch, mirroring the repo's `master...HEAD` usage) for `Candidates`, `Refresh` (early-return + full report), and a real `WatchOnce` (clean → source change → lint-gate failure).
- `internal/upgrade`: `replaceExecutable` success (content, 0755 mode, no temp leftovers) and missing-directory error path.
- **Semantics noted, not changed:** `Changed`/`Candidates`/`watch`/`refresh` use `git diff --name-only <range>` — committed diffs only. Uncommitted working-tree edits are invisible until committed. Documented behavior (diff-range based), but worth a decision: mid-session ingest is blind before the first commit.

## [2026-09-20] audit | round 2 — checker lifecycle consistency, shared path resolution, label accuracy, template drift

- `referencesChecker` now skips legacy/deprecated pages (matching orphans/leaf-pages): archived pages may reference retired files. Regression test added.
- Extracted shared `sourcePathExists` helper; external-links and references checkers no longer duplicate page-dir-then-repo-root resolution.
- Removed dead nil-guard for unlinked in BuildGraphView (ActiveUnlinkedPages always returns a slice).
- Warning label corrected to "active pages unreachable from index.md" — ActiveUnlinkedPages is reachability-based, not index-links-based.
- Removed redundant duplicated-fixture block in TestNeighborhood.
- Docs: repo-map lint row now enumerates the references checker; scaffold query workflow template aligned with the live wiki page (graph navigation).
- Lesson filed: checkers share one lifecycle contract.

## [2026-09-20] audit | code/prompt/doc audit after references feature — two graph logic gaps fixed, parser deduped, docs aligned

- Fixed `graph --json <page>` silently ignoring the page argument — now returns neighborhood JSON (backlinks/links/references).
- Fixed `graph <page> --strict` exiting 0 on an unhealthy wiki — the neighborhood is computed once before mode dispatch so every branch shares the strict gate.
- Deduped front matter parsing: `parseTags` and `parseReferences` now share `parseInlineList`; fixed a stale comment claiming first-colon splitting.
- Docs aligned: repo-map graph row + JSON shape note, query workflow, release verification (`graph --strict` added to gates), wiki README shell-first navigation, SKILL.md good-page bullet.
- Three lessons filed in lessons.md: front matter vs prose checkers, authoritative declared refs, mode×flag test coverage.
- Integration suite extended: JSON neighborhood, strict+neighborhood negative case.

## [2026-09-20] ingest | `references` front matter — typed cross-references (source/external/issue)

- New front matter field `references` — single-line bracket list of typed cross-references: `source:<repo path>` (validated to exist), `external:<url>` (http/https), `issue:<KEY>` (tracker pattern). Parsed by `ParseFrontMatter` (first-colon split, known-type prefixes).
- Graph integration: references are annotations, never edges. `graph <page>` renders a `== references ==` section; graph JSON carries `references` per node; tree view and traversal semantics unchanged.
- New `references` lint checker: flags missing source files, scheme-less URLs, malformed issue keys, unknown types. Registered in allCheckers (`--check=references` works).
- `impact` precision: pages with declared `source:` refs match only on exact declared paths — prose mentions no longer create false positives. Pages without refs keep the basename text-scan fallback.
- Dogfooded on repo-map.md, release.md, lint.md. Contract documented in schema.md (repo + scaffold). Prompt layers updated (wiki-maintainer checklist item, query workflow, pi skill).

## [2026-09-20] ingest | new `graph` command — node-based navigation map

- Added `wiki-engine graph`: ASCII navigation tree from `index.md` (diamonds/cycles as `↰` markers), `graph <page>` neighborhood view (backlinks + outgoing links), `--json` structured output (nodes/edges/unlinked/stats/issues), `--dot` Graphviz export, and `--strict` (exit 1 on orphaned pages or graph issues: duplicate edges, self-loops, broken links).
- Reused the existing BFS graph builder (`BuildWikiGraph`, `ActiveUnlinkedPages`, `SortNodes`); new code is additive in `internal/engine/graph_view.go`. `WikiGraphJSON` gained `stats`/`issues` fields; `context --active` output is unchanged in shape.
- Surfaced previously silent broken-link drops: BFS skips unreadable targets, so `BuildGraphView` re-derives broken links from active nodes via `BrokenLinks`.
- Prompt layers updated (scaffold → embedded FS → sync-prompts): wiki-maintainer, query, and pi skill now document `graph` navigation usage.
- Docs updated: repo-map command table, query workflow, README core commands.

## [2026-09-19] ingest | v1.0.0 and v1.0.1 released — PR #10 merged, upgrade redirect hotfix

- **v1.0.0 released**: first semantic-versioned release. PR #10 merged all three audit-fix rounds into master; CI green (test, audit, lint, golangci-lint, race, integration). Release workflow built and uploaded assets for linux/darwin amd64+arm64 and windows amd64 plus `checksums.txt`.
- **CI fix en route**: `golangci-lint-action` bumped v6 → v7 (v6 rejects golangci-lint v2).
- **v1.0.1 hotfix**: `upgrade` now follows redirects when downloading release assets and `checksums.txt` — GitHub serves them via 302 redirects to signed storage URLs, so the checksum-verified download path had been silently falling back to `go install` on every real upgrade. Found during post-release verification (old binary hit `status: 302`); fixed with a dedicated redirect-following download client, covered by `TestRunFollowsAssetRedirects`, and verified end-to-end against the real GitHub release (download → checksum match → in-place replace → `upgraded to v1.0.1`).
- Closed todo #57: releases now use clean `vX.Y.Z` tags (`v1.0.0`, `v1.0.1`).
- Cleaned up: removed the completed audit plan; `sync-prompts` re-run in this repo (no drift).

## [2026-09-19] fix | pre-1.0 audit fixes — data safety, JSON contract, lint gate, unix ergonomics

Waterfall fix round for the code & prompt audit (branch `feat/audit-fixes`, plan in `PLAN.md`).

- **Critical:** `sync-prompts` no longer deletes user-owned files in the sync directories (only wiki-managed `wiki-*` files, the `.pi/skills/wiki/` tree, and the retired migrate-shims/summarize list are cleaned up). `diff` now fails loudly on invalid git refs instead of printing everything as "added" with exit 0.
- **JSON contract:** `--json` is honored by every command including `version`/`init`/`sync-prompts`/`upgrade`; fatal errors emit the `{ok:false, error}` envelope in JSON mode; the envelope docs now match the `omitempty` reality.
- **Lint gate:** unknown `--check=`/`--skip=` names fail loudly; `--skip=all` is rejected; a missing wiki dir produces one diagnostic instead of a checker-failure flood; invalid `fail_severity` warns and falls back to `warn`.
- **Context:** plain-text `context --summarize` now prints per-page previews and line counts; `--active --summarize` is rejected instead of silently ignored; `wiki-maintainer.md` now recommends `context --summarize`.
- **Hygiene:** `headings`/`search`/`refresh` propagate errors; per-file FD hygiene in `markers` and zip extraction; `upgrade` verifies the replacement binary by running `version`.
- **Unix ergonomics:** `--` flag terminator for `search`/`impact` (also protects literal `--json`); `-h`/`--help` works after any command.
- **Prompts:** `onboard.md` shim now lists all seven slash commands; `upgrade.md` wording matches the new verification behavior; repo-map `changed` row no longer claims ignore filtering.

## [2026-08-16] ingest | 1.0 release readiness — polish, upgrade tests, tooling, docs

- Phase B polish: added `scanner.Err()` checks across `internal/engine/engine.go`, `internal/engine/engine_lint.go`, and the `impact` stdin loop in `cmd/wiki-engine/main.go`; split `WriteString(x + "\n")` concatenations in `Refresh`; CLI commands now reject unknown flags via `validateCommandArgs` (unit-tested); `.wikirc` loading warns on unknown keys; `changed` errors hint that git and a git repository are required.
- Closed todo #54: `internal/upgrade/upgrade.go` gained an injectable `run(baseURL, executablePath)` and a stub-able `fallbackInstaller`; `upgrade_test.go` now drives the download path with httptest servers (success, checksum mismatch, no-asset fallback, latest-tag 404 fallback, extraction failure).
- Tooling: added `.golangci-lint.yml` (v2 config — errcheck, govet, staticcheck, ineffassign, unused, misspell) and a `make golangci-lint` target; CI `test.yml` now runs golangci-lint and `go test -race ./...`.
- Docs: added `CHANGELOG.md`, `CONTRIBUTING.md`, and `SECURITY.md`; `README.md` gained prerequisites, supported platforms, and a versioning & compatibility policy; added the release runbook `wiki/operations/release.md`; todo #57 updated with the clean-tag plan (v0.7.0, then v1.0.0).

## [2026-08-16] lint | log-tail showed oldest entries instead of most recent

- Fixed a logic bug in `LogTail`: entries are prepended newest-first (the `log-chronology` checker enforces descending dates), but the function sliced the *last* N headings — so `log-tail` and the `context` recent-log section returned the oldest entries. It now keeps the first N (most recent). Added an ordering assertion to `TestLogTail` and clarified the `repo-map.md` subcommand description.

## [2026-08-15] lint | audit hardening — repo-wide reference integrity

- Removed the wiki-root fallback in the `cross-page-links` checker: links are now strictly page-relative, so a subdirectory page must use `../` to reach siblings. The fallback had masked the `prologue/config.md` → `operations/lint.md` class of broken link.
- Added `internal/audit` — Go tests that run under `go test ./...` and the new `make audit` target: strict wiki/scaffold link resolution, front matter + `superseded_by` validation, graph reachability, duplicate basenames, active leaves, `wiki/<path>.md` references in all non-wiki `.md` files, `.wiki-instructions`/`.pi` vs `scaffold/` identity, and embedded-scaffold sync. Wired into CI.
- Fixed remaining flat references the new audit surfaced: root `README.md` wiki-contract tree, `scaffold/wiki/operations/ingest.md` prose refs, and the page-relative links in `config.md`.
- Documented strict page-relative links and the `make audit` step in `operations/lint.md`, the lint workflow, and the wiki-maintainer checklist.

## [2026-08-15] ingest | organized wiki structure — todo #58 (issue #5)

- Implemented the organized wiki layout: `index.md` and `README.md` stay at the root, `prologue/` holds `schema.md`, `repo-map.md`, `phases.md`, `log.md`, `config.md`, `decisions/` holds `lessons.md`/`todo.md`/`improvement-plan.md`, and `operations/` is unchanged.
- Engine: added canonical-path resolution in `internal/engine/paths.go` — `log.md`, `phases.md`, `schema.md`, `repo-map.md` resolve at `prologue/<name>` first with legacy flat-layout fallback; `required-files` accepts either layout; leaf-pages/stale-content exemptions are canonical-aware. Back-compat verified by existing flat fixtures and a new integration-test block.
- Scaffold: reorganized `scaffold/wiki/` with placeholder category pages (`decisions/example.md`, `architectures/example.md`); `init` now rewrites the scaffolded `.wikirc` `wiki_dir` to the requested dir name and prints the new `prologue/` next-steps paths.
- Dogfood: migrated this repo's own `wiki/` to the new layout and updated `.wiki-instructions/` + `.pi/skills/wiki/SKILL.md` path references (`wiki/log.md` → `wiki/prologue/log.md`, etc.).

## [2026-08-15] ingest | filed GitHub issue #5 as todo #58

- Added issue #5 (Define a wiki organized structure — group related pages into subdirectories like `prologue/`, `decisions/`, `architectures/`, with `index.md` at the root) to the backlog as todo #58. The design would touch the scaffold layout, `required-files`/`orphans`/graph handling, and the `wiki_dir` remap in `init`.

## [2026-08-15] ingest | audit follow-up — docs, backlog restoration, CLI hardening

Follow-up to the 2026-08-15 deep audit of the project concept, work loop, and documentation gaps.

- Restored the three backlog items dropped from `wiki/todo.md` during the progress.md cleanup (#9 agy integration, #31 wiki template system, #32 multi-repo aggregation) — the previous log entry claimed 5 items were tracked but only 2 remained. Added #57 for release tag naming.
- Added `fail_severity` documentation to `wiki/config.md`, the `repo-map.md` config table, `scaffold/.wikirc`, and `.wikirc.example` — it was previously only in the root README.
- Corrected `upgrade` descriptions in `README.md`, `wiki/repo-map.md`, and the CLI usage text: `upgrade` downloads the checksum-verified GitHub release binary with `go install` as fallback.
- Added a JSON Output Contract section to `wiki/repo-map.md` (`{ok, data, error}` envelope, `lint --json` exit behavior, `context --active --json` nodes/edges, `watch --once --json`).
- Added the missing dated heading to the original bootstrap entry at the bottom of this file.
- `wiki-engine watch --once` now exits 1 when the lint gate fails (matching `lint` exit semantics); documented in `repo-map.md` and `config.md`.
- Removed the dead `active` parameter from `engine.Context()` — `context --active` is served by `BuildWikiGraph()`.
- Added wiki-dir containment to `engine.Summary()` with a path-traversal unit test.
- `wiki/phases.md` gained a post-completion maintenance-mode note; `wiki/index.md` gained a prompt-workflow cross-reference; the deprecated `improvement-plan.md` banner now warns its numbers are historical.
- Rebuilt `bin/wiki-engine` at HEAD. Legacy release tags stay in place because `upgrade` asset URLs embed them; the next release should use a clean `vX.Y.Z` tag (todo #57).

## [2026-08-14] lint | document graph navigation and search in all instruction layers

- Audit found the graph feature was only taught as a health check, not as a map. Added a "Graph Navigation & Search" section to `wiki-maintainer.md`: hierarchical map (`context --active --sort=topo`), recency map (`--sort=chrono`), machine map (`--json context --active` nodes/edges/unlinked), following `->` edges, and map-then-search flow.
- Updated the query workflows (canonical prompt + live and scaffold `operations/query.md`) to map first, then search/relevant, then read along edges.
- Added `wiki-engine context --active --sort=topo` to `wiki/README.md` shell-first navigation and to the pi.dev skill quick reference.
- Propagated via `make sync-scaffold` + `wiki-engine sync-prompts`.

## [2026-08-14] lint | removed progress.md, slimmed todo.md to open backlog

- Deleted the root-level `progress.md` — its completion records are redundant with `wiki/log.md` and git history, and it was durable knowledge living outside the wiki.
- Rewrote `wiki/todo.md` to track only the 5 open items (agy integration #9, recursive .wikirc lookup #25, wiki templates #31, multi-repo aggregation #32, upgrade download-path tests #54). All completed tiers were dropped; history stays in `log.md`.
- Updated the index catalog description.

## [2026-08-14] lint | leaf-pages checker enforces wiki connectivity

- Added the `leaf-pages` checker (17th): flags active pages with no outgoing links at info severity — visible but non-failing by default (`fail_severity` defaults to `warn`). `log.md` is the only exempt leaf.
- CLI now prints info-level issues even when lint passes ("wiki lint OK (info issues above)") so non-failing reminders are not hidden.
- Cross-linked the scaffold wiki templates (README, schema, phases, repo-map, operations/\*) so a fresh `wiki-engine init` produces an already-connected wiki with zero leaf warnings.
- Documented the checker in `schema.md`, `operations/lint.md`, `repo-map.md`, `README.md`, and the canonical `.wiki-instructions/`; propagated via `make sync-scaffold` + `wiki-engine sync-prompts`.

## [2026-08-14] lint | enforce cross-linking in schema, operations, and instructions

- Added a "Cross-Linking Rules" section to `wiki/schema.md` and the scaffold template: every active page must link to its related pages, `index.md` remains the reachability root, `log.md` is the only intentional leaf, and `wiki-engine context --active` verifies connectivity after edits.
- Updated the ingest/query/lint operations docs (live + scaffold) with cross-link steps and checks so the rule is part of the repeatable procedures.
- Extended the canonical `.wiki-instructions/` maintainer checklist (rule 7) and the ingest/refresh/query/lint/watch prompts to cross-link on every write and verify the graph after linting.
- Propagated via `make sync-scaffold` + `wiki-engine sync-prompts`.

## [2026-08-14] lint | cross-linked wiki pages into a navigable graph

- Converted plain-text page references into standard relative Markdown links across `README.md`, `schema.md`, `phases.md`, `repo-map.md`, `config.md`, `lessons.md`, `todo.md`, and the three `operations/` pages.
- The active graph is no longer a star: pages now encode their conceptual relationships (`schema → operations/config`, `repo-map → config/lint/ingest`, `operations → index/log/schema/config`, etc.) so `wiki-engine context --active` gives agents real traversal paths.
- Replaced the stale `improvement-plan.md` reference in `todo.md` with links to `repo-map.md` and `lessons.md`.

## [2026-08-14] lint | reference-style link checker, improvement plan retirement

- Added a warn-level reference-style link check (`[text][ref]`) to the markdown-format checker with unit tests (improvement plan Goal 4, optional item).
- Deprecated `wiki/improvement-plan.md` (`superseded_by: repo-map.md`) after folding its Part 7 design decisions into `wiki/lessons.md`.

## [2026-08-14] ingest | 2026-08 audit fixes — release loop, cache removal, symlink distribution, git staleness

Triggered by the 2026-08-14 deep audit of the project concept, work loop, and gaps.

- `.github/workflows/release.yml` — assets packaged as `wiki-engine_<tag>_<goos>_<goarch>.{tar.gz,zip}` with a generated `checksums.txt`, matching what `wiki-engine upgrade` expects (the checksum verification path is now reachable).
- `internal/upgrade/upgrade.go` — shared HTTP client with 30s timeout.
- Removed `internal/engine/engine_cache.go` — the `.wiki/.cache.json` layer was write-only dead code; dropped `cache_enabled`/`cache_max_mb` config keys and `lint --rebuild-cache`.
- `internal/config/config.go` — `parseFloat` accepts 0 so `duplicate_threshold = 0` disables the checker; exported `ParsePositiveInt` (was duplicated in main.go).
- `cmd/wiki-engine/main.go` — `context` defaults to `context_summarize`; `watch` honors `watch_interval = 0` (exits with guidance, `--once` unaffected); `--json init` uses filtered args; lint JSON emits `ok:false` on failure; `impact` no longer blocks on an interactive stdin; usage text refreshed.
- `internal/scaffold/scaffold.go` — `init`/`sync-prompts` write tool-layer files as symlinks to `.wiki-instructions/` (regular-copy fallback where symlinks fail); `init` preserves an existing `.wikirc`; wired `/wiki-watch` into `.github/prompts/` and `.claude/commands/`.
- `internal/engine/engine_lint.go` — stale detection now uses git last-commit dates (mtime fallback outside git); heading checker skips fenced code blocks; inline-code detection is span-based instead of backtick counting; `Lint()` delegates to `LintWithOptions()`.
- `internal/engine/graph.go` — added `ActiveUnlinkedPages()`; `context --active` warns about active pages not reachable from `index.md`.
- `.github/workflows/test.yml` + `Makefile` — integration suite runs in CI (`make integration`); added a scaffold-sync drift guard.
- Wiki sweep — repo-map, config, schema, todo, progress, and the pi.dev skill refreshed; `.wikirc` templates standardized and cache keys removed.

## [2026-06-10] ingest | checksum verification, prompt restructures, bookkeeping

- Added checksum validation to self-upgrade, downloading GitHub release asset, computing SHA-256 hash, and verifying against checksums.txt.
- Completed Phase 3, restructured instructions under `.wiki-instructions/` to support `context --active`, integrated shims, and created `wiki-lint`.
- Completed Phase 4 CI check consolidation, simplifying workflows to run `make lint`.
- Completed Phase 5 code cleanup, removing dead helper functions (`jsonOK`, `jsonErr`, `cachedList`) and wrapping loop file handles with anonymous defers.

## [2026-05-28] ingest | summarize mode, config docs, coverage, cache limit

- Added `--summarize` flag to `wiki-engine context` for progressive disclosure (opt-in via `context_summarize`)
- Added `.wiki-instructions/summarize.md` — separate agent prompt for large wikis
- Added `wiki/config.md` — full `.wikirc` configuration reference page
- Added `.wikirc.example` with all 10 config keys documented
- Added `cache_max_mb` to cap `.wiki/.cache.json` size
- Coverage: config 63→97%, engine 54→68%, scaffold 82%
- Fixed cache self-invalidation bug (`.cache.json` mtime skew)

## [2026-05-28] ingest | hardening — duplicate detection, stale content, watch mode, cache, diff, integration tests

- Added `duplicate-content` and `stale-content` lint checkers (configurable via `.wikirc`)
- Added `external-links` checker to validate wiki→source-file references
- Added `wiki-engine diff <from> <to>` — git-aware wiki change report
- Added `wiki-engine watch [--once]` — polling change detection + lint
- Added `wiki-engine impact <file...>` — maps changed files to wiki pages
- Added `.wiki/.cache.json` with mtime-based invalidation (`cache_enabled` config)
- Added `duplicate_threshold`, `stale_days`, `watch_interval`, `cache_enabled` to `.wikirc`
- Added watch agent prompt (`.wiki-instructions/watch.md`)
- Added 14-scenario integration test suite (`test/integration_test.sh`)
- Bootstrap: created `.pi/skills/wiki/SKILL.md` via `wiki-engine sync-prompts`
- Updated `wiki/repo-map.md` with new commands, config keys, architecture entries
- Fixed heading hierarchy checker to skip HTML comments
- Updated README.md for all commands, config keys, pi.dev support

## [2026-05-28] ingest | smart context, enhanced lint, pi.dev support, new commands

Major feature batch: composable lint checker system (9 checkers), four new CLI commands (stats, context, summary, relevant), pi.dev Agent Skills integration, and `--json` output support across all commands.

**Added:**
- `internal/engine/engine_lint.go` — Checker interface with 9 implementations: required-files, index-links, cross-page-links, orphans, heading-hierarchy, log-headings, log-chronology, markers, phase-consistency. `Lint()` now composes checkers, reports with severity levels (error/warn/info), and returns structured `Issue` objects.
- `internal/engine/engine.go` — new types and methods: `Stats()`, `Context()`, `Summary()`, `Relevant()`, `JSONOutput` helpers.
- `cmd/wiki-engine/main.go` — 5 new subcommands: `stats`, `context [--minimal]`, `summary <page>`, `relevant <query> [n]`. `--json` flag support on all commands.
- `scaffold/.pi/skills/wiki/SKILL.md` — pi.dev Agent Skills standard skill wrapping all wiki workflows.
- `scaffold/.wiki-instructions/*` — updated all workflow prompts to use `wiki-engine context` instead of listing 4+ files to read (reduces context tokens ~80%).
- `.github/workflows/test.yml` — CI pipeline: vet, test, build on push/PR.
- `wiki/todo.md` — 32-task improvement backlog ranked by difficulty.

**Source changes:**
- `internal/engine/engine.go` — removed monolithic `Lint()`, added `Context()`, `Summary()`, `Relevant()`, `Stats()`
- `internal/engine/engine_lint.go` (new)
- `cmd/wiki-engine/main.go` — JSON output, new commands
- `internal/scaffold/scaffold.go` — added `files/.pi` to `SyncPrompts`
- `internal/scaffold/scaffold_test.go` — pi skill verification
- `scaffold/.pi/skills/wiki/SKILL.md` (new)
- `scaffold/.wiki-instructions/*` — updated context sections

**Changed:** `Lint()` now returns `LintResult{OK, Messages, Issues}` — backward compatible via `Messages` field. Cross-page link checker strips inline code to avoid false positives.

**Needs human review:** agy CLI integration (deferred — needs research on agy's command format).

Triggered by a gap analysis that revealed the intelligence layer (prompts, instructions) was Copilot-specific. Claude Code users had no guided workflows.

**Added:**
- `scaffold/.wiki-instructions/` — canonical workflow definitions. Six files: ingest, query, refresh, onboard, migrate-shims, wiki-maintainer.
- `scaffold/.claude/commands/` — Claude Code custom slash commands (symlinks to `.wiki-instructions/`).
- `syncEmbeddedDir()` helper in `internal/scaffold/scaffold.go` — extracted from `SyncPrompts()`, now syncs `.wiki-instructions/`, `.github/`, and `.claude/commands/`.
- `Makefile` — `sync-scaffold` now uses `cp -rL` to dereference symlinks (go:embed resolves symlinks at build time, but `cp -rL` makes the embedded FS self-contained).
- Tests updated: `TestInit` and `TestSyncPrompts` now verify `.wiki-instructions/` and `.claude/commands/` files.

**Source changes that drove this entry:**
- `scaffold/.wiki-instructions/*` (new), `scaffold/.claude/commands/*` (new)
- `scaffold/.github/prompts/*` — regular files → symlinks to `.wiki-instructions/`
- `scaffold/.github/instructions/*` — regular file → symlink
- `scaffold/AGENTS.md`, `scaffold/CLAUDE.md` — updated shim text to reference both tools
- `internal/scaffold/scaffold.go` — `SyncPrompts()` refactored
- `internal/scaffold/scaffold_test.go` — expanded checks
- `cmd/wiki-engine/main.go` — CLI messages updated
- `internal/upgrade/upgrade.go` — post-upgrade message updated
- `internal/config/config_test.go` — fixed duplicate `package config` bug
- `README.md` — documented new structure and supported tools table

**Changed:**
- `.github/prompts/` and `.github/instructions/` are now symlinks in both scaffold/ and live project.
- `cp -rL` replaces `cp -r` in make sync-scaffold.
- `SyncPrompts` scope expanded from `.github/` only to all three instruction layers.

**Key design principle:** Use symlinks for DRY, not duplicated files. `go:embed` follows symlinks at compile time so no runtime changes needed. Tool-specific directories are symlink shims pointing to a single canonical source.

**Needs human review:** Verify that `make build` and `wiki-engine init` still produce correct output in a clean target repo.

## [2026-04-17] ingest | AI entrypoint gap (shim files)

Triggered by recognising that non-Copilot AI tools (Claude Code, cursor, etc.) have no path to the wiki without AGENTS.md/CLAUDE.md shims.

**Added:**
- `scaffold/AGENTS.md` and `scaffold/CLAUDE.md` — shim templates that redirect to `wiki/index.md`.
- `syncShims()` internal helper in `internal/scaffold/scaffold.go` — create-only semantics, called by both `Init()` and `SyncPrompts()`.
- 4 new tests in `internal/scaffold/scaffold_test.go` (9 total, all passing).
- `wiki/lessons.md` — 4th entry: AI entrypoint gap.
- `wiki/repo-map.md` — updated scaffold section, high-signal area, and init subcommand description.

**Source changes that drove this entry:**
- `scaffold/AGENTS.md` (new), `scaffold/CLAUDE.md` (new)
- `internal/scaffold/scaffold.go` — `syncShims()` added, wired into `Init()` and `SyncPrompts()`
- `cmd/wiki-engine/main.go` — init success message updated

**Changed:** nothing removed.

**Needs human review:** Run `wiki-engine sync-prompts` in Mana-world-shift to install the new shims there (AGENTS.md already exists as a stub — it will be preserved).

## [2026-04-16] ingest | sync-prompts gap, cold-start gap, external-docs gap

Triggered by a full onboarding session on Mana-world-shift and the resulting improvements fed back into go-wiki-engine.

**Added:**
- `wiki/lessons.md` (new) — three design insights: prompt-upgrade gap, cold-start/incremental confusion, external-docs visibility.
- `wiki/index.md` — added lessons.md entry; updated repo-map.md description.
- `wiki/repo-map.md` — added `sync-prompts` subcommand row; updated `SyncPrompts()` in High-Signal Areas; added step 5 to the Copilot workflow (run sync-prompts after upgrade).

**Source changes that drove this entry:**
- `internal/scaffold/scaffold.go` — new `SyncPrompts()` function
- `cmd/wiki-engine/main.go` — new `sync-prompts` subcommand
- `internal/upgrade/upgrade.go` — post-upgrade reminder message
- `scaffold/.github/prompts/wiki-onboard.prompt.md` — new cold-start prompt
- `scaffold/.github/prompts/wiki-ingest.prompt.md` — cold-start detection hint
- `scaffold/.github/instructions/wiki-maintainer.instructions.md` — expanded guidance
- `scaffold/wiki/operations/ingest.md` — added cold-start and external-docs steps
- `scaffold/wiki/repo-map.md` — improved placeholder hints

**Changed:** nothing removed.

**Needs human review:** nothing.

## [2026-04-16] ingest | wiki bootstrap — init, repo map, phases 0–2

- Bootstrapped wiki scaffold via `wiki-engine init`.
- Wrote `wiki/repo-map.md` with full architecture: subcommand inventory, Copilot integration model (prompts vs instructions vs CLI), .wikirc config table, build and release path, and exclusion rules.
- Corrected `.wikirc` default diff base from `main...HEAD` to `master...HEAD` to match the repo's default branch.
- Updated `wiki/phases.md` status board: phases 0–2 now marked completed.
- Source: `README.md`, `AGENTS.md`, `cmd/wiki-engine/main.go`, `internal/engine/engine.go`, `internal/scaffold/scaffold.go`, `internal/config/config.go`.
