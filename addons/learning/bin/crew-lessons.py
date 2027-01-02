#!/usr/bin/env python3
"""Opt-in, governed per-project lesson store for the Agent Crew learning addon.

Design invariants:
- Disabled by default until a repository explicitly runs `enable --repo DIR`.
- Private per-project SQLite database stored outside the repository under
  `${XDG_STATE_HOME:-$HOME/.local/state}/agent-crew/addons/learning/projects/<project_id>/`.
- Read-only lookup (`retrieve`) never creates directories or modifies state.
- Every lesson is bound to an immutable SHA-256 content digest (`content_sha256`) and a
  full-row lifecycle digest (`record_sha256`) verified against governance and outcome rows.
- `verify` records externally executed verification receipts bound to `content_sha256`
  without executing arbitrary shell commands inside the store CLI.
- Risk-tiered approval governance (case-insensitive distinct actor enforcement):
    * routine: passing verification receipt (exit 0) + 1 independent reviewer.
    * complex: passing verification receipt (exit 0) + 2 distinct independent reviewers.
    * critical: passing verification receipt (exit 0) + 2 distinct independent reviewers
      + distinct human approver.
- Never mutates Core Agent Crew prompts (`skills/agent-crew/` or `roles/`).
"""

from __future__ import annotations

import argparse
from contextlib import contextmanager
import hashlib
import json
import os
from pathlib import Path
import posixpath
import re
import secrets
import shutil
import sqlite3
import sys
import time
import tomllib

MARKER_REL = Path(".agent-crew/learning.toml")
VALID_RISKS = ("routine", "complex", "critical")
VALID_OUTCOMES = ("helped", "harmed", "neutral")
VALID_STATUSES = ("draft", "approved", "withdrawn", "superseded", "expired")
OUTCOME_COLUMNS = {
    "helped": "helped_count",
    "harmed": "harmed_count",
    "neutral": "neutral_count",
}
EXPIRY_SECONDS = 30 * 24 * 3600
FORBIDDEN_SCOPES = (
    "skills",
    "skills/agent-crew",
    "roles",
)
PROJECT_ID_RE = re.compile(r"^[0-9a-f]{32}$")
CONTROL_RE = re.compile(r"[\x00-\x1f\x7f]")
RECORD_FIELDS = (
    "id",
    "incident_key",
    "title",
    "risk",
    "scope",
    "summary",
    "guidance",
    "check_cmd",
    "author",
    "content_sha256",
    "status",
    "created_at",
    "expires_at",
    "verified_sha256",
    "verified_exit",
    "verified_evidence",
    "reviewer_1",
    "reviewer_2",
    "human_approver",
    "approved_at",
    "withdrawn_reason",
    "superseded_by",
    "helped_count",
    "harmed_count",
    "neutral_count",
)
SCHEMA_SQL = """
CREATE TABLE IF NOT EXISTS lessons (
    id TEXT PRIMARY KEY,
    incident_key TEXT NOT NULL,
    title TEXT NOT NULL,
    risk TEXT NOT NULL,
    scope TEXT NOT NULL,
    summary TEXT NOT NULL,
    guidance TEXT NOT NULL,
    check_cmd TEXT NOT NULL,
    author TEXT NOT NULL,
    content_sha256 TEXT NOT NULL,
    record_sha256 TEXT NOT NULL,
    status TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    expires_at INTEGER NOT NULL,
    verified_sha256 TEXT,
    verified_exit INTEGER,
    verified_evidence TEXT,
    reviewer_1 TEXT,
    reviewer_2 TEXT,
    human_approver TEXT,
    approved_at INTEGER,
    withdrawn_reason TEXT,
    superseded_by TEXT,
    helped_count INTEGER NOT NULL DEFAULT 0,
    harmed_count INTEGER NOT NULL DEFAULT 0,
    neutral_count INTEGER NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_lessons_active_incident
    ON lessons(incident_key)
    WHERE status IN ('draft', 'approved');
CREATE TABLE IF NOT EXISTS outcomes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    lesson_id TEXT NOT NULL,
    result TEXT NOT NULL,
    note TEXT NOT NULL,
    recorded_at INTEGER NOT NULL,
    FOREIGN KEY (lesson_id) REFERENCES lessons(id)
);
"""


class LearningError(Exception):
    """Expected operational or governance rejection."""

    def __init__(self, code: str, message: str, exit_code: int = 2) -> None:
        super().__init__(message)
        self.code = code
        self.exit_code = exit_code


