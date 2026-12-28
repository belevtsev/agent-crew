"""Identify the checkout and evaluation inputs when a native run starts."""

from __future__ import annotations

import hashlib
from pathlib import Path
import re
import subprocess


ROOT = Path(__file__).resolve().parents[1]
COMMIT = re.compile(r"[0-9a-f]{40}(?:[0-9a-f]{24})?")
FOLDERS = ("tools", "evals")
SUFFIXES = (".py", ".json", ".toml")


def checkout_commit(root: Path) -> str | None:
    # Source copies may run local exercises. They cannot identify a release
    # revision, even if an enclosing or caller's repository has a HEAD.
    try:
        checkout, revision = subprocess.check_output(
            ["git", "rev-parse", "--show-toplevel", "--verify", "HEAD"],
            cwd=root, text=True, stderr=subprocess.DEVNULL, timeout=10,
        ).splitlines()
        if Path(checkout).resolve() != root.resolve() or not COMMIT.fullmatch(revision):
            return None
        # Keep collection read-only. Include new or ignored scoring inputs as
        # well as tracked working-tree and index changes.
        patterns = [f"{folder}/*{suffix}" for folder in FOLDERS for suffix in SUFFIXES]
        dirty = subprocess.check_output(
            ["git", "--no-optional-locks", "status", "--porcelain", "--untracked-files=all",
             "--ignored", "--", *patterns], cwd=root, stderr=subprocess.DEVNULL, timeout=10,
        )
    except (OSError, ValueError, subprocess.SubprocessError):
        return None
    return None if dirty else revision


def producer(root: Path = ROOT) -> dict[str, str | None]:
    """Fingerprint paths and contents, including scorers absent from the bundle."""
    sources = [
        path for folder in FOLDERS for path in (root / folder).rglob("*")
        if path.suffix in SUFFIXES and path.is_file()
    ]
    digest = hashlib.sha256()
    for path in sorted(sources):
        digest.update(path.relative_to(root).as_posix().encode() + b"\0")
        digest.update(hashlib.sha256(path.read_bytes()).digest())
    return {"producer_commit": checkout_commit(root), "evaluation_source_sha256": digest.hexdigest()}
