"""Shared worktree fingerprint for the runner and its synthetic regression tests."""

import hashlib
import json
import os
from pathlib import Path
from stat import S_IXUSR


def sha256(path: Path) -> str:
    # This helper is also embedded in verify.py. A native login shell can
    # select macOS Python 3.9 even when the evaluator itself uses 3.11.
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def snapshot(workspace: Path) -> dict[str, str]:
    result = {}
    for root, directories, files in os.walk(workspace, followlinks=False):
        folder = Path(root)
        if folder == workspace:
            directories[:] = [name for name in directories if name != ".git"]
        for name in [*directories, *files]:
            path = folder / name
            key = path.relative_to(workspace).as_posix()
            if path.is_symlink():
                result[key] = "symlink"
            elif path.is_file():
                # Match Git's executable flag. Non-executable files retain their
                # plain digest, which the runner also uses to check seeded tests.
                digest = sha256(path)
                result[key] = "executable:" + digest if path.stat().st_mode & S_IXUSR else digest
            elif not path.is_dir():
                result[key] = "nonregular"
    return result


def tree_digest(tree: dict[str, str]) -> str:
    return hashlib.sha256(json.dumps(tree, sort_keys=True).encode()).hexdigest()