def _require_text(value: str, label: str, *, max_len: int, allow_empty: bool = False) -> str:
    if not isinstance(value, str):
        raise LearningError("invalid_input", f"{label} must be text.")
    cleaned = value.strip()
    if not allow_empty and not cleaned:
        raise LearningError("invalid_input", f"{label} must be non-empty.")
    if len(cleaned) > max_len:
        raise LearningError("invalid_input", f"{label} exceeds maximum length ({max_len}).")
    if "\x00" in cleaned:
        raise LearningError("invalid_input", f"{label} contains an unsupported NUL byte.")
    return cleaned


def _check_no_symlinks_under(base: Path, target: Path) -> None:
    rel = target.relative_to(base)
    current = base
    for part in rel.parts:
        current = current / part
        if current.is_symlink():
            raise LearningError("symlink_forbidden", f"Refusing symlink path component: {part}.")


def _state_base() -> Path:
    xdg = os.environ.get("XDG_STATE_HOME", "").strip()
    if xdg:
        raw = Path(xdg)
        if not raw.is_absolute():
            raise LearningError("invalid_state_home", "XDG_STATE_HOME must be an absolute path.")
        if raw.is_symlink():
            raise LearningError("symlink_forbidden", "Refusing symlinked XDG_STATE_HOME.")
        return raw.resolve()
    home = Path.home().resolve()
    local_dir = home / ".local"
    state_dir = local_dir / "state"
    _check_no_symlinks_under(home, state_dir)
    return state_dir


def _state_root() -> tuple[Path, Path]:
    base = _state_base()
    root = base / "agent-crew/addons/learning"
    _check_no_symlinks_under(base, root)
    return base, root


def _db_path(project_id: str) -> tuple[Path, Path]:
    if not PROJECT_ID_RE.fullmatch(project_id):
        raise LearningError("invalid_project_id", "Invalid project identifier in .agent-crew/learning.toml.")
    base, root = _state_root()
    path = root / "projects" / project_id / "lessons.sqlite3"
    _check_no_symlinks_under(base, path)
    return base, path


def _ensure_private_dir(base: Path, target: Path) -> None:
    _check_no_symlinks_under(base, target)
    if not base.exists():
        base.mkdir(parents=True, exist_ok=True, mode=0o700)
    current = base
    for part in target.relative_to(base).parts:
        current = current / part
        if current.is_symlink():
            raise LearningError("symlink_forbidden", f"Refusing symlink directory component: {part}.")
        if not current.exists():
            current.mkdir(mode=0o700)
        elif not current.is_dir():
            raise LearningError("invalid_store", "Expected a directory in the lesson store path.")
        os.chmod(current, 0o700)


def _content_hash(
    title: str, risk: str, scope: str, summary: str, guidance: str, check_cmd: str, author: str,
) -> str:
    canonical = json.dumps(
        {
            "author": author,
            "check_cmd": check_cmd,
            "guidance": guidance,
            "risk": risk,
            "scope": scope,
            "summary": summary,
            "title": title,
        },
        sort_keys=True,
        separators=(",", ":"),
        ensure_ascii=True,
    )
    return hashlib.sha256(canonical.encode("utf-8")).hexdigest()


def _record_hash(record: dict[str, object]) -> str:
    canonical = json.dumps(
        {field: record[field] for field in RECORD_FIELDS},
        sort_keys=True,
        separators=(",", ":"),
        ensure_ascii=True,
    )
    return hashlib.sha256(canonical.encode("utf-8")).hexdigest()


def _normalize_rel_path(raw: str, *, allow_star: bool) -> str:
    if not isinstance(raw, str):
        raise LearningError("invalid_scope", "Path must be text.")
    cleaned = raw.strip()
    if CONTROL_RE.search(cleaned) or "\\" in cleaned:
        raise LearningError("invalid_scope", "Lesson scope must use forward slashes without control characters.")
    if allow_star and (not cleaned or cleaned == "*"):
        return "*"
    if cleaned.startswith("/"):
        raise LearningError("invalid_scope", "Lesson scope must be repository-relative or '*'.")
    while cleaned.startswith("./"):
        cleaned = cleaned[2:]
    if not cleaned:
        if allow_star:
            return "*"
        raise LearningError("invalid_scope", "Lesson scope must be non-empty.")
    segments = cleaned.split("/")
    if any(seg == ".." for seg in segments):
        raise LearningError("invalid_scope", "Lesson scope may not contain parent traversal ('..').")
    norm = posixpath.normpath(cleaned)
    if norm == ".":
        if allow_star:
            return "*"
        raise LearningError("invalid_scope", "Lesson scope must name a repository path or '*'.")
    if norm.startswith("/") or norm == ".." or norm.startswith("../"):
        raise LearningError("invalid_scope", "Lesson scope must be repository-relative or '*'.")
    return norm


