# Candidate

Use project candidate identity if defined. Confirm PR base and head.

Before edits record HEAD, staged, unstaged, untracked and relevant ignored inputs and tests. Wait for other writers, resolve mixed ownership and hold delivery during Git operations.

Set `helper` to the absolute [installed candidate script](../scripts/candidate.sh).

- For clean commits with known inputs run `sh "$helper" history`. Confirm full HEAD and cleanliness.
- For only unstaged task changes from a clean start, [check in place](direct-git.md). Include earlier edits only if their recorded candidate matches.
- Otherwise [isolate](isolated-git.md).

Record ignored dependencies and build output. Assign lockfile reinstalls to the writer. Isolate or hold for a verified task branch if Git cannot capture inputs. Without Git or a first commit, save originals first and track changes by diff and SHA-256.

Use [additional checks](review-cases.md) for material code removals, dropped checks and recurring or consequential workflow failures.

## Freeze

Stop edits. Confirm approved paths, with additions, deletions and both move endpoints. Hold on unexpected diffs. Record identity read-only outside the checkout. Keep the real index intact during verification.

Supply location, paths, identity, commands, expectations and full diff even without shell. Give the verifier the guard, which writes only temporary files.

```sh
sh "${helper:?}" history &&
GIT_ATTR_SOURCE="$(git hash-object -t tree /dev/null)" \
    GIT_NO_REPLACE_OBJECTS=1 GIT_ALTERNATE_OBJECT_DIRECTORIES="${store:+$store/objects}" \
    git diff --no-ext-diff --no-textconv --no-renames --binary "$base" "$tree" --
```

Guard identity before and after each check and review and just before delivery. On drift hold delivery, reassess scope and ownership, repeat checks and reviews.

## Commit only on request

Assign `github` the authorized named branch, exact parent, tree and paths. Keep isolated commits on a separately authorized task branch. Preserve unrelated work. Never bypass hooks or discard edits. On failure or uncertainty hold publication. Check HEAD, status and staging before retry. If hooks changed the result, the commit is a new candidate.
