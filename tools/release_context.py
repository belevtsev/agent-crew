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
REPOSITORY = "belevtsev/agent-crew"
STABLE = re.compile(r"v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)")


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


ADDON_ASSET = re.compile(r"agent-crew-addon-[a-z][a-z0-9-]*\.tar\.gz")


def _asset_pins(release):
    require(release["draft"] is False and release["prerelease"] is False)
    require(release["immutable"] is True)
    assets = release["assets"]
    require(isinstance(assets, list) and len(assets) >= 2)
    pins = {}
    for asset in assets:
        name = asset["name"]
        require(isinstance(name, str) and name not in pins)
        require(name in ("install.sh", "agent-crew.tar.gz") or ADDON_ASSET.fullmatch(name) is not None)
        require(asset["state"] == "uploaded" and re.fullmatch("sha256:[0-9a-f]{64}", asset["digest"]))
        pins[name] = asset["digest"][7:]
    require("install.sh" in pins and "agent-crew.tar.gz" in pins)
    return pins


def digests(release):
    pins = _asset_pins(release)
    return pins["install.sh"], pins["agent-crew.tar.gz"]


def _parse_addon_assets(raw):
    expected = {}
    if not raw:
        return expected
    for item in raw.split(","):
        name, sep, sha = item.partition(":")
        require(sep == ":" and ADDON_ASSET.fullmatch(name) is not None and name not in expected)
        require(re.fullmatch("[0-9a-f]{64}", sha) is not None)
        expected[name] = sha
    return expected


def previous():
    candidate = (ROOT / "VERSION").read_text().strip()
    published = (ROOT / "PUBLISHED_VERSION").read_text().strip()
    require(version(published) < version(candidate))
    release = api(f"/releases/tags/{published}")
    require(release["tag_name"] == published)
    script, archive = digests(release)
    latest = api("/releases/latest")
    if latest["tag_name"] == candidate:
        # A rerun after publication must recover the original pins from the
        # exact release it is verifying, even though latest has moved.
        require(api(f"/git/ref/tags/{candidate}")["object"]["sha"] == os.environ["GITHUB_SHA"])
        digests(latest)
        notes = [line for line in latest["body"].splitlines() if line.startswith("Previous release ")]
        require(notes == [f"Previous release {published} {script} {archive}"])
    else:
        require(latest["tag_name"] == published and digests(latest) == (script, archive))
    print(f"previous={published}")
    print(f"previous_script={script}")
    print(f"previous_archive={archive}")


def verify_published():
    tag = os.environ["VERSION"]
    commit = os.environ["GITHUB_SHA"]
    require(os.environ["GITHUB_REPOSITORY"] == REPOSITORY and os.environ["GITHUB_REF"] == "refs/heads/main")
    require(STABLE.fullmatch(tag) and COMMIT.fullmatch(commit))
    require(api("")["visibility"] == "public")
    release = api("/releases/latest")
    require(release["tag_name"] == tag and bool(release["published_at"]))
    pins = _asset_pins(release)
    require((pins["install.sh"], pins["agent-crew.tar.gz"]) == (os.environ["INSTALLER_SHA"], os.environ["ARCHIVE_SHA"]))
    addon_raw = os.environ.get("ADDON_ASSETS", "")
    if addon_raw:
        expected_addons = _parse_addon_assets(addon_raw)
        actual_addons = {k: v for k, v in pins.items() if k not in ("install.sh", "agent-crew.tar.gz")}
        require(actual_addons == expected_addons)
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