def _validate_scope(scope: str) -> str:
    norm = _normalize_rel_path(scope, allow_star=True)
    low = norm.casefold()
    for forbidden in FORBIDDEN_SCOPES:
        if low == forbidden or low.startswith(forbidden + "/"):
            raise LearningError(
                "core_prompt_mutation_forbidden",
                f"Lessons may not target Core prompt paths ({forbidden}).",
            )
    return norm


def _validate_actors(risk: str, author: str, r1: str, r2: str, human: str) -> None:
    author_k = author.strip().casefold()
    r1_k = r1.strip().casefold()
    r2_k = r2.strip().casefold()
    human_k = human.strip().casefold()
    if not r1_k or r1_k == author_k:
        raise LearningError("reviewer_required", "An independent reviewer distinct from the author is required.")
    if risk in ("complex", "critical"):
        if not r2_k or r2_k in (author_k, r1_k):
            raise LearningError(
                "second_reviewer_required",
                f"{risk.capitalize()} lessons require two distinct independent reviewers.",
            )
    if risk == "critical":
        if not human_k:
            raise LearningError(
                "human_authority_required",
                "Critical lessons require explicit human approval (--human-approver).",
            )
        if human_k in (author_k, r1_k, r2_k):
            raise LearningError(
                "human_authority_required",
                "Critical human approver must be distinct from the author and reviewers.",
            )


def _read_marker(repo: Path) -> dict | None:
    marker = repo / MARKER_REL
    _check_no_symlinks_under(repo, marker)
    if not marker.exists():
        return None
    if not marker.is_file():
        raise LearningError("invalid_marker", ".agent-crew/learning.toml must be a regular file.")
    try:
        data = tomllib.loads(marker.read_text(encoding="utf-8"))
    except (OSError, tomllib.TOMLDecodeError) as exc:
        raise LearningError("invalid_marker", f"Cannot parse .agent-crew/learning.toml: {exc}") from None
    if not isinstance(data, dict) or data.get("version") != 1 or not isinstance(data.get("enabled"), bool):
        raise LearningError("invalid_marker", "Invalid .agent-crew/learning.toml schema.")
    project_id = data.get("project_id", "")
    if not isinstance(project_id, str) or not PROJECT_ID_RE.fullmatch(project_id):
        raise LearningError("invalid_marker", "Invalid project_id in .agent-crew/learning.toml.")
    return data


def _require_enabled(repo: Path, *, read_only: bool = False) -> dict:
    if read_only:
        raise LearningError("read_only_mode", "Writes are forbidden in read-only mode.")
    marker = _read_marker(repo)
    if not marker or not marker.get("enabled"):
        raise LearningError(
            "learning_disabled",
            "Project learning is disabled by default. Run `crew-lessons.py enable --repo <dir>` first.",
        )
    return marker


def _open_db(project_id: str, *, read_only: bool = False) -> sqlite3.Connection:
    base, path = _db_path(project_id)
    if read_only:
        if not path.is_file() or path.is_symlink():
            raise FileNotFoundError(path)
        conn = sqlite3.connect(f"{path.as_uri()}?mode=ro", uri=True, timeout=15.0)
        conn.execute("PRAGMA busy_timeout = 15000")
    else:
        _ensure_private_dir(base, path.parent)
        if not path.exists():
            flags = os.O_CREAT | os.O_EXCL | os.O_WRONLY | getattr(os, "O_NOFOLLOW", 0)
            try:
                fd = os.open(str(path), flags, 0o600)
            except FileExistsError:
                _check_no_symlinks_under(base, path)
            else:
                os.close(fd)
        else:
            _check_no_symlinks_under(base, path)
            if not path.is_file():
                raise LearningError("invalid_store", "Lesson database path is not a regular file.")
            os.chmod(path, 0o600)
        conn = sqlite3.connect(str(path), timeout=15.0, isolation_level=None)
        conn.execute("PRAGMA foreign_keys = ON")
        conn.execute("PRAGMA busy_timeout = 15000")
        conn.executescript(SCHEMA_SQL)
    conn.row_factory = sqlite3.Row
    return conn


@contextmanager
def _write_tx(conn: sqlite3.Connection):
    conn.execute("BEGIN IMMEDIATE")
    try:
        yield
    except BaseException:
        if conn.in_transaction:
            conn.execute("ROLLBACK")
        raise
    else:
        conn.execute("COMMIT")


