# Candidate

The candidate is the exact content under check: a commit, or a base revision plus the listed working-tree changes, including relevant untracked files. Use the project's candidate identity if defined. Confirm PR base and head.

Record HEAD, staged, unstaged, untracked and relevant ignored inputs before the first edit, including tests. Wait for other writers and resolve mixed ownership. Hold delivery during Git operations.

Set `helper` to the absolute path of the [installed candidate script](../scripts/candidate.sh). Hold on local replacements or grafts.

- For an already clean commit with known inputs, run `sh "$helper" history`. Confirm full HEAD and cleanliness.
- With only unstaged task changes from a clean start, [check in place](direct-git.md). Include earlier edits only if their recorded candidate matches.
- Otherwise [isolate](isolated-git.md).

Record ignored dependencies and build output. Assign the writer any reinstalls needed to match the lockfile. Isolate or hold for a verified task branch if Git cannot capture inputs. Without Git or a first commit, copy originals before edits and track changed files by diff and SHA-256.

[Additional checks](review-cases.md) apply to material code removals, dropped checks and recurring or consequential workflow failures.

## Freeze

Stop edits. Confirm approved paths, additions, deletions and both move endpoints. Hold on an unexpected diff. Record identity read-only outside the checkout. Never change the real index during verification.

Supply location, paths, identity, commands, expectations and full diff even without shell access. Give the verifier the guard. It writes only to temporary storage.

```sh
sh "${helper:?}" history &&
GIT_NO_REPLACE_OBJECTS=1 GIT_ALTERNATE_OBJECT_DIRECTORIES="${store:+$store/objects}" \
    git diff --no-ext-diff --no-textconv --no-renames --binary "$base" "$tree" --
```

Guard identity before and after each check, before and after review and immediately before delivery. On drift, hold delivery, reassess scope and ownership and rerun checks and reviews.

## Commit only on request

Assign `github` the authorized named branch, exact parent, tree and paths. Keep isolated commits on a separately authorized task branch. Preserve unrelated work. Never bypass hooks or discard edits. On failure or uncertainty, hold publication. Check HEAD, status and staging before retry. If hooks changed the result, the commit is a new candidate.
