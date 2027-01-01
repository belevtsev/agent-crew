# Isolate mixed work

The original checkout and its staging stay as they are. Stop if a file mixes the task with someone else's edits. Resolve ownership before importing or editing it. Assign `github` authorized worktree setup, imports, branch changes and commits. Stop other writers and use the [direct Git commands](direct-git.md) for the `candidate` definition and installed `helper`. Run in `sh` and stop on failure. Hold on local replacement refs or history grafts. Leave those settings intact.

## Create a dedicated worktree

From the original root, set `base` to the full HEAD commit ID and `snapshot` to a fresh absolute path outside the checkout. Set `task_branch` only to the short name of a **new, explicitly authorized task branch**. Otherwise leave it unset for detached checks only. Worktree creation writes Git metadata and may need sandbox approval. Keep the printed `store`.

```sh
(
    set -eu
    export GIT_NO_REPLACE_OBJECTS=1
    candidate history
    root=$(pwd -P)
    [ "$(git rev-parse --verify HEAD)" = "${base:?}" ] || exit 1
    case ${snapshot:?} in /*) ;; *) exit 1 ;; esac
    [ ! -e "$snapshot" ] && [ ! -L "$snapshot" ] || exit 1
    parent=$(cd -P "$(dirname "$snapshot")" && pwd -P)
    temp=$(cd -P "${TMPDIR:-/tmp}" && pwd -P)
    common=$(git rev-parse --git-common-dir)
    common=$(cd -P "$common" && pwd -P)
    for dir in "$parent" "$temp"; do
        case "$dir/" in "$root/"*|"$common/"*) exit 1 ;; esac
    done
    store=$(mktemp -d "$temp/candidate.XXXXXXXX")
    git rev-parse --absolute-git-dir > "$store/source"
    if [ -n "${task_branch:-}" ]; then
        git worktree add -q -b "$task_branch" "$snapshot" "$base"
    else
        git worktree add -q --detach "$snapshot" "$base"
    fi
    git -C "$snapshot" rev-parse --absolute-git-dir > "$store/worktree"
    printf '%s\n' "${task_branch:-}" > "$store/branch"
    printf '%s\n' "$store"
)
```

## Import existing task edits only if needed

Before editing, at the original root pass only approved unstaged files as literal arguments, including both endpoints of moves. Hold staged or partially staged files. This step builds a private tree, applies its patch only in the fresh worktree and checks the result against the source bytes.

```sh
(
    set -eu
    export GIT_NO_REPLACE_OBJECTS=1
    candidate history
    expected=$(cat "${store:?}/worktree")
    source=$(cat "$store/source")
    [ "$(git rev-parse --absolute-git-dir)" = "${source:?}" ] || exit 1
    [ "$(git -C "${snapshot:?}" rev-parse --absolute-git-dir)" = "${expected:?}" ] || exit 1
    (cd "$snapshot" && candidate history)
    [ "$(git -C "$snapshot" rev-parse --verify HEAD)" = "${base:?}" ] || exit 1
    changes=$(git -C "$snapshot" --no-optional-locks status --porcelain -uall --ignored)
    [ -z "$changes" ] || exit 1
    tree=$(candidate import "$@")
    patch=$(mktemp "$store/import.XXXXXXXX")
    GIT_ALTERNATE_OBJECT_DIRECTORIES="$store/objects" git diff-tree -p --binary --full-index \
        --no-ext-diff --no-textconv --no-renames --no-color --src-prefix=a/ --dst-prefix=b/ \
        "$base" "$tree" -- > "$patch"
    git -C "$snapshot" apply --whitespace=nowarn < "$patch"
    (cd "$snapshot" && candidate check "$@")
    for file do
        [ ! -f "./$file" ] || cmp -s "./$file" "$snapshot/$file" || exit 1
    done
)
```

Assign dependency setup from the lockfile and initialization of required submodules to the implementation owner. Edit, freeze, check, verify and review in the worktree. Report the location and any edits left in the original checkout.

## Requested commit only

If only the original branch is authorized or no new branch is approved, **hold the commit**. Report the worktree path and candidate, say that the original checkout does not contain the change, and offer a new task branch. Integration requires explicit authorization through the project's normal workflow. Never commit detached, copy back files, update the original index or move its branch.

If the user approves a new branch only now, set `task_branch` to its short name and run this once at the worktree root. The candidate does not change, so its checks and approvals stay valid.

```sh
(
    set -eu
    export GIT_NO_REPLACE_OBJECTS=1
    hold() { printf 'Branch held: %s\n' "$1" >&2; exit 1; }
    candidate history
    expected=$(cat "${store:?}/worktree")
    [ "$(git rev-parse --absolute-git-dir)" = "${expected:?}" ] || hold 'run in the task worktree'
    [ "$(git rev-parse --verify HEAD)" = "${base:?}" ] || hold 'HEAD moved'
    ! git symbolic-ref -q HEAD >/dev/null || hold 'the worktree already has a branch'
    [ -z "$(cat "$store/branch")" ] || hold 'another branch is recorded'
    # A failing post-checkout hook fails the command after the switch has happened.
    git switch -q -c "${task_branch:?}" || {
        [ "$(git symbolic-ref -q HEAD)" = "refs/heads/$task_branch" ] || hold 'HEAD is not on the new branch. Check whether the branch exists'
        echo 'Branch created, but a checkout hook failed. Report it.' >&2
    }
    printf '%s\n' "$task_branch" > "$store/branch"
)
```

If the step was interrupted after creating the branch, confirm that HEAD is still `base` on that approved branch, then run only its last `printf`. Otherwise hold.

At the worktree root, set `message` and use the same approved branch and frozen inputs. Commit there so the hooks run on the intended branch.

```sh
(
    set -eu
    export GIT_NO_REPLACE_OBJECTS=1
    expected=$(cat "${store:?}/worktree")
    [ "$(git rev-parse --absolute-git-dir)" = "${expected:?}" ] || { echo 'Commit held: run in the task worktree' >&2; exit 1; }
    [ "$(cat "$store/branch")" = "${task_branch:?}" ] || { echo 'Commit held: not the recorded task branch' >&2; exit 1; }
    candidate commit "$@"
)
```

Report the task branch and commit after the checks succeed. Keep the worktree until the user allows its removal.