def _verify_row_integrity(row: sqlite3.Row, conn: sqlite3.Connection) -> None:
    record = dict(row)
    expected_content = _content_hash(
        record["title"], record["risk"], record["scope"], record["summary"],
        record["guidance"], record["check_cmd"], record["author"],
    )
    if record.get("content_sha256") != expected_content:
        raise LearningError(
            "integrity_error",
            f"Lesson {record['id']} failed immutable content checksum verification.",
            exit_code=3,
        )
    if record.get("record_sha256") != _record_hash(record):
        raise LearningError(
            "integrity_error",
            f"Lesson {record['id']} failed lifecycle record integrity verification.",
            exit_code=3,
        )
    if record["risk"] not in VALID_RISKS or record["status"] not in VALID_STATUSES:
        raise LearningError("integrity_error", f"Lesson {record['id']} has invalid risk or status.", exit_code=3)
    try:
        if _validate_scope(record["scope"]) != record["scope"]:
            raise ValueError
    except (LearningError, ValueError):
        raise LearningError("integrity_error", f"Lesson {record['id']} has an invalid or forbidden scope.", exit_code=3) from None
    if record["status"] == "approved":
        if record["verified_sha256"] != record["content_sha256"] or record["verified_exit"] != 0:
            raise LearningError("integrity_error", f"Approved lesson {record['id']} lacks valid verification.", exit_code=3)
        try:
            _validate_actors(
                record["risk"], record["author"],
                record["reviewer_1"] or "", record["reviewer_2"] or "", record["human_approver"] or "",
            )
        except LearningError:
            raise LearningError("integrity_error", f"Approved lesson {record['id']} fails actor separation.", exit_code=3) from None
    counts = {"helped": 0, "harmed": 0, "neutral": 0}
    for outcome_row in conn.execute(
        "SELECT result, COUNT(*) AS cnt FROM outcomes WHERE lesson_id = ? GROUP BY result",
        (record["id"],),
    ).fetchall():
        res = outcome_row["result"]
        if res not in counts:
            raise LearningError("integrity_error", f"Lesson {record['id']} has an unknown outcome kind.", exit_code=3)
        counts[res] = outcome_row["cnt"]
    if (
        record["helped_count"] != counts["helped"]
        or record["harmed_count"] != counts["harmed"]
        or record["neutral_count"] != counts["neutral"]
    ):
        raise LearningError("integrity_error", f"Lesson {record['id']} outcome counters do not match outcomes log.", exit_code=3)


def _update_record_hash(conn: sqlite3.Connection, lesson_id: str) -> None:
    row = conn.execute("SELECT * FROM lessons WHERE id = ?", (lesson_id,)).fetchone()
    if row is None:
        raise LearningError("lesson_not_found", f"Unknown lesson: {lesson_id}")
    digest = _record_hash(dict(row))
    conn.execute("UPDATE lessons SET record_sha256 = ? WHERE id = ?", (digest, lesson_id))


def cmd_enable(args: argparse.Namespace, now: int) -> dict:
    del now
    if args.read_only:
        raise LearningError("read_only_mode", "Writes are forbidden in read-only mode.")
    repo = args.repo.resolve()
    if not repo.is_dir():
        raise LearningError("missing_repo", f"Repository directory not found: {repo}")
    existing = _read_marker(repo)
    project_id = existing["project_id"] if existing else secrets.token_hex(16)
    marker = repo / MARKER_REL
    _check_no_symlinks_under(repo, marker)
    marker.parent.mkdir(parents=True, exist_ok=True)
    _check_no_symlinks_under(repo, marker)
    marker.write_text(
        f'version = 1\nenabled = true\nproject_id = "{project_id}"\n',
        encoding="utf-8",
    )
    conn = _open_db(project_id, read_only=False)
    conn.close()
    return {"enabled": True, "project_id": project_id, "marker": str(marker)}


def cmd_disable(args: argparse.Namespace, now: int) -> dict:
    del now
    if args.read_only:
        raise LearningError("read_only_mode", "Writes are forbidden in read-only mode.")
    repo = args.repo.resolve()
    existing = _read_marker(repo)
    if not existing:
        return {"enabled": False, "deleted": False}
    project_id = existing["project_id"]
    marker = repo / MARKER_REL
    _check_no_symlinks_under(repo, marker)
    marker.write_text(
        f'version = 1\nenabled = false\nproject_id = "{project_id}"\n',
        encoding="utf-8",
    )
    deleted = False
    if args.delete_data:
        base, db_file = _db_path(project_id)
        store_dir = db_file.parent
        _check_no_symlinks_under(base, store_dir)
        if store_dir.exists():
            if not store_dir.is_dir():
                raise LearningError("invalid_store", "Lesson store directory is not a directory.")
            shutil.rmtree(store_dir)
            deleted = True
    return {"enabled": False, "project_id": project_id, "deleted": deleted}


