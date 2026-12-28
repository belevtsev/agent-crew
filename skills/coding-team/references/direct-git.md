# Check in place

At checkout root, stop other writers. Set `helper` to the absolute path of the installed skill’s [candidate.sh](../scripts/candidate.sh). Run each step with this definition in `sh`. Stop on failure.

```sh
candidate () (
    case ${helper-} in /*) ;; *) exit 1 ;; esac
    export base store tree message task_branch
    sh "$helper" "$@"
)
```

Before editing, record the intended branch name in `task_branch`. Save the printed `base` and private `store`.

```sh
candidate intake
```

Pass each approved file once, including additions and deletions, e.g. `set -- app 'new test'`. Save the printed `tree`.

```sh
candidate freeze "$@"
```

Repeat this [guard](review.md) with those values and paths.

```sh
candidate check "$@"
```

Only on request, assign `github` the frozen inputs and `message` to commit on `task_branch`. For a default or detached checkout use an authorized task branch. The coordinator checks identity read-only.

```sh
candidate commit "$@"
```
