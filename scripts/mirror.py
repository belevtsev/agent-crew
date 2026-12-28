"""Mirror the verified upstream Claude directory into the public mirror repository."""

import json
import os
import re
import subprocess
import sys
import tempfile
from dataclasses import astuple, dataclass
from datetime import datetime
from pathlib import Path
from urllib.error import HTTPError, URLError
from urllib.request import HTTPRedirectHandler, Request, build_opener


UPSTREAM = "belevtsev/agents"
DESTINATION = "belevtsev/agents-crew"
BRANCH_REF = "refs/heads/claude-directory"
BOT = "github-actions[bot]"
EMAIL = "41898282+github-actions[bot]@users.noreply.github.com"
RELEASE_JOBS = {
    "validate", "publish", "public-install (ubuntu-latest)",
    "public-install (macos-latest)", "directory-plugins",
}
ASSETS = ("agents.tar.gz", "install.sh")
TAG = re.compile(r"v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})")
SHA1 = re.compile(r"[a-f0-9]{40}")
SHA256 = re.compile(r"[a-f0-9]{64}")
DIGEST = re.compile(r"sha256:[a-f0-9]{64}")
NUMBER = re.compile(r"[1-9][0-9]{0,18}")
MANIFEST = ".claude-plugin/plugin.json"
FIRST_TAG = "v1.0.0"
PLUGIN_NAME = "agents-crew"
PLUGIN_DISPLAY_NAME = "Agents Crew"
LEGACY_NAMESPACE = re.compile(rb"(?<![A-Za-z0-9_-])agents:")
ROOT_FILES = {MANIFEST, "README.md", "LICENSE", "icon.png"}
SLUG = r"[a-z0-9]+(?:-[a-z0-9]+)*"
AGENT = re.compile(rf"agents/{SLUG}\.md")
SKILL = re.compile(rf"skills/({SLUG})/(SKILL\.md|references/{SLUG}\.md)")
MAX_FILES = 128
MAX_BLOB_BYTES = 2 * 1024 * 1024
MAX_TREE_BYTES = 8 * 1024 * 1024
SOURCE_LABELS = (
    "Upstream release", "Source commit", "Claude directory commit", "Workflow run",
    "Workflow attempt", "Release ID", "agents.tar.gz digest", "install.sh digest",
)
NOTES_HEADER = f"Mirrored from {UPSTREAM}, branch claude-directory."


class MirrorError(Exception):
    pass


def require(condition, message):
    if not condition:
        raise MirrorError(message)


def version(tag):
    match = TAG.fullmatch(tag) if isinstance(tag, str) else None
    require(match, "expected a numeric vX.Y.Z release tag")
    return tuple(map(int, match.groups()))


def timestamp(value):
    require(isinstance(value, str) and value.endswith("Z"), "invalid GitHub timestamp")
    return datetime.fromisoformat(value[:-1] + "+00:00")


@dataclass(frozen=True)
class Source:
    tag: str
    commit: str
    branch: str
    run: str
    attempt: str
    release: str
    archive: str
    installer: str

    def __post_init__(self):
        version(self.tag)
        require(SHA256.fullmatch(self.commit) and SHA256.fullmatch(self.branch),
                "invalid upstream commit identity")
        require(all(NUMBER.fullmatch(number) for number in (self.run, self.attempt, self.release)),
                "invalid upstream workflow or release identity")
        require(DIGEST.fullmatch(self.archive) and DIGEST.fullmatch(self.installer),
                "invalid upstream release digests")

    @property
    def package_identity(self):
        return self.tag, self.commit, self.branch, self.release, self.archive, self.installer


@dataclass(frozen=True)
class Mirror:
    tag: str
    source: Source
    legacy: bool = False

    @property
    def title(self):
        display_name = "Agents" if self.legacy else PLUGIN_DISPLAY_NAME
        return f"Mirror {display_name} {self.tag}"

    @property
    def notes(self):
        lines = [f"{label}: {value}" for label, value in zip(SOURCE_LABELS, astuple(self.source))]
        if not self.legacy:
            lines.append(f"Plugin identity: {PLUGIN_NAME}")
        return "\n".join((NOTES_HEADER, "", *lines))

    @property
    def message(self):
        return f"{self.title}\n\n{self.notes}"

    @classmethod
    def from_commit(cls, tag, message):
        lines = message.splitlines()
        source_end = 4 + len(SOURCE_LABELS)
        legacy = len(lines) == source_end
        require((legacy and tag == FIRST_TAG) or len(lines) == source_end + 1,
                "unexpected mirror commit message")
        source = Source(*(line.partition(": ")[2] for line in lines[4:source_end]))
        mirror = cls(tag, source, legacy=legacy)
        require(message.rstrip("\n") == mirror.message, "mirror commit provenance drift")
        return mirror