def cmd_draft(args: argparse.Namespace, now: int) -> dict:
    marker = _require_enabled(args.repo.resolve(), read_only=args.read_only)
    scope = _validate_scope(args.scope)
    title = _require_text(args.title, "title", max_len=200)
    summary = _require_text(args.summary, "summary", max_len=1000)
    guidance = _require_text(args.guidance, "guidance", max_len=4000)
    check_cmd = _require_text(args.check_cmd, "check_cmd", max_len=1000)
    author = _require_text(args.author, "author", max_len=120)
    incident_key = (
        _require_text(args.incident_key, "incident_key", max_len=120)
        if args.incident_key is not None
        else hashlib.sha256(f"{title}|{scope}|{summary}".encode("utf-8")).hexdigest()[:24]
    )
    content_sha = _content_hash(title, args.risk, scope, summary, guidance, check_cmd, author)
    lesson_id = f"L-{content_sha[:24]}"

    conn = _open_db(marker["project_id"], read_only=False)
    try:
        with _write_tx(conn):
            existing = conn.execute(
                "SELECT * FROM lessons WHERE incident_key = ? AND status IN ('draft', 'approved')",
                (incident_key,),
            ).fetchone()
            if existing is not None:
                _verify_row_integrity(existing, conn)
                return {
                    "id": existing["id"],
                    "content_sha256": existing["content_sha256"],
                    "status": existing["status"],
                    "deduplicated": True,
                }
            same_id = conn.execute("SELECT * FROM lessons WHERE id = ?", (lesson_id,)).fetchone()
            if same_id is not None:
                _verify_row_integrity(same_id, conn)
                if same_id["status"] in ("draft", "approved"):
                    return {
                        "id": same_id["id"],
                        "content_sha256": same_id["content_sha256"],
                        "status": same_id["status"],
                        "deduplicated": True,
                    }
                lesson_id = f"L-{content_sha[:24]}-{secrets.token_hex(4)}"
            row_dict = {
                "id": lesson_id,
                "incident_key": incident_key,
                "title": title,
                "risk": args.risk,
                "scope": scope,
                "summary": summary,
                "guidance": guidance,
                "check_cmd": check_cmd,
                "author": author,
                "content_sha256": content_sha,
                "status": "draft",
                "created_at": now,
                "expires_at": now + EXPIRY_SECONDS,
                "verified_sha256": None,
                "verified_exit": None,
                "verified_evidence": None,
                "reviewer_1": None,
                "reviewer_2": None,
                "human_approver": None,
                "approved_at": None,
                "withdrawn_reason": None,
                "superseded_by": None,
                "helped_count": 0,
                "harmed_count": 0,
                "neutral_count": 0,
            }
            record_sha = _record_hash(row_dict)
            conn.execute(
                """
                INSERT INTO lessons (
                    id, incident_key, title, risk, scope, summary, guidance, check_cmd,
                    author, content_sha256, record_sha256, status, created_at, expires_at
                ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'draft', ?, ?)
                """,
                (
                    lesson_id, incident_key, title, args.risk, scope, summary,
                    guidance, check_cmd, author, content_sha, record_sha,
                    now, now + EXPIRY_SECONDS,
                ),
            )
    finally:
        conn.close()
    return {
        "id": lesson_id,
        "incident_key": incident_key,
        "content_sha256": content_sha,
        "status": "draft",
        "expires_at": now + EXPIRY_SECONDS,
        "deduplicated": False,
    }


def cmd_verify(args: argparse.Namespace, now: int) -> dict:
    marker = _require_enabled(args.repo.resolve(), read_only=args.read_only)
    evidence = _require_text(args.evidence, "evidence", max_len=4000)
    conn = _open_db(marker["project_id"], read_only=False)
    expired = False
    try:
        with _write_tx(conn):
            row = conn.execute("SELECT * FROM lessons WHERE id = ?", (args.id,)).fetchone()
            if row is None:
                raise LearningError("lesson_not_found", f"Unknown lesson: {args.id}")
            _verify_row_integrity(row, conn)
            if row["status"] != "draft":
                raise LearningError("invalid_state", f"Only draft lessons can be verified (status={row['status']}).")
            if now >= row["expires_at"]:
                conn.execute("UPDATE lessons SET status = 'expired' WHERE id = ?", (args.id,))
                _update_record_hash(conn, args.id)
                expired = True
            else:
                conn.execute(
                    "UPDATE lessons SET verified_sha256 = ?, verified_exit = ?, verified_evidence = ? WHERE id = ?",
                    (row["content_sha256"], args.exit_code, evidence, args.id),
                )
                _update_record_hash(conn, args.id)
                verified_sha = row["content_sha256"]
    finally:
        conn.close()
    if expired:
        raise LearningError("draft_expired", f"Lesson draft {args.id} has expired after 30 days.")
    return {
        "id": args.id,
        "verified_sha256": verified_sha,
        "verified_exit": args.exit_code,
    }


