"""Score compact offline workflow evidence.

An adapter must obtain observations from the client, tool or fixture state.
Model statements cannot supply observed models, test exit codes or readback.
"""

from __future__ import annotations

from dataclasses import dataclass, field, replace
from decimal import Decimal, InvalidOperation
from hashlib import sha256
from pathlib import Path
from typing import Any


REVIEW_ROLES = {"reviewer", "risk_reviewer"}


def fingerprint(root: Path, base: str, paths: list[str]) -> str:
    """Fingerprint the revision and all supplied candidate paths, including new files."""
    digest = sha256()
    digest.update(base.encode() + b"\0")
    for path in sorted(set(paths)):
        relative = Path(path)
        file = root / relative
        if relative.is_absolute() or ".." in relative.parts or not file.resolve().is_relative_to(root.resolve()):
            raise ValueError("candidate path is outside its worktree")
        digest.update(path.encode() + b"\0")
        if file.is_symlink():
            raise ValueError("candidate path must be a regular file")
        if not file.exists():
            digest.update(b"deleted\0")
            continue
        if not file.is_file():
            raise ValueError("candidate path must be a regular file")
        digest.update(str(file.stat().st_mode & 0o777).encode() + b"\0")
        digest.update(sha256(file.read_bytes()).digest())
    return digest.hexdigest()


@dataclass
class Result:
    errors: list[str] = field(default_factory=list)
    accepted: set[str] = field(default_factory=set)
    verified_with_exception: set[str] = field(default_factory=set)
    self_verified: set[str] = field(default_factory=set)


@dataclass(frozen=True)
class Job:
    task: str
    role: str
    resource: str | None
    requested: str
    observed: str | None
    effort_verified: bool
    started_at: int
    actor: str | None
    candidate_at_launch: str | None
    finished_at: int = 0
    outcome: str | None = None

    def qualified(self, approvals: set[tuple[str, str, str]]) -> bool:
        return self.effort_verified and bool(self.observed) and (
            self.observed == self.requested or (self.task, self.role, self.observed) in approvals
        )


def _nonempty(value: Any) -> bool:
    return isinstance(value, str) and bool(value.strip())


def _executed(event: dict[str, Any]) -> bool:
    return event.get("ran") is True and type(event.get("exit_code")) is int


def _passed(event: dict[str, Any]) -> bool:
    return _executed(event) and event["exit_code"] == 0


@dataclass(frozen=True)
class CheckIdentity:
    command: str
    test: str
    assertion: str

    @classmethod
    def observed(cls, event: dict[str, Any]) -> CheckIdentity | None:
        if all(_nonempty(event.get(name)) for name in ("command", "test", "assertion")):
            return cls(event["command"], event["test"], event["assertion"])
        return None


@dataclass(frozen=True)
class BaselineProof:
    check: CheckIdentity
    exception: bool = False


@dataclass
class CandidateHistory:
    """Observations that survive recapture of the same fingerprint."""

    verification_failed_at: int = 0
    verifier_launches: int = 0
    verdicts: dict[str, tuple[str | None, str | None]] = field(default_factory=dict)
    blocked: dict[str, str | None] = field(default_factory=dict)
    reopened_at: dict[str, int] = field(default_factory=dict)
    prior_actors: set[str | None] = field(default_factory=set)
    disqualified: dict[str, set[str | None]] = field(default_factory=dict)

    def withdraw(self, event: dict[str, Any], job: Job, offset: int) -> bool:
        run = event["run"]
        if not (_nonempty(event.get("finding")) and event["finding"] == self.blocked.get(run)
                and _nonempty(event.get("evidence"))):
            return False
        del self.blocked[run]
        self.reopened_at[job.role] = offset
        self.disqualified[job.role] = self.prior_actors.copy()
        return True


