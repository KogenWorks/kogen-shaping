# Approval and preflight

Approval is the human decision that authorizes one exact package. `shape.Approve` takes the package hash, all of it or its first characters, and a named approver or none. A refusal leaves the approval file as it was.

- @APR-1 Without a hash, approval prints the card with the package hash, its files, the approver, the scenarios and the approving command, exits 5 and writes no approval.
- @APR-2 The full hash approves with exit 0 and records slug, full hash, base commit and approver: the named one, or the Git identity if none is named. Approving again under the same hash and commit archives nothing.
- @APR-3 A prefix of 6 to 63 characters of the hash approves and records the full hash, for a first approval and after the package changed.
- @APR-4 Text of 6 or more characters that the package hash does not begin with is refused with exit 1 and `hash_mismatch`: another hash, one wrong character anywhere, a part from the middle or end, upper case, extra characters. This holds with no approval, with a current one and with one the package has outgrown.
- @APR-5 After `intent.md`, `acceptance.feature` or the step file changed, the old hash and its prefixes are refused with exit 1 and `hash_mismatch`, approved before or not.
- @APR-6 With no named approver and no Git user name or no Git email, approval by full hash, by prefix and without a hash exits 2 with `approval_identity_unavailable`. A named approver suffices.
- @APR-7 While the last round of shaping questions has an unanswered one, every approval, with or without a hash, by full hash or prefix, exits 5 with `questions_pending`. A shaping state that is not valid JSON, or has no rounds, refuses the full hash with exit 1. When all are answered, the full hash approves.
- @APR-8 Outside a Git repository approval exits 3 with `not_a_git_repo`.
- @APR-9 The card says that the earlier approval is stale and names both hashes when only the package changed since; it names both commits when only the commit changed; for a current approval it says neither is stale. When both changed, every approval by the current hash, and the card, is refused with exit 1 and `changed_since_approval`. Where only one of them changed, approving under the current hash keeps the earlier approval in the history.

`shape.Preflight` reports whether a Build could start: `ready`, or blockers with a reason. It exits 0 when ready and 1 when blocked.

- @PRE-1 A checkout with a current approval and no uncommitted file is ready, also when only the approved package itself, or a file under `.kogen/runs/`, is uncommitted.
- @PRE-2 A package with no approval, or whose approval file is empty, is not a JSON object or lacks the hash, is blocked by `approval_changed`.
- @PRE-3 A package whose `intent.md`, `acceptance.feature` or step file changed after approval is blocked by `approval_changed`, and so is an approval that holds only the start of the hash.
- @PRE-4 A new commit after approval is blocked by `approval_changed`, and so is an approval with no base commit or only the start of it.
- @PRE-5 A file that is modified, staged, deleted, renamed, changed in mode or untracked, and is neither under `.kogen/runs/` nor in the package or this Intent's folder, is blocked by `dirty_tree`, naming its path. A rename names both paths.
- @PRE-6 A checkout held by a Build is blocked by `build_running`, one in the middle of a Git merge by `git_operation_in_progress`.
- @PRE-7 A project whose `.kogen/project.yaml` is missing or not valid YAML exits 3 with the error and no data.
- @PRE-8 Preflight, as JSON and as text, creates, changes and removes no file of the checkout or its `.git`, whether ready, blocked or without configuration.
- @PRE-9 When `kogen-provided/<slug>.json` exists in the Git directory, preflight parses it as a non-null JSON object mapping clean local repository paths (no backslash, control character, or `.git`/`.kogen` segment in any case) to 64-character lowercase hex SHA-256 sums, verifies through `os.OpenRoot` that every prefix is a non-symlink directory, every leaf is a non-symlink regular file, and every digest matches, and exempts those paths from `dirty_tree`; any malformed, null, unsafe, missing, mismatched, or symlinked entry or list is blocked in class `environment` by `provided_files`.