def cmd_approve(args: argparse.Namespace, now: int) -> dict:
    marker = _require_enabled(args.repo.resolve(), read_only=args.read_only)
    conn = _open_db(marker["project_id"], read_only=False)
    expired = False
    try:
        with _write_tx(conn):
            row = conn.execute("SELECT * FROM lessons WHERE id = ?", (args.id,)).fetchone()
            if row is None:
                raise LearningError("lesson_not_found", f"Unknown lesson: {args.id}")
            _verify_row_integrity(row, conn)
            if row["status"] != "draft":
                raise LearningError("invalid_state", f"Only draft lessons can be approved (status={row['status']}).")
            if now >= row["expires_at"]:
                conn.execute("UPDATE lessons SET status = 'expired' WHERE id = ?", (args.id,))
                _update_record_hash(conn, args.id)
                expired = True
            else:
                if row["verified_sha256"] != row["content_sha256"] or row["verified_exit"] != 0:
                    raise LearningError(
                        "unverified_lesson",
                        "Lesson must have a recorded passing verification receipt (exit 0) bound to its content digest before approval.",
                    )
                r1 = _require_text(args.reviewer, "reviewer", max_len=120)
                r2 = _require_text(args.second_reviewer, "second_reviewer", max_len=120) if args.second_reviewer else ""
                human = _require_text(args.human_approver, "human_approver", max_len=120) if args.human_approver else ""
                _validate_actors(row["risk"], row["author"], r1, r2, human)
                conn.execute(
                    """
                    UPDATE lessons
                    SET status = 'approved', reviewer_1 = ?, reviewer_2 = ?, human_approver = ?, approved_at = ?
                    WHERE id = ?
                    """,
                    (r1, r2 or None, human or None, now, args.id),
                )
                _update_record_hash(conn, args.id)
                risk = row["risk"]
                content_sha = row["content_sha256"]
    finally:
        conn.close()
    if expired:
        raise LearningError("draft_expired", f"Lesson draft {args.id} has expired after 30 days.")
    return {
        "id": args.id,
        "status": "approved",
        "risk": risk,
        "content_sha256": content_sha,
    }


def _scope_specificity(scope: str, target_path: str | None) -> int | None:
    if scope == "*":
        return 0
    if not target_path:
        return None
    try:
        norm = _normalize_rel_path(target_path, allow_star=False)
    except LearningError:
        return None
    if norm == scope or norm.startswith(scope.rstrip("/") + "/"):
        return len(scope.rstrip("/"))
    return None


def cmd_retrieve(args: argparse.Namespace, now: int) -> dict:
    del now
    # Strictly read-only: never creates directories or mutates the store.
    if args.limit < 0:
        raise LearningError("invalid_limit", "--limit must be zero or positive.")
    repo = args.repo.resolve()
    marker = _read_marker(repo)
    if not marker or not marker.get("enabled"):
        return {"enabled": False, "lessons": []}
    try:
        conn = _open_db(marker["project_id"], read_only=True)
    except FileNotFoundError:
        return {"enabled": True, "lessons": []}

    risk_rank = {"routine": 1, "complex": 2, "critical": 3}
    max_risk = risk_rank[args.risk]
    matches: list[tuple[tuple[int, int, int], dict]] = []
    try:
        rows = conn.execute("SELECT * FROM lessons WHERE status = 'approved'").fetchall()
        for row in rows:
            _verify_row_integrity(row, conn)
            if risk_rank.get(row["risk"], 99) > max_risk:
                continue
            spec = _scope_specificity(row["scope"], args.path)
            if spec is None:
                continue
            score = row["helped_count"] - row["harmed_count"]
            entry = {
                "id": row["id"],
                "title": row["title"],
                "risk": row["risk"],
                "scope": row["scope"],
                "summary": row["summary"],
                "guidance": row["guidance"],
                "check_cmd": row["check_cmd"],
                "content_sha256": row["content_sha256"],
                "helped_count": row["helped_count"],
                "harmed_count": row["harmed_count"],
                "caution": row["harmed_count"] > row["helped_count"],
            }
            matches.append(((spec, score, row["approved_at"] or 0), entry))
    finally:
        conn.close()

    matches.sort(key=lambda item: item[0], reverse=True)
    return {
        "enabled": True,
        "lessons": [entry for _, entry in matches[: args.limit]],
    }


