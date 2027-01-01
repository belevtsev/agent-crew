#!/bin/sh
# Run from the checkout root. Only commit may write to this checkout's Git data.
set -eu

hold() {
    printf 'Candidate held: %s\n' "$1" >&2
    exit 1
}

[ -z "${GIT_INDEX_FILE+x}${GIT_DIR+x}${GIT_WORK_TREE+x}${GIT_COMMON_DIR+x}" ] &&
    [ -z "${GIT_OBJECT_DIRECTORY+x}${GIT_ALTERNATE_OBJECT_DIRECTORIES+x}" ] ||
    hold 'unexpected Git environment'
[ -z "${GIT_REPLACE_REF_BASE+x}${GIT_GRAFT_FILE+x}" ] || hold 'custom Git history settings'
export GIT_NO_REPLACE_OBJECTS=1

# The recipient sees the original objects. Never approve a local substitute.
check_history() {
    replacements=$(git for-each-ref --count=1 --format='%(refname)' refs/replace/)
    [ -z "$replacements" ] || hold 'local replacement refs'
    grafts=$(git rev-parse --git-path info/grafts)
    [ ! -s "$grafts" ] && [ ! -L "$grafts" ] || hold 'local history grafts'
}

idle() {
    for state in index.lock HEAD.lock MERGE_HEAD MERGE_AUTOSTASH CHERRY_PICK_HEAD \
        REVERT_HEAD REBASE_HEAD rebase-merge rebase-apply sequencer BISECT_START SQUASH_MSG
    do
        [ ! -e "$gitdir/$state" ] && [ ! -L "$gitdir/$state" ] || hold "$state in progress"
    done
}

ordinary_index() {
    entries=$(git --literal-pathspecs ls-files -v -- "$@")
    printf '%s\n' "$entries" | awk 'NF && $1 != "H" {exit 1}' || hold 'hidden or unresolved index entries'
    git --no-optional-locks --literal-pathspecs diff --cached --ita-visible-in-index --quiet HEAD -- "$@" ||
        hold 'check staging'
}

clean_checkout() {
    ordinary_index
    changes=$(git --no-optional-locks status --porcelain -uall --ignore-submodules=none)
    [ -z "$changes" ] || hold 'checkout has changes'
}