class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


def github(path, *, missing=False, token=None):
    request = Request(f"https://api.github.com/{path}", headers={
        "Accept": "application/vnd.github+json",
        "User-Agent": "agents-crew-release-mirror",
        "Cache-Control": "no-cache",
    })
    if token:
        require(path.startswith(f"repos/{DESTINATION}/"), "unexpected authenticated API target")
        request.add_header("Authorization", f"Bearer {token}")
    try:
        with build_opener(NoRedirect()).open(request, timeout=30) as response:
            return json.load(response)
    except HTTPError as error:
        if missing and error.code == 404:
            return None
        raise MirrorError(f"GitHub API returned HTTP {error.code} for {path}") from error
    except URLError as error:
        raise MirrorError(f"GitHub API request failed for {path}: {error.reason}") from error


def upstream(api):
    root = f"repos/{UPSTREAM}"
    release = api(f"{root}/releases/latest")
    tag = release["tag_name"]
    version(tag)
    require(release["draft"] is False and release["prerelease"] is False
            and release["immutable"] is True and release["author"]["login"] == BOT,
            "upstream release must be stable, immutable, and published by GitHub Actions")
    published_at = timestamp(release["published_at"])
    assets = {asset["name"]: asset for asset in release["assets"]}
    require(len(release["assets"]) == len(ASSETS) and set(assets) == set(ASSETS),
            "unexpected upstream release assets")
    for asset in assets.values():
        require(asset["state"] == "uploaded" and asset["size"] > 0
                and DIGEST.fullmatch(asset["digest"] or ""), "missing verified asset digest")

    tag_ref = api(f"{root}/git/ref/tags/{tag}")["object"]
    commit = tag_ref["sha"]
    require(tag_ref["type"] == "commit" and SHA256.fullmatch(commit),
            "upstream release tag must be lightweight and point to a SHA-256 commit")

    query = "?event=workflow_dispatch&branch=main&per_page=1"
    runs = api(f"{root}/actions/workflows/release.yml/runs{query}")["workflow_runs"]
    require(len(runs) == 1, "latest upstream release workflow run unavailable")
    run = runs[0]
    require(run["path"] == ".github/workflows/release.yml" and run["head_branch"] == "main"
            and run["event"] == "workflow_dispatch" and run["head_sha"] == commit
            and run["status"] == "completed" and run["conclusion"] == "success",
            "latest upstream release run did not complete successfully for the release tag")
    run_id, attempt = str(run["id"]), str(run["run_attempt"])
    require(NUMBER.fullmatch(run_id) and NUMBER.fullmatch(attempt), "invalid upstream run identity")
    result = api(f"{root}/actions/runs/{run_id}/attempts/{attempt}/jobs?per_page=100")
    required = {job["name"]: job for job in result["jobs"] if job["name"] in RELEASE_JOBS}
    require(result["total_count"] == len(result["jobs"])
            and len(result["jobs"]) == len({job["name"] for job in result["jobs"]})
            and set(required) == RELEASE_JOBS
            and all(job["status"] == "completed" and job["conclusion"] == "success"
                    for job in required.values()), "required upstream release jobs did not all pass")

    ref = api(f"{root}/git/ref/heads/claude-directory")["object"]
    branch = ref["sha"]
    require(ref["type"] == "commit" and SHA256.fullmatch(branch), "invalid upstream Claude branch tip")
    staged = api(f"{root}/commits/{branch}")
    expected = f"Stage Agents {tag} for claude-directory\n\nReleased source at {commit}"
    require(staged["sha"] == branch and (staged["author"] or {}).get("login") == BOT
            and (staged["committer"] or {}).get("login") == BOT
            and staged["commit"]["message"].rstrip("\n") == expected,
            "upstream Claude branch does not have the expected release provenance")
    stage_date = timestamp(staged["commit"]["committer"]["date"])
    job = required["directory-plugins"]
    # A successful rerun can retain the same branch commit if the directory tree is unchanged.
    require(published_at <= stage_date <= timestamp(job["completed_at"]),
            "upstream Claude branch commit falls outside the verified release publication window")
    return Source(tag, commit, branch, run_id, attempt, str(release["id"]),
                  *(assets[name]["digest"] for name in ASSETS))