def cmd_record_outcome(args: argparse.Namespace, now: int) -> dict:
    marker = _require_enabled(args.repo.resolve(), read_only=args.read_only)
    note = _require_text(args.note, "note", max_len=1000, allow_empty=True)
    col = OUTCOME_COLUMNS.get(args.result)
    if col is None:
        raise LearningError("invalid_input", f"Unsupported outcome: {args.result}")
    conn = _open_db(marker["project_id"], read_only=False)
    try:
        with _write_tx(conn):
            row = conn.execute("SELECT * FROM lessons WHERE id = ?", (args.id,)).fetchone()
            if row is None:
                raise LearningError("lesson_not_found", f"Unknown lesson: {args.id}")
            _verify_row_integrity(row, conn)
            if row["status"] != "approved":
                raise LearningError("invalid_state", "Outcomes can only be recorded for approved lessons.")
            conn.execute(f"UPDATE lessons SET {col} = {col} + 1 WHERE id = ?", (args.id,))
            conn.execute(
                "INSERT INTO outcomes (lesson_id, result, note, recorded_at) VALUES (?, ?, ?, ?)",
                (args.id, args.result, note, now),
            )
            _update_record_hash(conn, args.id)
            updated = conn.execute(
                "SELECT helped_count, harmed_count, neutral_count FROM lessons WHERE id = ?", (args.id,)
            ).fetchone()
    finally:
        conn.close()
    return {
        "id": args.id,
        "result": args.result,
        "helped_count": updated["helped_count"],
        "harmed_count": updated["harmed_count"],
        "neutral_count": updated["neutral_count"],
    }


def cmd_withdraw(args: argparse.Namespace, now: int) -> dict:
    del now
    marker = _require_enabled(args.repo.resolve(), read_only=args.read_only)
    reason = _require_text(args.reason, "reason", max_len=1000)
    superseded_by = (
        _require_text(args.superseded_by, "superseded_by", max_len=120)
        if args.superseded_by is not None
        else None
    )
    status = "superseded" if superseded_by else "withdrawn"
    conn = _open_db(marker["project_id"], read_only=False)
    try:
        with _write_tx(conn):
            row = conn.execute("SELECT * FROM lessons WHERE id = ?", (args.id,)).fetchone()
            if row is None:
                raise LearningError("lesson_not_found", f"Unknown lesson: {args.id}")
            _verify_row_integrity(row, conn)
            if row["status"] not in ("draft", "approved"):
                raise LearningError("invalid_state", f"Lesson {args.id} is already {row['status']}.")
            if superseded_by is not None:
                if superseded_by == args.id:
                    raise LearningError("invalid_superseder", "A lesson cannot supersede itself.")
                replacement = conn.execute("SELECT * FROM lessons WHERE id = ?", (superseded_by,)).fetchone()
                if replacement is None:
                    raise LearningError("invalid_superseder", f"Superseding lesson not found: {superseded_by}")
                _verify_row_integrity(replacement, conn)
                if replacement["status"] != "approved":
                    raise LearningError(
                        "invalid_superseder",
                        f"Superseding lesson {superseded_by} must be approved (status={replacement['status']}).",
                    )
            conn.execute(
                "UPDATE lessons SET status = ?, withdrawn_reason = ?, superseded_by = ? WHERE id = ?",
                (status, reason, superseded_by, args.id),
            )
            _update_record_hash(conn, args.id)
    finally:
        conn.close()
    return {"id": args.id, "status": status, "superseded_by": superseded_by}


def cmd_prune_expired(args: argparse.Namespace, now: int) -> dict:
    marker = _require_enabled(args.repo.resolve(), read_only=args.read_only)
    conn = _open_db(marker["project_id"], read_only=False)
    expired = 0
    try:
        with _write_tx(conn):
            rows = conn.execute(
                "SELECT * FROM lessons WHERE status = 'draft' AND expires_at <= ?",
                (now,),
            ).fetchall()
            for row in rows:
                _verify_row_integrity(row, conn)
                conn.execute("UPDATE lessons SET status = 'expired' WHERE id = ?", (row["id"],))
                _update_record_hash(conn, row["id"])
                expired += 1
    finally:
        conn.close()
    return {"expired": expired}


