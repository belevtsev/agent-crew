#!/bin/sh
# Exercise the exact public bootstrap in disposable homes. No account is needed.
set -eu
umask 077
[ "$#" = 6 ] || { echo "A candidate and a pinned predecessor are required." >&2; exit 2; }
local_assets=
if [ "$1" = --local ]; then
    local_assets=${2:?expected candidate directory}
    version=${3:?expected candidate version}
    real_python=$(command -v python3)
else
    version=${1:?expected version}
    expected_script=${2:?expected installer sha256}
    expected_archive=${3:?expected bundle sha256}
fi
previous=${4:?expected previous version}
base=https://github.com/belevtsev/agent-crew/releases
previous_archive=agent-crew.tar.gz
# v1.0.2 predates the project rename. Remove its archive name and the rename
# rehearsal below, in release_context.py and in release.yml after the next release.
if [ "$previous" = v1.0.2 ]; then previous_archive=agents.tar.gz; fi
# Validate both stable tags and their order before constructing download URLs.
awk -v a="$version" -v b="$previous" 'BEGIN {
    if (a !~ /^v[0-9]+[.][0-9]+[.][0-9]+$/ || b !~ /^v[0-9]+[.][0-9]+[.][0-9]+$/) exit 1
    split(substr(a, 2), current, "[.]")
    split(substr(b, 2), prior, "[.]")
    for (i = 1; i <= 3; i++) {
        if (current[i] + 0 > prior[i] + 0) exit 0
        if (current[i] + 0 < prior[i] + 0) exit 1
    }
    exit 1
}'
# The installer records physical paths. Use the same spelling for the
# injected commit failure even when TMPDIR points through /tmp on macOS.
temp_root=$(CDPATH='' cd -P "${TMPDIR:-/tmp}" && pwd -P)
root=$(mktemp -d "${temp_root%/}/verify-agent-crew.XXXXXXXX")
trap 'rm -rf "$root"' EXIT
unset GH_TOKEN GITHUB_TOKEN GITHUB_PAT
mkdir "$root/bin"

new_profile() {
    HOME="$root/$1"
    XDG_STATE_HOME="$HOME/.local/state"
    CODEX_HOME="$HOME/codex-profile"
    CLAUDE_CONFIG_DIR="$HOME/claude-profile"
    export HOME XDG_STATE_HOME CODEX_HOME CLAUDE_CONFIG_DIR
    mkdir "$HOME"
    heads="$XDG_STATE_HOME/agent-crew/heads.tsv"
}

digest() {
    if command -v sha256sum >/dev/null; then
        sha256sum "$1" > "$root/hash"
    else
        shasum -a 256 "$1" > "$root/hash"
    fi
    cut -d ' ' -f 1 "$root/hash"
}

fetch() {
    curl -q -fsSL --retry 4 --retry-all-errors --proto '=https' --proto-redir '=https' \
        --connect-timeout 15 --max-time 120 "$1" -o "$2"
}