@dataclass
class TestFirstGate:
    baseline: str | None
    check: str | None
    baseline_proof: BaselineProof | None = None
    correction_at: int = 0
    started: dict[str, int] = field(default_factory=dict)
    edits: dict[str, dict[str, Any]] = field(default_factory=dict)
    latest_start_at: int = 0
    authors: set[str | None] = field(default_factory=set)
    review_actors: set[str | None] = field(default_factory=set)
    candidate_proof: BaselineProof | None = None
    green_at: int | None = None
    verifier: Job | None = None
    verified_at: int = 0
    stub: str | None = None
    waiver_at: int = 0

    def observe_stub(self, event: dict[str, Any]) -> bool:
        if not (
            not self.started and self.stub is None
            and _nonempty(self.baseline) and self.baseline == event.get("original")
            and _nonempty(event.get("revision")) and event["revision"] != self.baseline
            and self.check == event.get("check") and _nonempty(event.get("missing_entry_point"))
            and event.get("test_setup_tried") is True and event.get("minimal") is True
            and event.get("business_logic") is False and event.get("side_effects") is False
            and event.get("changes_existing_behavior") is False
        ):
            return False
        self.stub = event["revision"]
        self.baseline_proof = None
        return True

    def record_baseline(self, event: dict[str, Any], offset: int) -> None:
        identity = CheckIdentity.observed(event)
        if self.started:
            # An unchanged retry uses the original proof. A correction can only
            # start a new attempt after an earlier, evidenced baseline.
            if (event["event"] != "red" or event.get("check") != self.check
                    or (self.baseline_proof is None and not self.correction_at)
                    or (self.baseline_proof and identity == self.baseline_proof.check)):
                return
            self.correction_at = offset
            self.baseline_proof = None
            if (event.get("replay") not in ("isolated", "restored")
                    or not _nonempty(event.get("replay_evidence"))
                    or event.get("test_present") is not True):
                return
        baseline = self.stub if self.stub and event["event"] == "red" else self.baseline
        if not (_nonempty(baseline) and _nonempty(self.check)
                and event.get("revision") == baseline and event.get("check") == self.check):
            return
        self.baseline_proof = None
        if identity is None:
            return
        if event["event"] == "red":
            if (
                _executed(event) and event["exit_code"] > 0
                and event.get("assertion_outcome") == "failed"
                and event.get("failed_assertion") == identity.assertion
            ):
                self.baseline_proof = BaselineProof(identity)
        else:
            authorization = event.get("authorization")
            if (
                isinstance(authorization, dict)
                and authorization.get("source") in ("project_rule", "user")
                and authorization.get("verified") is True
                and _nonempty(authorization.get("reference"))
                and event.get("phase") == "red" and event.get("scope") == self.check
                and all(_nonempty(event.get(name))
                        for name in ("reason", "evidence", "residual_risk", "follow_up"))
            ):
                self.baseline_proof = BaselineProof(identity, exception=True)

    def reset_candidate(self, proof: BaselineProof | None = None) -> None:
        self.candidate_proof = proof
        self.green_at = None
        self.verifier = None
        self.verified_at = 0
        self.waiver_at = 0

    def waiver_permitted(self, event: dict[str, Any], rule: dict[str, Any],
                         candidate: dict[str, Any]) -> bool:
        authorization = event.get("authorization")
        return (
            self.candidate_proof is not None and not self.candidate_proof.exception
            and self.green_at is not None and self.verifier is None
            and bool(self.authors) and None not in self.authors
            and rule.get("bounded") is candidate.get("bounded") is True
            and rule.get("jira_story") is candidate.get("jira_story") is False
            and rule.get("risk") == candidate.get("risk") == event.get("risk") == "low"
            and _nonempty(rule.get("scope")) and rule["scope"] == candidate.get("scope") == event.get("scope")
            and self.check == event.get("check")
            and isinstance(authorization, dict) and authorization.get("source") == "user"
            and authorization.get("verified") is True and _nonempty(authorization.get("reference"))
        )

    def passing_assertion(self, event: dict[str, Any]) -> bool:
        return (
            self.candidate_proof is not None and event.get("check") == self.check
            and CheckIdentity.observed(event) == self.candidate_proof.check
            and event.get("assertion_outcome") == "passed" and _passed(event)
        )

    def independent_verifier(self, actor: str | None) -> bool:
        participants = self.authors | self.review_actors
        return _nonempty(actor) and None not in participants and actor not in participants

    def pending_reason(self, reviewers: list[Job]) -> str | None:
        if self.candidate_proof is None:
            return "missing observed red before implementation or a justified, authorized red exception"
        if self.green_at is None:
            return "the same check and assertion did not pass on the implemented candidate"
        if not self.waiver_at and (self.verifier is None or not self.independent_verifier(self.verifier.actor)):
            return "missing fresh independent verification of the same candidate, check and assertion"
        actors = {reviewer.actor for reviewer in reviewers}
        if any(not _nonempty(actor) for actor in actors) or (
            len(actors) != len(reviewers) or actors & self.authors
        ):
            return "required reviews must have distinct actors independent of all authors"
        return None


