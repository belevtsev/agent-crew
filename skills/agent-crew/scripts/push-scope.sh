#!/bin/sh
# Read-only by default. Only --publish with an exact prior approval may update one branch.
hold() {
    printf 'Push held. %s\n' "$1" >&2
    exit 1
}

# Transport diagnostics can contain credentials. Require real, locally available history.
export LC_ALL=C GIT_TERMINAL_PROMPT=0 GIT_NO_REPLACE_OBJECTS=1 GIT_GRAFT_FILE=/dev/null GIT_NO_LAZY_FETCH=1
run_git() { git "$@" 2>/dev/null; }

# Preserve trailing blank lines across command substitution.
one_url() {
    response=$(run_git "$@" && printf .) && [ "$response" = "$url
." ]
}

branch() {
    case "$1" in ''|refs/*|-*) return 1 ;; esac
    name=$(run_git check-ref-format --branch "$1") && [ "$name" = "$1" ]
}

commit() {
    case "$1" in ''|*[!0-9a-f]*) return 1 ;; esac
    id=$(run_git rev-parse --verify "$1^{commit}") && [ "$id" = "$1" ]
}

approved=
if [ "${1-}" = --publish ]; then
    [ -n "${2-}" ] || hold 'Missing approved scope.'
    approved=$2
    shift 2
fi

case $# in
    4|5) approved_history= ;;
    6) [ -n "$approved" ] || hold 'Base history approval applies only to publication.'
       approved_history=$6 ;;
    *) hold 'Expected remote, approved push URL, branch, full commit ID and optional base arguments.' ;;
esac
remote=$1
url=$2
target=refs/heads/$3
head=$4
base=
branch "$3" || hold 'Invalid target branch.'
if [ "$#" -ge 5 ]; then
    branch "$5" || hold 'Invalid base branch.'
    base=refs/heads/$5
fi
shallow=$(run_git rev-parse --is-shallow-repository) || hold 'Cannot check local history.'
[ "$shallow" = false ] || hold 'Shallow repository.'
commit "$head" || hold 'Require a full local commit ID.'

# Check all effective push URLs, including pushInsteadOf. Query that endpoint directly.
case "$url" in ''|-*|*[[:cntrl:]]*|http://*@*|https://*@*) hold 'Require a credential-free push URL.' ;; esac
one_url remote get-url --push --all -- "$remote" || hold 'Require exactly one approved push destination.'
one_url ls-remote --get-url -- "$url" || hold 'Cannot confirm the same query URL.'
refs=$(run_git ls-remote --refs -- "$url" && printf .) || hold 'Cannot read destination refs.'
refs=${refs%.}

# Accept only an exact advertised branch. A tag or a stale tracking ref proves nothing.
if [ -z "$refs" ]; then
    [ -z "$base" ] || hold 'Base branch absent.'
    expected=
    report="target $target absent
base empty"
    set -- "$head"
else
    tip=$(printf '%s' "$refs" | awk -F '\t' -v target="$target" -v base="$base" -v width="${#head}" '
        NF != 2 || length($1) != width || $1 !~ /^[0-9a-f]+$/ || $1 ~ /^0+$/ { exit 1 }
        $2 !~ /^refs\/[^[:space:]]+$/ || seen[$2]++ { exit 1 }
        $2 == target { current = $1 }
        $2 == base { parent = $1 }
        END {
            if (base == "" && length(current)) print current
            else if (base != "" && !length(current) && length(parent)) print parent
            else exit 1
        }') || hold 'Confirm target state and an explicit base for a new branch.'
    commit "$tip" || hold 'Confirmed tip unavailable locally. Fetch that branch and list the scope again.'
    if [ -n "$base" ]; then
        # The base may move on. Its fork point stays reachable, so unrelated merges change no approval.
        fork=$(run_git merge-base "$tip" "$head") || hold 'No history shared with the base branch.'
        [ "$fork" != "$head" ] || [ "$tip" = "$head" ] || hold 'The base branch already contains this commit.'
        tip=$fork
        # The creation lease protects only the target. The base can disappear during transport.
        if [ -n "$approved" ] && [ "$approved_history" != "$tip" ]; then
            hold 'Require separate user approval for the exact base commit and all its ancestors.'
        fi
        expected=
        report="target $target absent
base $base $tip"
    else
        run_git merge-base --is-ancestor "$tip" "$head" || hold 'Confirmed tip must be an ancestor.'
        expected=$tip
        report="target $target $tip"
    fi
    set -- "$head" "^$tip"
fi

# Publish no partial result if the walk fails.
commits=$(run_git rev-list --topo-order --no-abbrev-commit "$@" --) || hold 'Cannot list complete history.'
if [ -n "$commits" ]; then
    report="$report
$commits"
fi
if [ -z "$approved" ]; then
    printf '%s\n' "$report"
    exit
fi

# Only a proven fast-forward or confirmed creation may reach the explicit lease.
[ "$approved" = "$report" ] || hold 'Scope changed. Obtain fresh approval.'
[ "${expected?}" != "$head" ] || hold 'Target already at this revision. Verify remote state.'
# A bare hex source can select a same-named local branch or tag. Force object resolution.
refspec="$head^{commit}:$target"
one_url remote get-url --push --all -- "$remote" || hold 'Push destination changed.'
result=$(run_git push --porcelain --no-follow-tags --recurse-submodules=no \
    --force-with-lease="$target:$expected" -- "$remote" "$refspec") ||
    hold 'Push rejected or uncertain. Read back the destination before any retry.'

# A stale lease can still report success when a concurrent writer installed the same head.
flag=' '
if [ -z "$expected" ]; then flag='*'; fi
printf '%s\n' "$result" | awk -F '\t' -v flag="$flag" -v ref="$refspec" '
    $1 == flag && $2 == ref { updated++ }
    END { exit updated != 1 }' || hold 'Unexpected push result. Verify destination and hold delivery.'
