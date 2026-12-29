#!/bin/sh
# Run a POSIX sh script in a new folder with a new HOME. The folder is never deleted.
# Usage: sh tools/disposable.sh SCRIPT [ARGUMENT...]
# Only PATH is inherited. Pass anything else as an argument, with absolute paths.
# The script stops at the first failing command or unset variable.
# It cannot stop a script that writes to an absolute path.
set -eu
script=${1:?expected a script}
shift
case $script in /*) ;; *) script=$PWD/$script ;; esac
[ -f "$script" ] || { echo "No such script: $script" >&2; exit 2; }
base=$(CDPATH='' cd -P "${TMPDIR:-/tmp}" && pwd -P)
root=$(mktemp -d "${base%/}/disposable.XXXXXXXX")
mkdir "$root/home" "$root/tmp"
cd "$root/home"
echo "Disposable folder: $root" >&2
exec env -i PATH="$PATH" HOME="$root/home" TMPDIR="$root/tmp" \
    GIT_CONFIG_NOSYSTEM=1 GIT_TERMINAL_PROMPT=0 GIT_CEILING_DIRECTORIES="$base" \
    PYTHONDONTWRITEBYTECODE=1 sh -eu "$script" "$@"