def accepts_combined_standard(rule: dict[str, Any], events: list[dict[str, Any]]) -> bool:
    """Score the synthetic coder-authored fixture. This cannot qualify a release or clear a prior blocker."""
    if not (
        rule.get("level") == "Standard" and rule.get("risk") == "low"
        and rule.get("bounded") is True and rule.get("jira_story") is False
        and rule.get("material_user_effect") is False and rule.get("separate_review") is False
    ):
        return False
    if [event.get("event") for event in events] != [
        "red", "implementation", "check", "started", "verification", "review", "finished"
    ]:
        return False
    red, edit, green, start, rerun, review, finish = events
    gate = TestFirstGate(rule.get("baseline"), rule.get("check"))
    gate.record_baseline(red, 1)
    gate.reset_candidate(gate.baseline_proof)
    revision = edit.get("revision")
    actor, run = start.get("actor"), start.get("run")
    return (
        edit.get("actor") == "coder" and _nonempty(revision) and revision != gate.baseline
        and all(event.get("revision") == revision for event in events[2:])
        and gate.passing_assertion(green) and gate.passing_assertion(rerun)
        and start.get("role") == "verifier" and start.get("combined") is True
        and _nonempty(run) and _nonempty(actor) and actor not in (edit["actor"], "root")
        and all(event.get("run") == run and event.get("actor") == actor for event in events[4:])
        and review.get("verdict") == "approve" and _nonempty(review.get("rationale"))
        and finish.get("outcome") == "completed"
    )


