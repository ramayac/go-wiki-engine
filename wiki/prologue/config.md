---
id: config
title: Configuration Reference
lifecycle: current
description: "Specification and usage guide for the .wikirc configuration file."
---
# Configuration Reference

All settings live in `.wikirc` at the repo root. If the file is absent, sensible defaults are used. Values are `key = "value"` pairs (quotes optional for simple values). Arrays use bracket syntax. Architecture context lives in [repo-map.md](repo-map.md).

## Paths

### `wiki_dir`
Single safe directory segment for the wiki, relative to repo root. Empty values, `.`, `..`, absolute paths, path separators, names that start with `-`, and repository metadata names (`.git`, `.github`, etc.) are rejected at load time.
```
wiki_dir = "wiki"
```
| Default | `"wiki"` |
|--------:|----------|

### `base_ref`
Optional fallback Git base ref for branch-aware `check`, `changed`, and `candidates` (overrides auto-detection when `--base` is not passed).
```
base_ref = "main"
```
| Default | `""` (auto-detected) |
|--------:|----------------------|

### `issue_pattern`
Optional Go regex used to validate `issue` references in frontmatter.
```
issue_pattern = "^[A-Z][A-Z0-9]*-[0-9]+$"
```
| Default | `^[A-Z][A-Z0-9]*-[0-9]+$` |
|--------:|---------------------------|

### `schema_version`
Optional schema version identifier.
```
schema_version = "2"
```
| Default | `"2"` |
|--------:|-------|

### `tools`
Optional list of AI tool harnesses managed by `wiki-engine init` and `wiki-engine sync-prompts`. Valid entries are `antigravity` (alias `gemini`), `claude`, `copilot`, `pi`, and `all`. When absent, the engine manages all tools. Pass `wiki-engine init --tools=auto` to detect tools from repository markers and active agent environment variables, or `--tools=<list>` to pick specific tools and save them here.
```
tools = ["antigravity", "claude"]
```
| Default | `[]` (all tools) |
|--------:|------------------|

### `context_max_pages` / `context_max_bytes`
Bounds for `wiki-engine context` catalog output (reports `truncated: true` and `truncated_reason` when reached; `0` disables a bound).
```
context_max_pages = 100
context_max_bytes = 65536
```
| Default | `100` pages / `65536` bytes |
|--------:|-----------------------------|

### `default_diff`
Git diff range used by `changed`, `candidates`, `refresh`, `watch`, and the `stale-content` check. The value must be a revision, `a..b`, or `a...b`. A value that starts with `-` is an error on load. Every revision in a range must exist, or the command fails with git's reason.
```
default_diff = "main...HEAD"
```
| Default | `"main...HEAD"` |
|--------:|-----------------|

If the value is `main...HEAD` and the branch `main` does not exist, the engine detects the base branch the same way `check` does (`origin/main`, `main`, `origin/master`, `master`). Any other value is used as written. Paths from `changed` and `candidates` are relative to the directory that holds `.wikirc`, even when that directory is a subdirectory of the git repository. `changed` also lists deleted files and the old path of renames. `candidates` lists only files that still exist, and lists a renamed file only by its new path.

### `log_lines`
Number of log entries shown by `log-tail`.
```
log_lines = 10
```
| Default | `10` |
|--------:|------|

All numeric values are parsed strictly: invalid values (e.g. `log_lines = "1.5"`)
warn on load and fall back to the default instead of being silently
misinterpreted.

## Detection Thresholds

### `duplicate_threshold`
Jaccard word-set similarity above which two pages are flagged as potential duplicates by the `duplicate-content` lint checker (see [operations/lint.md](../operations/lint.md)). Pages that share >70% word overlap typically indicate copy-paste drift.

```
duplicate_threshold = 0.7
```
| Default | `0.7` |
|--------:|-------|
| Range | 0.0–1.0 |
| Disable | Set to `0` |

### `stale_days`
Days since a page's last git commit before it is flagged as stale by the `stale-content` lint checker (see [operations/lint.md](../operations/lint.md)). Falls back to filesystem mtime outside a git repository. In a shallow clone the check is skipped and reports one `info` issue, because truncated history makes every page look fresh. When the repo has active source changes (`wiki-engine changed` returns files), severity upgrades from `info` to `warn`.

```
stale_days = 30
```
| Default | `30` |
|--------:|------|
| Disable | Set to `0` |

## Lint Severity Gate

### `fail_severity`
Minimum severity that causes `wiki-engine lint` to fail with exit code 1. Issues below this level are still printed (e.g. info-level reminders like `leaf-pages`) but do not fail the run. The same gate drives the exit code of `wiki-engine watch --once` (see [repo-map.md](repo-map.md)).

```
fail_severity = "warn"
```
| Default | `"warn"` |
|--------:|-----------|
| Values | `error`, `warn`, `info` |

Invalid values warn on load and fall back to `warn`. Checker selectors
(`lint --check=...` / `lint --skip=...`) are validated too — unknown checker
names fail loudly instead of silently running nothing.

## Context Loading

### `context_summarize`
When `true`, `wiki-engine context` defaults to `--summarize` mode, including per-page previews (first heading, first paragraph, line count) in catalog entries — both in plain-text and JSON output. Useful for wikis with large pages where reading everything would waste tokens. The behavior can be toggled per invocation with the explicit flags. Summaries are not available in `--active` graph mode; the explicit combination is rejected.

```
context_summarize = false
```
| Default | `false` |
|--------:|---------|

When enabled, agents can follow a progressive disclosure pattern:

| Step | Command | Typical tokens |
|------|---------|----------------|
| 1. Catalog + previews | `wiki-engine context --summarize` | ~2K |
| 2. Borderline pages | `wiki-engine summary <page>` | ~200 |
| 3. Confirmed relevant | Read full page | per-page |

## Watch Mode

### `watch_interval`
Polling interval in seconds for `wiki-engine watch`. When > 0, the watch loop runs `changed` + `candidates` + `lint` on every tick. When 0, continuous `wiki-engine watch` exits with guidance; use `wiki-engine watch --once` for a single check regardless.

```
watch_interval = 0
```
| Default | `0` (continuous watch disabled) |
|--------:|-----------------|
| Typical | `60`–`300` |

## Ignored Paths

### `ignore`
Paths excluded from candidate filtering by `wiki-engine candidates` — the exclusion contract is described in [schema.md](schema.md). Patterns use gitignore-like rules on the path relative to `.wikirc`:

| Pattern | Matches |
|---------|---------|
| `"wiki/"` | Trailing `/`: the directory at the root and everything beneath it |
| `"*.log"` or `"vendor"` | No `/`: any path segment, so any file or directory with that name at any depth |
| `"docs/*.md"` | Contains `/`: the full path from the root, one `path.Match` glob per segment |
| `"**/gen/"` | A `**` segment matches zero or more segments |
| `"bin/tool"` | Exact path (and everything beneath it) |

A match on a directory also ignores every path beneath it.

```
ignore = [
  "wiki/",
  "bin/",
  "vendor/",
  "*.log",
  "*.tmp",
]
```

Single-line arrays work too:

```
ignore = ["wiki/", "bin/", "*.log"]
```

| Default | `["wiki/", "bin/", "*.log", "*.tmp"]` |
|--------:|------------------------------------------|

## Example

See [`.wikirc.example`](../../.wikirc.example) at the repo root for a fully commented template.