# A directory can name a deleted file, never a recursive selection.
paths() {
    [ "$#" -gt 0 ] || hold 'list every changed file'
    seen=$newline
    for file do
        case /$file/ in
            *//*|*/./*|*/../*|*/.[gG][iI][tT]/*|*"$newline"*) hold 'use literal root-relative files' ;;
        esac
        case $seen in *"$newline$file$newline"*) hold "duplicate path: $file" ;; esac
        seen=$seen$file$newline
        part=$file
        while :; do
            [ ! -L "$part" ] || hold "symbolic link: $part"
            case $part in */*) part=${part%/*} ;; *) break ;; esac
        done
        [ ! -f "$file" ] || continue
        [ ! -e "$file" ] || [ -d "$file" ] || hold "special file: $file"
        old=$(git --literal-pathspecs ls-tree HEAD -- "$file")
        case $old in '100644 blob '*|'100755 blob '*) ;; *) hold "expected deleted file: $file" ;; esac
        if [ -d "$file" ]; then
            found=no
            for child do
                case $child in "$file"/*) if [ -f "$child" ]; then found=yes; break; fi ;; esac
            done
            [ "$found" = yes ] || hold "list the new files in $file"
        fi
    done
}

# Selecting the new leaves also stages deletion of their former file ancestor.
# Passing that ancestor to commit --only would ask Git to index a directory.
leaves() (
    action=$1
    shift
    for file do
        shift
        if [ ! -d "$file" ]; then set -- "$@" "$file"; fi
    done
    [ "$#" -gt 0 ] || hold 'missing leaf paths'
    case $action in
        add) git --literal-pathspecs add -A -- "$@" ;;
        commit) git --literal-pathspecs commit --only -m "${message-}" -- "$@" ;;
    esac
)

same_bytes() {
    for file do
        [ ! -L "$file" ] || hold "symbolic link: $file"
        [ -e "$file" ] && [ ! -d "$file" ] || continue
        [ -f "$file" ] || hold "special file: $file"
        git cat-file --filters ":0:$file" > "$tmp/bytes"
        cmp -s "$tmp/bytes" "./$file" || hold "Git would change the bytes of $file"
    done
}

freeze() (
    export GIT_INDEX_FILE="$tmp/index" GIT_OBJECT_DIRECTORY="$store/objects" \
        GIT_ALTERNATE_OBJECT_DIRECTORIES="$objects"
    # Even a private split index writes sharedindex files in the real Git directory.
    git() { command git -c core.splitIndex=false "$@"; }
    git read-tree "$base"
    leaves add "$@"
    if [ "$mode" = import ]; then
        # A replaced file may have other, unlisted children. Check names only.
        git --literal-pathspecs ls-files --others --exclude-standard -- "$@" > "$tmp/others"
        [ ! -s "$tmp/others" ] || hold 'check unapproved descendants'
    else
        git status --porcelain --no-renames -uall --ignore-submodules=none > "$tmp/status"
        awk '!/^[AMDT] / {print "Not approved: " $0; bad=1} END {exit bad}' "$tmp/status" >&2
    fi
    # Compare exact NUL-delimited bytes. An unlisted newline cannot impersonate two paths.
    printf '%s\n' "$@" > "$tmp/files"
    LC_ALL=C sort "$tmp/files" > "$tmp/sorted"
    tr '\n' '\000' < "$tmp/sorted" > "$tmp/approved"
    git diff --cached --no-renames -O/dev/null --name-only -z "$base" -- > "$tmp/changed"
    cmp -s "$tmp/approved" "$tmp/changed" || hold 'list exactly the changed files'
    same_bytes "$@"
    git write-tree
)

branch_ready() {
    check_history
    idle
    ref=$(git symbolic-ref -q HEAD) || hold 'commit on a named branch'
    case $ref in refs/heads/?*) ;; *) hold 'expected a local branch' ;; esac
    [ "$ref" = "refs/heads/${task_branch-}" ] || hold 'missing or wrong task branch'
    lock=$(git rev-parse --git-path "$ref.lock")
    [ ! -e "$lock" ] && [ ! -L "$lock" ] || hold 'branch is locked'
}

newline='
'
[ "$#" -gt 0 ] || hold 'expected history, intake, import, freeze, check or commit'
mode=$1
shift
prefix=$(git rev-parse --show-prefix)
[ -z "$prefix" ] && [ "$(git rev-parse --is-inside-work-tree)" = true ] || hold 'run at checkout root'
check_history
[ "$mode" != history ] || exit 0
gitdir=$(git rev-parse --absolute-git-dir)
if [ "$mode" != import ]; then idle; fi

case $mode in
    intake) store=${TMPDIR:-/tmp} ;;
    import|freeze|check|commit) ;;
    *) hold 'unknown operation' ;;
esac

case ${store-} in
    *:*|*"$newline"*) hold 'ambiguous store path' ;;
    /*) ;;
    *) hold 'use an absolute private store' ;;
esac
if [ "$mode" != intake ]; then
    [ ! -L "$store" ] && [ ! -L "$store/objects" ] || hold 'linked store'
fi
store=$(cd -P "$store" && pwd -P)
root=$(pwd -P)
common=$(git rev-parse --git-common-dir)
common=$(cd -P "$common" && pwd -P)
case "$store/" in "$root/"*|"$gitdir/"*|"$common/"*) hold 'use temporary storage outside the checkout' ;; esac
head=$(git rev-parse --verify HEAD)
if [ "$mode" = intake ]; then
    clean_checkout
    store=$(mktemp -d "$store/candidate.XXXXXXXX")
    printf '%s\n' "$head" "$store"
    exit 0
fi
base=${base-}
[ "$head" = "$base" ] || hold 'missing or changed base'
paths "$@"
# Import reads only the approved paths of a mixed checkout. Never commit there.
if [ "$mode" = import ]; then ordinary_index "$@"; else ordinary_index; fi
objects=$(git rev-parse --git-path objects)
mkdir -p "$store/objects"
tmp=$(mktemp -d "$store/index.XXXXXXXX")
trap 'rm -rf "$tmp"' 0
current=$(freeze "$@")
case $mode in import|freeze) printf '%s\n' "$current"; exit 0 ;; esac
[ "$current" = "${tree-}" ] || hold 'missing or changed candidate'
[ "$mode" = commit ] || exit 0

[ -n "${message-}" ] || hold 'missing commit message'
branch_ready
ordinary_index
[ "$(git rev-parse --verify HEAD)" = "$base" ] || hold 'HEAD moved'
leaves add "$@"
staged=$(git write-tree)
[ "$staged" = "$tree" ] || hold 'inspect unexpected staging'
branch_ready
if ! leaves commit "$@"; then
    # Undo only our own staging. Never rewind a commit or discard hook edits.
    if [ "$(git rev-parse --verify HEAD)" = "$base" ] &&
        [ "$(git symbolic-ref -q HEAD)" = "$ref" ] && [ "$(git write-tree)" = "$tree" ]; then
        git --literal-pathspecs reset -q "$base" -- "$@"
    fi
    hold 'commit failed, inspect HEAD and staging'
fi
branch_ready
actual=$(git show -s --no-show-signature --format=%P:%T HEAD --)
[ "$actual" = "$base:$tree" ] || hold 'commit changed the candidate'
clean_checkout
same_bytes "$@"