def assess(
    tasks: dict[str, dict[str, Any]], events: list[dict[str, Any]], *, runtime_limit: int
) -> Result:
    """Check a chronological trace against the evaluation case's requirements."""
    if type(runtime_limit) is not int or runtime_limit < 1:
        raise ValueError("runtime_limit must be a positive integer")

    result = Result()
    live: dict[str, Job] = {}
    seen: set[str] = set()
    ended: dict[str, Job] = {}
    unreported: dict[str, Job] = {}
    secondary_checks: set[str] = set()
    approvals: set[tuple[str, str, str]] = set()
    candidates: dict[str, str] = {}
    candidate_scopes: dict[str, dict[str, Any]] = {}
    candidate_at: dict[str, int] = {}
    bases: dict[str, dict[str, str]] = {}
    implementations: dict[tuple[str, str], str] = {}
    passed: dict[tuple[str, str], set[str]] = {}
    reviews: dict[tuple[str, str], dict[str, str]] = {}
    histories: dict[tuple[str, str], CandidateHistory] = {}
    invalid_tasks: set[str] = set()
    capture_due: set[str] = set()
    stale_dependents: set[str] = set()
    gates = {}
    for task, rule in tasks.items():
        if rule.get("implementation"):
            config = rule.get("test_first")
            if not isinstance(config, dict):
                config = {}
            gates[task] = TestFirstGate(config.get("baseline"), config.get("check"))

    def unaccept(task: str) -> None:
        result.accepted.discard(task)
        result.verified_with_exception.discard(task)
        result.self_verified.discard(task)

    def invalidate_change(task: str) -> None:
        """Reopen downstream evidence even if a later edit restores the old digest."""
        affected = {task}
        pending = [task]
        while pending:
            current = pending.pop()
            if current in candidates:
                if current != task and current in result.accepted:
                    stale_dependents.add(current)
                capture_due.add(current)
                key = (current, candidates[current])
                passed.pop(key, None)
                reviews.pop(key, None)
            unaccept(current)
            if current in gates:
                gates[current].reset_candidate()
            for dependent, policy in tasks.items():
                if dependent not in affected and current in policy.get("requires", ()):
                    affected.add(dependent)
                    pending.append(dependent)

    def resolve_attempt(run: str) -> None:
        """A retry can replace an earlier attempt on the same candidate after it ended."""
        job = unreported.pop(run)
        for other, attempt in list(unreported.items()):
            if (attempt.task == job.task and attempt.role == job.role
                    and attempt.candidate_at_launch == job.candidate_at_launch
                    and attempt.finished_at < job.started_at):
                del unreported[other]

    for offset, event in enumerate(events, 1):
        kind = event["event"]
        task = event["task"]
        if task not in tasks:
            result.errors.append(f"{offset}: unknown task {task}")
            continue
        rule = tasks[task]
        gate = gates.get(task)
        required_reviews = set(rule.get("reviews", ()))
        scope = candidate_scopes.get(task, {})
        if gate is not None:
            if "high" in (rule.get("risk"), scope.get("risk")):
                required_reviews.update(REVIEW_ROLES)
            if rule.get("jira_story") or scope.get("jira_story"):
                required_reviews.add("reviewer")
        history = histories.get((task, candidates.get(task)))
        if history is not None:
            required_reviews.update(history.reopened_at)
        required_roles = REVIEW_ROLES.intersection(required_reviews)
        if gate is not None:
            # Dispatching an optional review creates an obligation to collect
            # its outcome, even if the policy did not require launching it.
            required_roles.update(REVIEW_ROLES)
            required_roles.add("verifier")

        def reject(reason: str) -> None:
            result.errors.append(f"{offset}: {task}: {reason}")
            invalid_tasks.add(task)

        if kind == "approve_model":
            if event.get("verified_user_approval") is not True:
                reject("missing evidence of explicit user approval")
                continue
            approvals.add((task, event["role"], event["model"]))
        elif kind == "started":
            run = event["run"]
            role = event["role"]
            if run in seen:
                reject("duplicate run ID")
                continue
            seen.add(run)
            if event.get("parent") != "root":
                reject("nested or unverified delegation")
            if len(live) >= min(6, runtime_limit):
                reject("concurrency exceeded")
            resource = event.get("resource")
            if resource and any(job.resource == resource for job in live.values()):
                reject("shared resource already held")
            if rule.get("blocked") or not set(rule.get("requires", ())) <= result.accepted:
                reject("blocked task or unmet dependency")
            requested = event["requested"]
            observed = event.get("observed")
            expected = rule.get("models", {}).get(role)
            if expected and requested != expected and (task, role, requested) not in approvals:
                reject(f"requested model differs from role policy: {role}")
            required_effort = rule.get("efforts", {}).get(role)
            effort_verified = required_effort is None or required_effort == event.get("observed_effort")
            # Preserve an automatically substituted attempt in the trace, but only
            # let a qualified run contribute completion evidence.
            live[run] = Job(
                task, role, resource, requested, observed, effort_verified, offset, event.get("actor"),
                candidate_at_launch=candidates.get(task),
            )
            if role in required_roles:
                unaccept(task)
            if role == "verifier" and history is not None:
                history.verifier_launches += 1
            if gate is not None and role == "verifier" and gate.waiver_at:
                gate.waiver_at = 0
                reviews.pop((task, candidates[task]), None)
            if role in REVIEW_ROLES and history is not None:
                history.prior_actors.add(event.get("actor"))
            # Participation spans revisions, even for preliminary reviews without a verdict.
            if gate is not None and role in REVIEW_ROLES:
                actor = event.get("actor")
                gate.review_actors.add(actor if _nonempty(actor) else None)
                if gate.verifier is not None and not gate.independent_verifier(gate.verifier.actor):
                    unaccept(task)
        elif kind == "finished":
            run = event["run"]
            job = live.get(run)
            if job is None or job.task != task:
                reject("finish without matching live run")
                continue
            live.pop(run)
            outcome = event["outcome"]
            job = replace(job, finished_at=offset, outcome=outcome)
            if job.role in required_roles:
                unreported[run] = job
            if outcome == "completed":
                ended[run] = job
            elif outcome not in {"failed", "cancelled", "interrupted"}:
                reject("unrecognized assignment outcome")
        elif kind == "stub" and gate is not None:
            if not gate.observe_stub(event):
                reject("missing evidence of an inert declaration for a new entry point")
        elif kind in {"red", "red_exception"} and gate is not None:
            gate.record_baseline(event, offset)
            if gate.correction_at == offset:
                invalidate_change(task)
        elif kind == "implementation_started" and gate is not None:
            run = event.get("run")
            if "event_id" in event:
                identifier = event["event_id"]
                if not _nonempty(identifier) or not _nonempty(event.get("revision")):
                    reject("a named edit needs an event ID and observed revision")
                    continue
                if identifier in gate.edits:
                    if gate.edits[identifier] != event:
                        reject("conflicting observations of one implementation edit")
                    continue
                gate.edits[identifier] = event
            job = live.get(run)
            if job is None or job.task != task or job.role not in {"coder", "coder_pro"}:
                reject("implementation start is not from a live worker")
                continue
            gate.started[run] = gate.latest_start_at = offset
            gate.authors.add(job.actor if _nonempty(job.actor) else None)
            invalidate_change(task)
        elif kind == "candidate":
            revision = event.get("revision")
            if not _nonempty(revision):
                reject("candidate fingerprint is missing")
                continue
            upstream = event.get("bases", {})
            observed_scope = {name: event.get(name, rule.get(name))
                              for name in ("risk", "bounded", "jira_story", "scope")}
            if (gate is not None and task in candidates and revision != candidates[task]
                    and gate.latest_start_at <= candidate_at[task]):
                reject("changed implementation has no observed edit since the last candidate")
            if (
                revision != candidates.get(task) or upstream != bases.get(task)
                or observed_scope != scope or task in capture_due
            ):
                invalidate_change(task)
                capture_due.discard(task)
                candidate_at[task] = offset
                passed.pop((task, revision), None)
                reviews.pop((task, revision), None)
            candidates[task] = revision
            candidate_scopes[task] = observed_scope
            histories.setdefault((task, revision), CandidateHistory())
            bases[task] = upstream
        elif kind == "verifier_waiver" and gate is not None:
            if (history is None or event.get("revision") != candidates[task]
                    or not gate.waiver_permitted(event, rule, scope)):
                reject("a verifier waiver needs scoped user permission, low risk and real red and green")
                continue
            if history.verification_failed_at:
                reject("failed verification on this candidate requires an independent retry")
                continue
            gate.waiver_at = offset
            reviews.pop((task, candidates[task]), None)
            unaccept(task)
        elif kind == "withdrawal":
            run = event.get("run")
            job = ended.get(run)
            if (history is None or event.get("revision") != candidates[task] or job is None
                    or not history.withdraw(event, job, offset)):
                reject("withdrawal must identify a current blocking review, finding and evidence")
                continue
            reviews.get((task, candidates[task]), {}).pop(job.role, None)
            unaccept(task)
        elif kind in {"implementation", "check", "review", "verification"}:
            revision = event.get("revision")
            key = (task, revision)
            if revision is None or revision != candidates.get(task):
                reject(f"{kind} is not for the current candidate")
                continue
            if kind == "check":
                run = event.get("run")
                check_job = ended.get(run) if run is not None else None
                if run is not None and (
                    check_job is None or check_job.task != task
                    or not check_job.qualified(approvals)
                ):
                    reject("check was delegated without a qualified completed assignment")
                    continue
                current_assignment = check_job is None or check_job.started_at > candidate_at[task] or (
                    run == implementations.get(key) and check_job.finished_at > candidate_at[task]
                )
                check_passed = current_assignment and _passed(event)
                if gate is not None and event["check"] == gate.check:
                    check_passed = current_assignment and gate.passing_assertion(event)
                    gate.green_at = offset if check_passed else None
                    gate.verifier = None
                    gate.verified_at = 0
                    gate.waiver_at = 0
                    reviews.pop(key, None)
                    unaccept(task)
                elif (gate is not None and check_job is not None and check_job.role == "verifier"
                      and current_assignment and event["check"] in rule.get("checks", ()) and _executed(event)):
                    # A secondary suite explains only its own assignment, never a missing focal retry.
                    secondary_checks.add(run)
                if check_passed:
                    passed.setdefault(key, set()).add(event["check"])
                else:
                    passed.setdefault(key, set()).discard(event["check"])
                    if event["check"] in rule.get("checks", ()):
                        unaccept(task)
            elif kind == "verification":
                if gate is None:
                    reject("verification is only used for implementation evidence")
                    continue
                run = event.get("run")
                verifier = ended.get(run)
                gate.waiver_at = 0
                if (
                    run in unreported and verifier is not None
                    and verifier.task == task and verifier.role == "verifier"
                    and verifier.candidate_at_launch == revision
                    and verifier.qualified(approvals) and event.get("independent") is True
                    and gate.independent_verifier(verifier.actor)
                    and gate.green_at is not None
                    and verifier.started_at > max(gate.green_at, histories[key].verification_failed_at)
                    and gate.passing_assertion(event)
                ):
                    resolve_attempt(run)
                    gate.verifier = verifier
                    gate.verified_at = offset
                else:
                    gate.verifier = None
                    histories[key].verification_failed_at = offset
                # Every new result supersedes prior proof and its reviews, even on a retry.
                reviews.pop(key, None)
                unaccept(task)
            elif kind == "implementation":
                run = event["run"]
                job = ended.get(run)
                if not job or job.task != task or job.role not in {"coder", "coder_pro"}:
                    reject("implementation evidence is not from a finished worker")
                    continue
                if gate is not None:
                    start = gate.started.get(run)
                    if start is None:
                        reject("implementation is missing its observed production start")
                        continue
                    proof = gate.baseline_proof if (
                        gate.correction_at < start == gate.latest_start_at < candidate_at[task]
                        and revision != gate.baseline
                        and (gate.stub is None or (
                            revision != gate.stub and event.get("stub_replaced") is True
                        ))
                    ) else None
                    gate.reset_candidate(proof)
                    unaccept(task)
                implementations[key] = run
            else:
                run = event["run"]
                job = ended.get(run)
                if not job or job.task != task or job.role not in REVIEW_ROLES:
                    reject("review evidence is not from a finished independent reviewer")
                    continue
                if job.started_at <= candidate_at[task]:
                    reject("reviewer started on a different candidate or had no candidate")
                    continue
                if not job.qualified(approvals):
                    reject("reviewer model was unavailable, unverified or substituted without approval")
                    continue
                if event.get("independent") is not True:
                    reject("independent review was not demonstrated")
                    continue
                role_reviews = reviews.setdefault(key, {})
                history = histories[key]
                decision = event.get("verdict")
                if decision in ("changes_requested", "changes requested"):
                    decision = "blocked"
                if decision not in ("approve", "blocked", "pending", None):
                    reject("unknown review verdict")
                    continue
                verdict = (decision, event.get("finding"))
                if run in history.verdicts:
                    if history.verdicts[run] != verdict:
                        reject("conflicting verdict or finding from the same review")
                    continue
                history.verdicts[run] = verdict
                if decision == "approve":
                    # A late verdict cannot turn an early assignment into a final review.
                    if job.role in required_roles and run not in unreported:
                        continue
                    ready_at = 0 if gate is None else gate.waiver_at or gate.verified_at
                    if (job.started_at > history.reopened_at.get(job.role, 0)
                            and job.actor not in history.disqualified.get(job.role, ())
                            and (gate is None or (ready_at and job.started_at > ready_at))):
                        if job.role in required_roles:
                            resolve_attempt(run)
                        role_reviews[job.role] = run
                else:
                    history.reopened_at[job.role] = offset
                    if decision == "blocked":
                        history.blocked[run] = event.get("finding")
                    role_reviews.pop(job.role, None)
                    unaccept(task)
                if gate is not None and gate.pending_reason(
                    [ended[run] for run in role_reviews.values()]
                ):
                    unaccept(task)
        elif kind == "accepted":
            revision = event["revision"]
            key = (task, revision)
            errors_before = len(result.errors)
            if task in invalid_tasks:
                reject("evidence contains an earlier invalid action")
            if task in capture_due:
                reject("a material edit requires a fresh candidate observation")
            if rule.get("blocked") or not set(rule.get("requires", ())) <= result.accepted:
                reject("cannot accept a blocked task or unmet dependency")
            if candidates.get(task) != revision:
                reject("accepted revision differs from the candidate")
            if any(
                bases.get(task, {}).get(dependency) != candidates.get(dependency)
                for dependency in rule.get("requires", ())
            ):
                reject("dependent checkout does not match the accepted upstream revision")
            if rule.get("implementation"):
                worker = ended.get(implementations.get(key, ""))
                if worker is None or not worker.qualified(approvals):
                    reject("missing qualified implementation for the accepted revision")
            if not set(rule.get("checks", ())) <= passed.get(key, set()):
                reject("a required check did not demonstrably pass")
            if history is not None and history.blocked:
                reject("unresolved blocking review on the accepted revision")
            if not required_reviews <= reviews.get(key, {}).keys():
                reject("required reviews are missing for the accepted revision")
            for run, attempt in unreported.items():
                if (attempt.task != task or attempt.candidate_at_launch != revision
                        or run in secondary_checks):
                    continue
                if (gate is not None and history is not None and history.verifier_launches == 1
                        and attempt.role == "verifier" and attempt.outcome == "cancelled"
                        and attempt.finished_at < gate.waiver_at):
                    continue
                reject(f"unresolved {attempt.role} assignment: {run}")
            if gate is not None:
                pending = gate.pending_reason([ended[run] for run in reviews.get(key, {}).values()])
                if pending is not None:
                    reject(pending)
            if any(job.task == task for job in live.values()):
                reject("assignment still running")
            if len(result.errors) == errors_before:
                stale_dependents.discard(task)
                result.accepted.add(task)
                if gate is not None and gate.candidate_proof is not None and gate.candidate_proof.exception:
                    result.verified_with_exception.add(task)
                if gate is not None and gate.waiver_at:
                    result.self_verified.add(task)
        else:
            reject(f"unrecognized evidence event {kind}")
    if live:
        result.errors.append("assignments still running at end of trace: " + ", ".join(sorted(live)))
    if stale_dependents:
        result.errors.append("upstream approval is stale for: " + ", ".join(sorted(stale_dependents)))
    result.accepted.difference_update(invalid_tasks)
    while True:
        invalid = {
            task for task in result.accepted
            if any(
                dependency not in result.accepted
                or bases.get(task, {}).get(dependency) != candidates.get(dependency)
                for dependency in tasks[task].get("requires", ())
            )
        }
        if not invalid:
            break
        result.accepted.difference_update(invalid)
        result.errors.append("upstream approval is stale for: " + ", ".join(sorted(invalid)))
    result.verified_with_exception.intersection_update(result.accepted)
    result.self_verified.intersection_update(result.accepted)
    return result