check_layout() {
    for name in coding-team coding-teams team-audit archify test-first clarify; do
        test -f "$HOME/.agents/skills/$name/SKILL.md"
        test -f "$CLAUDE_CONFIG_DIR/skills/$name/SKILL.md"
    done
    for file in bin/archify.mjs runtime.tar.gz UPSTREAM.md; do
        test -s "$HOME/.agents/skills/archify/$file"
        cmp "$HOME/.agents/skills/archify/$file" "$CLAUDE_CONFIG_DIR/skills/archify/$file"
    done
    for skill_root in "$HOME/.agents/skills" "$CLAUDE_CONFIG_DIR/skills"; do
        test -s "$skill_root/coding-team/references/direct-git.md"
        test -s "$skill_root/coding-team/references/isolated-git.md"
        test -s "$skill_root/coding-team/references/skill-routing.md"
        test -s "$skill_root/coding-team/references/skill-routes.md"
        test -s "$skill_root/coding-team/scripts/find-guidelines.mjs"
        test -s "$skill_root/coding-team/scripts/route-skills.mjs"
        test -s "$skill_root/coding-team/scripts/candidate.sh"
        test -s "$skill_root/coding-team/scripts/push-scope.sh"
    done
    set -- "$CODEX_HOME"/agents/*.toml
    [ "$#" = 14 ]
    set -- "$CLAUDE_CONFIG_DIR"/agents/*.md
    [ "$#" = 14 ]
    for role in architect coder coder_pro debugger reviewer risk_reviewer lookup context_explorer verifier jira jira_writer github docs_writer diagram_writer; do
        test -f "$CODEX_HOME/agents/$role.toml"
        claude_role=$(printf '%s' "$role" | tr '_' '-')
        test -f "$CLAUDE_CONFIG_DIR/agents/$claude_role.md"
    done
}

check_classic() {
    test ! -e "$CODEX_HOME/config.toml"
    test ! -e "$CLAUDE_CONFIG_DIR/settings.json"
    test ! -e "$CLAUDE_CONFIG_DIR/rules/agent-crew.md"
    test ! -e "$CLAUDE_CONFIG_DIR/rules/belevtsev-agents.md"
}

check_balanced() {
    awk '
        /^[[:space:]]*\[/ {exit}
        /^model[[:space:]]*=[[:space:]]*"gpt-6\.1-terra"[[:space:]]*$/ {model++}
        /^model_reasoning_effort[[:space:]]*=[[:space:]]*"high"[[:space:]]*$/ {effort++}
        END {exit !(model == 1 && effort == 1)}
    ' "$CODEX_HOME/config.toml"
    jq -e '.model == "claude-sonnet-5-6" and
        .modelSettings["claude-sonnet-5-6"].effortLevel == "high"' "$CLAUDE_CONFIG_DIR/settings.json" >/dev/null
    test -s "$CLAUDE_CONFIG_DIR/rules/agent-crew.md"
    test ! -e "$CLAUDE_CONFIG_DIR/rules/belevtsev-agents.md"
}

# Test client detection and ensure installation in disposable profiles uses no client or Python.
AGENTS_PUBLIC_FORBIDDEN_EXEC="$root/unexpected-execution"
export AGENTS_PUBLIC_FORBIDDEN_EXEC
for binary in codex claude python python3 python3.11 python3.12 python3.13 python3.14 python3.15; do
    cat > "$root/bin/$binary" <<'STUB'
#!/bin/sh
printf '%s\n' "$0" >> "$AGENTS_PUBLIC_FORBIDDEN_EXEC"
exit 91
STUB
    chmod 700 "$root/bin/$binary"
done
PATH="$root/bin:$PATH"
export PATH

candidate() {
    if [ -n "$local_assets" ]; then
        sh -c "$installer" install.sh --bundle "$root/agent-crew.tar.gz" "$@"
    else
        sh -c "$installer" install.sh "$@"
    fi
}

profile_files() {
    (cd "$HOME" && find . -type f -exec cksum {} + | sort)
}

# Releases before v2.0.0 kept their state under another name. The candidate must
# refuse to touch that profile, then accept it after the command it printed.
move_old_state() {
    [ -d "$XDG_STATE_HOME/belevtsev-agents" ] || return 0
    profile_files > "$root/before-move"
    if candidate "$@" > "$root/refusal" 2>&1; then exit 1; fi
    profile_files | cmp "$root/before-move" -
    grep '^mv ' "$root/refusal" > "$root/move"
    sh "$root/move"
    test -s "$heads"
    test ! -e "$XDG_STATE_HOME/belevtsev-agents"
}

new_profile classic
if [ -n "$local_assets" ]; then
    cp "$local_assets/install.sh" "$root/latest.sh"
    cp "$local_assets/agent-crew.tar.gz" "$root/agent-crew.tar.gz"
else
    fetch "$base/latest/download/install.sh" "$root/latest.sh"
    fetch "$base/download/$version/install.sh" "$root/version.sh"
    fetch "$base/download/$version/agent-crew.tar.gz" "$root/agent-crew.tar.gz"
    cmp "$root/latest.sh" "$root/version.sh"
    [ "$(digest "$root/latest.sh")" = "$expected_script" ]
    [ "$(digest "$root/agent-crew.tar.gz")" = "$expected_archive" ]
fi
fetch "$base/download/$previous/install.sh" "$root/previous.sh"
fetch "$base/download/$previous/$previous_archive" "$root/previous.tar.gz"
[ "$(digest "$root/previous.sh")" = "${5:?expected previous installer sha256}" ]
[ "$(digest "$root/previous.tar.gz")" = "${6:?expected previous bundle sha256}" ]
installer=$(cat "$root/latest.sh")
[ "$(sh -c "$installer" install.sh --version)" = "$version" ]
candidate --target both
check_layout
check_classic
cp "$heads" "$root/classic-heads"
candidate
cmp "$root/classic-heads" "$heads"
check_classic
sh -c "$installer" install.sh --target both --check --bundle "$root/agent-crew.tar.gz"
sh -c "$installer" install.sh --list-roles --bundle "$root/agent-crew.tar.gz" > "$root/roles"

new_profile balanced
candidate --target both --balanced
check_layout
check_balanced
cp "$heads" "$root/balanced-heads"
candidate --target both --balanced
cmp "$root/balanced-heads" "$heads"
check_balanced
sh -c "$installer" install.sh --target both --check --balanced --bundle "$root/agent-crew.tar.gz"

new_profile upgrade
[ "$(sh "$root/previous.sh" --version)" = "$previous" ]
sh "$root/previous.sh" --target both --bundle "$root/previous.tar.gz"
check_classic
move_old_state --target both --balanced
candidate --target both --balanced
check_layout
check_balanced
sh -c "$installer" install.sh --target both --check --balanced --bundle "$root/agent-crew.tar.gz"
test ! -e "$AGENTS_PUBLIC_FORBIDDEN_EXEC"

# Rehearse recovery and custom settings only before inference. The separate
# public download check above must never invoke a client or Python.
check_restored() {
    cmp "$root/custom-heads" "$heads"
    cmp "$root/original.toml" "$CODEX_HOME/config.toml"
    cmp "$root/original.json" "$CLAUDE_CONFIG_DIR/settings.json"
    test ! -e "$CLAUDE_CONFIG_DIR/rules/agent-crew.md"
    sh "$root/previous.sh" --target both --check --bundle "$root/previous.tar.gz"
}

if [ -n "$local_assets" ]; then
    new_profile custom
    sh "$root/previous.sh" --target both --bundle "$root/previous.tar.gz"
    move_old_state --target both
    cp "$heads" "$root/custom-heads"
    printf '%s\n' 'model = "custom"' 'approval_policy = "on-request"' > "$root/original.toml"
    printf '%s\n' '{"model":"custom","env":{"CUSTOM":"preserved"}}' > "$root/original.json"
    cp "$root/original.toml" "$CODEX_HOME/config.toml"
    cp "$root/original.json" "$CLAUDE_CONFIG_DIR/settings.json"

    candidate --target both
    check_layout
    cmp "$root/original.toml" "$CODEX_HOME/config.toml"
    cmp "$root/original.json" "$CLAUDE_CONFIG_DIR/settings.json"
    sh "$root/latest.sh" --target both --rollback
    check_restored

    # Simulate a missing Python prerequisite without changing the host PATH.
    for binary in "$root"/bin/python*; do
        printf '#!/bin/sh\nexit 127\n' > "$binary"
    done
    if candidate --target both --balanced > "$root/missing" 2>&1; then exit 1; fi
    grep -F 'requires Python 3.11+' "$root/missing" >/dev/null
    check_restored
    rm "$root/bin/python3"
    ln -s "$real_python" "$root/bin/python3"

    # Fail the final heads update once. Both profiles must roll back before retry.
    REAL_MOVE=$(command -v mv)
    FAIL_HEADS=$heads
    MOVE_MARKER="$root/failed-heads"
    export REAL_MOVE FAIL_HEADS MOVE_MARKER
    cat > "$root/bin/mv" <<'STUB'
#!/bin/sh
set -eu
for dest do :; done
if [ "$dest" = "$FAIL_HEADS" ] && [ ! -e "$MOVE_MARKER" ]; then
    : > "$MOVE_MARKER"
    exit 42
fi
exec "$REAL_MOVE" "$@"
STUB
    chmod 700 "$root/bin/mv"
    if candidate --target both --balanced > "$root/failure" 2>&1; then exit 1; fi
    test -f "$MOVE_MARKER"
    check_restored
    candidate --target both --balanced
    check_layout
    check_balanced
    grep -F 'approval_policy = "on-request"' "$CODEX_HOME/config.toml" >/dev/null
    jq -e '.env.CUSTOM == "preserved"' "$CLAUDE_CONFIG_DIR/settings.json" >/dev/null
    cp "$heads" "$root/retry-heads"
    candidate --target both --balanced
    cmp "$root/retry-heads" "$heads"
    sh "$root/latest.sh" --target both --rollback
    check_restored

    if [ "$previous" = v1.0.2 ]; then
        new_profile renamed
        sh "$root/previous.sh" --target both --balanced --bundle "$root/previous.tar.gz"
        move_old_state --target both --balanced
        cp "$heads" "$root/renamed-heads"
        cp "$CLAUDE_CONFIG_DIR/rules/belevtsev-agents.md" "$root/old-rule"
        candidate --target both --balanced
        check_layout
        check_balanced
        sh "$root/latest.sh" --target both --rollback
        cmp "$root/renamed-heads" "$heads"
        cmp "$root/old-rule" "$CLAUDE_CONFIG_DIR/rules/belevtsev-agents.md"
        test ! -e "$CLAUDE_CONFIG_DIR/rules/agent-crew.md"
        sh "$root/previous.sh" --target both --check --balanced --bundle "$root/previous.tar.gz"
        printf 'Verified the move from the old state directory and rule\n'
    fi
fi

test ! -e "$AGENTS_PUBLIC_FORBIDDEN_EXEC"
printf 'Verified upgrade from %s to %s\n' "$previous" "$version"
printf 'Verified classic and balanced installs and repeat installs of %s on %s\n' "$version" "$(uname -s)"