def environment(token=None):
    result = {key: value for key, value in os.environ.items()
              if not key.startswith(("GIT_", "GH_", "GITHUB_"))}
    result.update(GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL=os.devnull, GIT_TERMINAL_PROMPT="0")
    if token:
        result.update(GH_TOKEN=token, GH_PROMPT_DISABLED="1")
    return result


def command(args, *, token=None, data=None):
    result = subprocess.run(args, input=data, stdin=subprocess.DEVNULL if data is None else None,
                            capture_output=True, timeout=120, env=environment(token))
    if result.returncode:
        # Never report credential-helper output.
        detail = "" if token else f": {result.stderr.decode(errors='replace').strip()}"
        raise MirrorError(f"{args[0]} exited {result.returncode}{detail}")
    return result.stdout


class Git:
    def __init__(self, path):
        self.path = path
        self.path.mkdir(parents=True, exist_ok=True)

    def run(self, *args, data=None, token=None):
        options = [
            "-c", f"core.hooksPath={os.devnull}", "-c", "http.followRedirects=false",
            "-c", f"user.name={BOT}", "-c", f"user.email={EMAIL}", "-c", "credential.helper=",
        ]
        if token:
            options.extend(("-c", "credential.helper=!gh auth git-credential"))
        return command(["git", "-C", self.path, *options, *args], token=token, data=data)

    def value(self, *args, data=None):
        return self.run(*args, data=data).decode().strip()


def read_tree(git, revision):
    raw = git.run("ls-tree", "-rltz", "--full-tree", revision)
    entries = {}
    dirs = set()
    size = 0
    for item in raw.split(b"\0")[:-1]:
        metadata, path_bytes = item.split(b"\t", 1)
        path = path_bytes.decode("ascii")
        mode, kind, oid, length = metadata.decode("ascii").split()
        require(len(path) <= 160 and path not in dirs and path not in entries,
                "unexpected or duplicate Claude package path")
        if mode == "040000" and kind == "tree":
            dirs.add(path)
            continue
        require(mode == "100644" and kind == "blob", "Claude package contains a non-regular file")
        require(path in ROOT_FILES or AGENT.fullmatch(path) or SKILL.fullmatch(path),
                f"unexpected Claude package file {path!r}")
        length = int(length)
        size += length
        require(0 < length <= MAX_BLOB_BYTES and size <= MAX_TREE_BYTES and len(entries) < MAX_FILES,
                "Claude package exceeds file or byte limits")
        entries[path] = oid

    expected_dirs = {str(parent) for path in entries for parent in Path(path).parents
                     if str(parent) != "."}
    require(expected_dirs == dirs and ROOT_FILES <= entries.keys(),
            "Claude package is missing required files or contains an unexpected directory")
    skills = {SKILL.fullmatch(path)[1] for path in entries if SKILL.fullmatch(path)}
    require(skills and any(AGENT.fullmatch(path) for path in entries)
            and all(f"skills/{skill}/SKILL.md" in entries for skill in skills),
            "Claude package must include agents and each skill must have a SKILL.md")
    return {path: git.run("cat-file", "blob", oid) for path, oid in entries.items()}


def load_source(git, source):
    git.run("init", "--bare", "--object-format=sha256", "-q")
    git.run("-c", "fetch.fsckObjects=true", "fetch", "--quiet", "--no-tags", "--depth=1",
            "--no-recurse-submodules", f"https://github.com/{UPSTREAM}.git", BRANCH_REF)
    require(git.value("rev-parse", "FETCH_HEAD") == source.branch,
            "upstream Claude branch changed while it was fetched")
    return read_tree(git, source.branch)