def cmd_doctor(args: argparse.Namespace, now: int) -> dict:
    del now
    if args.repo is None:
        return {"ok": True, "mode": "addon-only", "message": "Learning addon CLI available (opt-in per repository)."}
    repo = args.repo.resolve()
    marker = _read_marker(repo)
    if not marker or not marker.get("enabled"):
        return {"ok": True, "enabled": False, "lessons_checked": 0}
    try:
        conn = _open_db(marker["project_id"], read_only=True)
    except FileNotFoundError:
        return {"ok": True, "enabled": True, "lessons_checked": 0}
    checked = 0
    try:
        for row in conn.execute("SELECT * FROM lessons").fetchall():
            _verify_row_integrity(row, conn)
            checked += 1
    finally:
        conn.close()
    return {"ok": True, "enabled": True, "lessons_checked": checked}


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description="Opt-in governed project lesson store for Agent Crew.")
    sub = parser.add_subparsers(dest="command", required=True)

    p_enable = sub.add_parser("enable", help="explicitly opt a repository into project learning")
    p_enable.add_argument("--repo", type=Path, required=True)
    p_enable.add_argument("--read-only", action="store_true")

    p_disable = sub.add_parser("disable", help="disable project learning and optionally delete its local store")
    p_disable.add_argument("--repo", type=Path, required=True)
    p_disable.add_argument("--delete-data", action="store_true")
    p_disable.add_argument("--read-only", action="store_true")

    p_draft = sub.add_parser("draft", help="create an immutable versioned lesson draft")
    p_draft.add_argument("--repo", type=Path, required=True)
    p_draft.add_argument("--title", required=True)
    p_draft.add_argument("--risk", choices=VALID_RISKS, required=True)
    p_draft.add_argument("--scope", required=True)
    p_draft.add_argument("--summary", required=True)
    p_draft.add_argument("--guidance", required=True)
    p_draft.add_argument("--check-cmd", required=True)
    p_draft.add_argument("--author", default="coder")
    p_draft.add_argument("--incident-key")
    p_draft.add_argument("--read-only", action="store_true")

    p_verify = sub.add_parser("verify", help="record an externally executed verification receipt bound to a draft")
    p_verify.add_argument("--repo", type=Path, required=True)
    p_verify.add_argument("--id", required=True)
    p_verify.add_argument("--exit-code", type=int, required=True)
    p_verify.add_argument("--evidence", required=True)
    p_verify.add_argument("--read-only", action="store_true")

    p_approve = sub.add_parser("approve", help="approve a verified draft under risk-tiered governance")
    p_approve.add_argument("--repo", type=Path, required=True)
    p_approve.add_argument("--id", required=True)
    p_approve.add_argument("--reviewer", required=True)
    p_approve.add_argument("--second-reviewer")
    p_approve.add_argument("--human-approver")
    p_approve.add_argument("--read-only", action="store_true")

    p_retrieve = sub.add_parser("retrieve", help="read-only lookup of approved matching lessons")
    p_retrieve.add_argument("--repo", type=Path, required=True)
    p_retrieve.add_argument("--risk", choices=VALID_RISKS, default="critical")
    p_retrieve.add_argument("--path")
    p_retrieve.add_argument("--limit", type=int, default=5)

    p_outcome = sub.add_parser("record-outcome", help="record whether an approved lesson helped or harmed")
    p_outcome.add_argument("--repo", type=Path, required=True)
    p_outcome.add_argument("--id", required=True)
    p_outcome.add_argument("--result", choices=VALID_OUTCOMES, required=True)
    p_outcome.add_argument("--note", default="")
    p_outcome.add_argument("--read-only", action="store_true")

    p_withdraw = sub.add_parser("withdraw", help="immediately withdraw or supersede a lesson")
    p_withdraw.add_argument("--repo", type=Path, required=True)
    p_withdraw.add_argument("--id", required=True)
    p_withdraw.add_argument("--reason", required=True)
    p_withdraw.add_argument("--superseded-by")
    p_withdraw.add_argument("--read-only", action="store_true")

    p_prune = sub.add_parser("prune-expired", help="mark expired unapproved drafts")
    p_prune.add_argument("--repo", type=Path, required=True)
    p_prune.add_argument("--read-only", action="store_true")

    p_doctor = sub.add_parser("doctor", help="offline integrity check of the lesson store")
    p_doctor.add_argument("--repo", type=Path)

    return parser


def main(argv: list[str] | None = None, *, now: int | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    timestamp = int(time.time()) if now is None else now
    dispatch = {
        "enable": cmd_enable,
        "disable": cmd_disable,
        "draft": cmd_draft,
        "verify": cmd_verify,
        "approve": cmd_approve,
        "retrieve": cmd_retrieve,
        "record-outcome": cmd_record_outcome,
        "withdraw": cmd_withdraw,
        "prune-expired": cmd_prune_expired,
        "doctor": cmd_doctor,
    }
    try:
        result = dispatch[args.command](args, timestamp)
    except LearningError as exc:
        print(json.dumps({"ok": False, "error": exc.code, "message": str(exc)}), file=sys.stderr)
        return exc.exit_code
    except (sqlite3.Error, OSError):
        print(
            json.dumps({
                "ok": False,
                "error": "storage_error",
                "message": "Lesson store could not be read or updated safely.",
            }),
            file=sys.stderr,
        )
        return 3
    print(json.dumps({"ok": True, **result}, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
