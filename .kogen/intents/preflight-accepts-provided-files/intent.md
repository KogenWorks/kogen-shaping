# Preflight accepts provided files

Slug: preflight-accepts-provided-files
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### preflight-accepts-provided-files

### Problem

`kogen-build` accepts uncommitted files declared in `kogen-provided/<slug>.json` inside the Git directory when their paths are clean and local and their SHA-256 sums match, committing them in the Build's single commit. However, `kogen intent preflight <slug>` (`shape/preflight.go`, `preflightClean`) inspects `repo.ChangedPaths()` without reading `kogen-provided/<slug>.json`, so it falsely blocks a checkout that `kogen intent build` accepts as `environment/dirty_tree`.

### Need

Make `shape.Preflight` (`shape/preflight.go`) honor `kogen-provided/<slug>.json` with the exact same path, symlink, regular-file, and SHA-256 rules as `kogen-build`:

- Read `kogen-provided/<slug>.json` inside `repo.GitDir()`. If absent, behavior is unchanged.
- If present, parse it as a non-null JSON object mapping repository paths to 64-character lowercase hex SHA-256 sums.
- Reject any path that is not clean and local (`!filepath.IsLocal(p)`, `path.Clean(p) != p`, `p == "."`), contains `\` or a control character, or has any `/`-separated segment matching `.git` or `.kogen` case-insensitively.
- Verify through `os.OpenRoot(repo.Dir)` that every path prefix is a non-symlink directory, the leaf is a non-symlink regular file, and its SHA-256 hex digest equals the recorded sum.
- When the list is valid and every listed file matches, exempt those paths from `dirty_tree` in `preflightClean` so preflight reports `cleanliness: passed` and ready (exit 0) when no other unrelated files are uncommitted.
- When the list is malformed, null, has an unsafe path, or a listed file is missing, changed, or behind a symlink, report a cleanliness blocker with class `environment` and reason `provided_files` and exit 1.
- Update `spec/prose/04-approval.md`, `spec/features/04-approval.feature`, `spec/steps_test.go`, and `shape/preflight_test.go` with tests covering valid provided files (both modified tracked and untracked), unrelated dirty files still blocked alongside valid provided files, and invalid, null, missing, mismatched, unsafe, and symlinked provided lists.

Unchanged: preflight remains strictly read-only (creates, modifies, and removes no file in the checkout or Git directory); a checkout with no `kogen-provided/<slug>.json` behaves identically; unrelated dirty paths still fail with `environment/dirty_tree`. Earlier Intents are history; `make check` and `sh spec/check.sh` stay green.

### Acceptance

Each fails on main and passes after, run from the repository root.

1. Running `shape.Preflight` on an approved checkout that has an uncommitted new or modified file listed in `<git-dir>/kogen-provided/<slug>.json` with its matching SHA-256 returns exit 0 with `ready` true in JSON and `cleanliness: passed` in text, while modifying no files.
2. Running `shape.Preflight` on that checkout when an additional unlisted file is modified or untracked returns exit 1 with blocker `environment/dirty_tree` naming only the unlisted path.
3. Running `shape.Preflight` when `<git-dir>/kogen-provided/<slug>.json` is malformed or `null`, names an unsafe path (such as a parent traversal, any `.git` or `.kogen` path segment, backslash, or control character), or points to a missing, modified, or symlinked file returns exit 1 with blocker `environment/provided_files`.
4. `grep -qF 'kogen-provided' spec/prose/04-approval.md`, `grep -qF 'provided_files' spec/prose/04-approval.md`, and `grep -qF 'provided' spec/features/04-approval.feature` all pass.
