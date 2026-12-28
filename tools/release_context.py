"""Check trusted GitHub dispatch context and pin the stable predecessor before publication."""

import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import sys

if __package__:
    from .provenance import COMMIT
else:
    from provenance import COMMIT

ROOT = Path(__file__).resolve().parents[1]
REPOSITORY = "belevtsev/agents-crew"
STABLE = re.compile(r"v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)")
FIRST_FULL = "v1.0.2"
LAST_PLUGIN = "v1.0.1"
LAST_PLUGIN_SHA = "99dc74b891148a5e491b1bebbd157ccc6ec9cfbb"
LEGACY_INSTALLER = (
    "belevtsev/agents@v1.2.2",
    "794f7b1b89395ab8be293621428c67fa9d5b5147810137dc08e9d0a1be6e1b05",
    "03b33ceeb92dc7ce1a107ce9917cd66bd5d8e2195656aa46a5614ae18259ed93",
)


def require(condition):
    if not condition:
        raise ValueError


def api(path):
    data = subprocess.check_output(
        ["gh", "api", f"repos/{REPOSITORY}{path}"], stderr=subprocess.DEVNULL, timeout=45,
    )
    return json.loads(data)


def verify_main():
    sha = os.environ["GITHUB_SHA"]
    require(os.environ["GITHUB_REPOSITORY"] == REPOSITORY and os.environ["GITHUB_REF"] == "refs/heads/main")
    require(COMMIT.fullmatch(sha) and sha == os.environ["APPROVED"])
    head = subprocess.check_output(
        ["git", "rev-parse", "HEAD"], cwd=ROOT, text=True, stderr=subprocess.DEVNULL, timeout=10,
    ).strip()
    require(sha == head and api("")["visibility"] == "public")
    require(sha == api("/git/ref/heads/main")["object"]["sha"])
    # Inspect the most recent result, including queued, cancelled and failed runs.
    result = api(f"/actions/workflows/ci.yml/runs?event=push&branch=main&head_sha={sha}")["workflow_runs"][0]
    require(result["event"] == "push" and result["head_branch"] == "main" and result["head_sha"] == sha)
    require(result["status"] == "completed" and result["conclusion"] == "success")


def version(tag):
    require(STABLE.fullmatch(tag))
    return tuple(map(int, tag[1:].split(".")))


def digests(release):
    require(release["draft"] is False and release["prerelease"] is False)
    require(release["immutable"] is True)
    assets = release["assets"]
    require(len(assets) == 2)
    pins = {}
    for asset in assets:
        require(asset["state"] == "uploaded" and re.fullmatch("sha256:[0-9a-f]{64}", asset["digest"]))
        pins[asset["name"]] = asset["digest"][7:]
    return pins["install.sh"], pins["agents.tar.gz"]


def verify_last_plugin(release):
    require(release["tag_name"] == LAST_PLUGIN and release["id"] == 501135988)
    require(release["draft"] is False and release["prerelease"] is False)
    require(isinstance(release["published_at"], str) and release["published_at"] and release["assets"] == [])


def previous():
    candidate = (ROOT / "VERSION").read_text().strip()
    published = (ROOT / "PUBLISHED_VERSION").read_text().strip()
    if candidate == FIRST_FULL:
        # The initial full checkout documents the first standalone Crew installer.
        # Pin the actual Crew release separately from the cross-repository upgrade.
        require(published == FIRST_FULL)
        verify_last_plugin(api(f"/releases/tags/{LAST_PLUGIN}"))
        require(api(f"/git/ref/tags/{LAST_PLUGIN}")["object"]["sha"] == LAST_PLUGIN_SHA)
        predecessor, script, archive = LEGACY_INSTALLER
    else:
        require(version(FIRST_FULL) <= version(published) < version(candidate))
        predecessor = published
        release = api(f"/releases/tags/{predecessor}")
        require(release["tag_name"] == predecessor)
        script, archive = digests(release)
    latest = api("/releases/latest")
    if latest["tag_name"] == candidate:
        # A rerun after publication must recover the original pins from the
        # exact release it is verifying, even though latest has moved.
        require(api(f"/git/ref/tags/{candidate}")["object"]["sha"] == os.environ["GITHUB_SHA"])
        digests(latest)
        notes = [line for line in latest["body"].splitlines() if line.startswith("Previous release ")]
        require(notes == [f"Previous release {predecessor} {script} {archive}"])
    elif candidate == FIRST_FULL:
        verify_last_plugin(latest)
    else:
        require(latest["tag_name"] == predecessor and digests(latest) == (script, archive))
    print(f"previous={predecessor}")
    print(f"previous_script={script}")
    print(f"previous_archive={archive}")


def verify_published():
    tag = os.environ["VERSION"]
    commit = os.environ["GITHUB_SHA"]
    require(os.environ["GITHUB_REPOSITORY"] == REPOSITORY and os.environ["GITHUB_REF"] == "refs/heads/main")
    require(version(tag) >= version(FIRST_FULL) and COMMIT.fullmatch(commit))
    require(api("")["visibility"] == "public")
    release = api("/releases/latest")
    require(release["tag_name"] == tag and bool(release["published_at"]))
    require(digests(release) == (os.environ["INSTALLER_SHA"], os.environ["ARCHIVE_SHA"]))
    require(api(f"/git/ref/tags/{tag}")["object"]["sha"] == commit)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("main", "previous", "published"))
    args = parser.parse_args(argv)
    try:
        if args.action == "main":
            verify_main()
        elif args.action == "previous":
            previous()
        else:
            verify_published()
    except (OSError, ValueError, KeyError, IndexError, TypeError, AttributeError, subprocess.SubprocessError):
        print(f"release_context: invalid_or_missing_{args.action}", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