def unique_fields(pairs):
    fields = dict(pairs)
    require(len(fields) == len(pairs), "duplicate fields in the plugin manifest")
    return fields


def build_package(package, target):
    content = package[MANIFEST]
    data = json.loads(content, object_pairs_hook=unique_fields)
    before = target.source.tag[1:]
    require(isinstance(data, dict) and data.get("name") == "agents" and data.get("version") == before,
            "Claude plugin manifest does not match the expected plugin and version")
    updates = {"version": target.tag[1:]}
    if not target.legacy:
        require(data.get("displayName") == "Agents", "unexpected upstream plugin display name")
        updates.update(name=PLUGIN_NAME, displayName=PLUGIN_DISPLAY_NAME)

    for field, value in updates.items():
        key = rb'("' + field.encode() + rb'"\s*:\s*")' + re.escape(data[field].encode()) + rb'(")'
        content, count = re.subn(key, lambda match: match[1] + value.encode() + match[2], content)
        require(count == 1, f"Claude manifest {field} field is ambiguous")
    reread = json.loads(content, object_pairs_hook=unique_fields)
    require(reread == {**data, **updates}, "could not isolate the Claude manifest fields")
    packed = {**package, MANIFEST: content}
    if target.legacy:
        return packed

    namespace = PLUGIN_NAME.encode() + b":"
    for path, original in package.items():
        if path.endswith(".md"):
            packed[path] = LEGACY_NAMESPACE.sub(namespace, original)
    if packed["README.md"].startswith(b"# Agents\n"):
        packed["README.md"] = packed["README.md"].replace(
            b"# Agents\n", b"# " + PLUGIN_DISPLAY_NAME.encode() + b"\n", 1,
        )
    return packed


def write_tree(git, package):
    git.run("read-tree", "--empty")
    entries = []
    for path, content in package.items():
        oid = git.run("hash-object", "-w", "--stdin", data=content).strip()
        entries.append(b"100644 " + oid + b"\t" + path.encode() + b"\0")
    git.run("update-index", "-z", "--index-info", data=b"".join(entries))
    return git.value("write-tree")


def next_mirror(source, previous, published):
    if previous is None:
        require(not published, "unexpected mirror release before the package branch exists")
        return Mirror(FIRST_TAG, source), "push"
    current_upstream = version(source.tag)
    prior_upstream = version(previous.source.tag)
    require(current_upstream >= prior_upstream, "upstream release version went backwards")
    if current_upstream == prior_upstream:
        require(source.package_identity == previous.source.package_identity,
                "upstream provenance changed for the same version")
        if previous.legacy and published:
            return Mirror("v1.0.1", source), "push"
        return previous, "done" if published else "release"
    require(published, "previous mirror tag still needs publication and upstream has moved forward")
    require(not previous.legacy, "upstream moved forward before the legacy plugin migration completed")
    major, minor, patch = version(previous.tag)
    return Mirror(f"v{major}.{minor}.{patch + 1}", source), "push"


