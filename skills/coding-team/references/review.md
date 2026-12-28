# Candidate and verification

Use the project's candidate identity if defined. Otherwise use a full commit ID for a clean revision, or the full base ID plus an exact record of the scoped changes. Never rely on a clean status or a file list alone.

## Establish the baseline

Before editing, confirm the physical checkout, current branch and full HEAD. Inspect the index, staged and unstaged changes, untracked files and relevant ignored inputs. Record existing edits, owners, dependencies and modes. Hold on active Git operations, replacement refs, grafts, unresolved ownership or concurrent writes.

For mixed changes, assign `agents-crew:github` authorized setup of a separate worktree at the recorded revision. Preserve the original checkout and index. Bring over only verified task changes, including deletions and both sides of a move. Stop if a file mixes unrelated and task edits that cannot be separated safely. Use a new task branch only when authorized. Leave isolated work in place until the user approves integration or cleanup.

## Freeze and recheck

1. Stop writers. Confirm the base and every intended path including untracked additions, both ends of renames, deletions and mode changes. Inspect the full diff, including binary changes. Pause on any unexpected edit.
2. Use available read-only Git and file inspection tools to record the branch, full base, index state, complete path list, file types, modes and exact content digests. Include relevant ignored inputs, submodules and generated dependencies. Never stage files to verify them. If the tools cannot establish a complete snapshot, hold delivery and explain the gap.
3. Give each specialist the location, identity, scope, full diff, command and expected result. Require the same read-only comparison before and after each check, verification and review, and immediately before delivery. Keep verification output in temporary storage. On drift, freeze again and repeat checks and reviews. Never treat a stale pass as current.

Apply [additional checks](review-cases.md) to removals, dropped checks and recurring or consequential failures.

## Commit only when authorized

For a default or detached checkout, use an authorized task branch. For isolated work, commit only on a dedicated task branch with separate user authorization. Hold the commit if only the original branch is authorized.

Assign `agents-crew:github` the authorized named branch, exact parent, expected tree, literal paths and message. Hold on detached HEAD or an unauthorized branch. Preserve unrelated edits and staging. Never bypass hooks. Read back the new full commit ID, parent, tree, diff and status. If anything differs or the operation fails, inspect what happened and repeat the required verification and review before further delivery. Follow [publication safeguards](operations.md#github-publication) for any separately authorized push.