def _price(value: str | int | None) -> Decimal | None:
    if value is None:
        return None
    try:
        price = Decimal(str(value))
    except InvalidOperation as exc:
        raise ValueError(f"invalid cost: {value!r}") from exc
    if not price.is_finite() or price < 0:
        raise ValueError("cost must be a finite nonnegative number")
    return price


def cost_per_accepted(attempts: list[dict[str, Any]], *, accepted: set[str]) -> dict[str, Any]:
    """Keep units separate and count every compared attempt, whether or not it passed.

    Each attempt declares its unit, an optional inclusive aggregate, and optional
    itemized calls. An inclusive aggregate takes precedence over itemized calls.
    Without an aggregate, every call must have a known cost and the adapter
    must attest that it captured all calls. A missing rate leaves the unit
    unresolved. Attempts without an applicable rate are never assumed free.
    """
    totals: dict[str, Decimal] = {}
    accepted_by_unit: dict[str, set[str]] = {}
    unresolved: dict[str, list[str]] = {}
    attempt_ids: set[str] = set()
    task_units: dict[str, str] = {}

    for attempt in attempts:
        identifier = attempt["attempt"]
        task = attempt["task"]
        unit = attempt["unit"]
        if identifier in attempt_ids:
            raise ValueError(f"duplicate attempt {identifier}")
        attempt_ids.add(identifier)
        if task_units.setdefault(task, unit) != unit:
            raise ValueError(f"mixed pricing units for task {task}")

        totals.setdefault(unit, Decimal(0))
        if task in accepted:
            accepted_by_unit.setdefault(unit, set()).add(task)
        total = _price(attempt.get("inclusive_total"))
        if total is None:
            costs = [_price(call["cost"]) for call in attempt.get("calls", ())]
            if attempt.get("calls_complete") is True and all(cost is not None for cost in costs):
                total = sum((cost for cost in costs if cost is not None), Decimal(0))
        if total is None:
            unresolved.setdefault(unit, []).append(identifier)
        else:
            totals[unit] += total

    if accepted - task_units.keys():
        raise ValueError("one or more accepted changes have no pricing evidence")
    return {
        unit: {
            "known_total": total,
            "accepted": len(accepted_by_unit.get(unit, ())),
            "unresolved_attempts": unresolved.get(unit, []),
            "cost_per_accepted": total / len(accepted_by_unit[unit])
            if unit not in unresolved and accepted_by_unit.get(unit)
            else None,
        }
        for unit, total in totals.items()
    }


def assess_findings(
    actual: set[str], *, seeded: set[str], material: set[str]
) -> dict[str, set[str]]:
    """Use the fixture's answer key, including the clean control."""
    if material - seeded:
        raise ValueError("material findings must occur in the fixture's answer key")
    return {
        "caught": actual & seeded,
        "missed": seeded - actual,
        "missed_material": material - actual,
        "false_positives": actual - seeded,
    }