class Destination:
    def __init__(self, git, token):
        self.git = git
        self.token = token
        self.url = f"https://github.com/{DESTINATION}.git"
        self.git.run("init", "--bare", "--object-format=sha1", "-q")

    def release(self, suffix):
        return github(f"repos/{DESTINATION}/releases/{suffix}", token=self.token, missing=True)

    def state(self):
        refs = {}
        for line in self.git.value("ls-remote", "--refs", self.url, BRANCH_REF, "refs/tags/*").splitlines():
            oid, ref = line.split("\t")
            require(SHA1.fullmatch(oid) and ref not in refs, "unexpected mirror ref identity")
            refs[ref] = oid
        tip = refs.pop(BRANCH_REF, None)
        latest = self.release("latest")
        if tip is None:
            require(not refs and latest is None, "unexpected mirror refs or release without package branch")
            return None, None, False

        last = len(refs) - 1
        tag = f"v1.0.{last}"
        require(last >= 0 and refs.keys() == {f"refs/tags/v1.0.{n}" for n in range(last + 1)}
                and refs[f"refs/tags/{tag}"] == tip, "mirror branch and version tags have drifted")
        self.git.run("fetch", "--quiet", "--no-tags", "--depth=1", "--no-recurse-submodules",
                     self.url, BRANCH_REF)
        require(self.git.value("rev-parse", "FETCH_HEAD") == tip,
                "mirror package branch changed while it was fetched")
        raw = self.git.run("cat-file", "commit", tip).decode()
        headers, message = raw.split("\n\n", 1)
        expected_parents = [] if last == 0 else [f"parent {refs[f'refs/tags/v1.0.{last - 1}']}"]
        require([line for line in headers.splitlines() if line.startswith("parent ")] == expected_parents,
                "mirror package ancestry differs from the preceding tag")
        mirror = Mirror.from_commit(tag, message)
        release = self.release(f"tags/{tag}")
        if release is None:
            latest_tag = None if latest is None else latest.get("tag_name")
            require(latest_tag == (None if last == 0 else f"v1.0.{last - 1}"),
                    "mirror latest release differs from the preceding tag")
        else:
            require(release["tag_name"] == tag and release["name"] == mirror.title
                    and release["body"] == mirror.notes and release["draft"] is False
                    and release["prerelease"] is False and release["author"]["login"] == BOT
                    and release["published_at"] and latest is not None
                    and latest["id"] == release["id"],
                    "mirror release or latest release has drifted from its package tag")
        return mirror, tip, release is not None

    def check_tree(self, tip, expected):
        require(read_tree(self.git, tip) == expected, "mirror package contents have drifted")

    def push(self, mirror, parent, package):
        tree = write_tree(self.git, package)
        parents = ("-p", parent) if parent else ()
        tip = self.git.value("commit-tree", tree, *parents, "-m", mirror.message)
        tag_ref = f"refs/tags/{mirror.tag}"
        # Compare both remote refs to the observed state, including absence of the new tag.
        self.git.run("push", "--atomic", f"--force-with-lease={BRANCH_REF}:{parent or ''}",
                     f"--force-with-lease={tag_ref}:", self.url,
                     f"{tip}:{BRANCH_REF}", f"{tip}:{tag_ref}", token=self.token)
        return tip

    def publish(self, mirror):
        command(["gh", "release", "create", mirror.tag, "--repo", DESTINATION, "--verify-tag",
                 "--latest", "--title", mirror.title, "--notes", mirror.notes], token=self.token)


def sync(read_upstream, load_package, destination):
    source = read_upstream()
    previous, tip, published = destination.state()
    target, action = next_mirror(source, previous, published)
    package = load_package(source)
    packed = build_package(package, target)

    if action != "push":
        destination.check_tree(tip, packed)
    elif previous is not None and previous.legacy:
        destination.check_tree(tip, build_package(package, previous))
    if action == "done":
        print(f"{target.tag} already mirrors upstream {source.tag}.")
        return

    require(read_upstream().package_identity == source.package_identity,
            "upstream release evidence changed before mirror publication")
    if action == "push":
        tip = destination.push(target, tip, packed)
        require(read_upstream().package_identity == source.package_identity,
                "upstream release evidence changed after mirroring the refs")
    require(destination.state() == (target, tip, False),
            "mirror branch, tag, or release changed before GitHub Release publication")
    destination.publish(target)
    require(destination.state() == (target, tip, True), "could not confirm publication of mirror release")
    print(f"Published mirror {target.tag} for upstream {source.tag}.")


def main():
    try:
        require(os.environ.get("GITHUB_ACTIONS") == "true"
                and os.environ.get("GITHUB_REPOSITORY") == DESTINATION
                and os.environ.get("GITHUB_REF") == "refs/heads/main"
                and os.environ.get("GITHUB_EVENT_NAME") in {"schedule", "workflow_dispatch"},
                "mirroring is available only on main in the destination repository workflow")
        token = os.environ.get("GH_TOKEN")
        require(token, "destination GitHub token unavailable")
        with tempfile.TemporaryDirectory(prefix="agents-crew-mirror-") as temp:
            source = Git(Path(temp) / "source.git")
            dest = Destination(Git(Path(temp) / "destination.git"), token)
            sync(lambda: upstream(github), lambda proof: load_source(source, proof), dest)
    except (MirrorError, KeyError, TypeError, ValueError, OSError, subprocess.TimeoutExpired) as error:
        print(f"Release mirror stopped: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
