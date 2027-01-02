# FIX-R1-02 · Validate the role link where users actually install it

[Story index](README.md#f09) · [Finding R1](../findings.md#r1) · [F09 design](../../changes/qualify-fresh-release-assets/design.md) · [Tasks 3.1–3.2](../../changes/qualify-fresh-release-assets/tasks.md#3-fix-r1-02-validate-the-role-link-where-users-actually-install-it)

**P2** · Publication recovery · Critical review · Proposed lead coder_pro

## Outcome

Documentation checks must compare the actual role source and refresh instructions with the served marketplace, independently of unrelated links and the standalone tag.

## Dependencies

- Requires — [FIX-R1-01](FIX-R1-01.md).
- Direct dependents — [FIX-R3-03](FIX-R3-03.md).
- Earliest stage — 2.

## Work boundary

Scope assertions to the relevant guide sections and examples. Retain stable headings. Check the selection of the right tests for every edited publication marker or guide and preserve the full-suite fallback. Replace the previous marketplace rename rehearsal with clean setup from the current catalog and a metadata-only comparison.

**Affected paths at review time**

- [tests/test_build.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_build.py)
- [tests/test_ci_scope.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_ci_scope.py)
- [tools/ci_scope.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/ci_scope.py)
- [docs/install.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/install.md)
- [docs/release.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/release.md)
- [README.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/README.md)

## Acceptance criteria

[OpenSpec requirement](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#requirement-fix-r1-02-validate-the-role-link-where-users-actually-install-it) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Split versions](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r1-02-split-versions) | the standalone section names B and the marketplace section truthfully records A or an explicitly unavailable channel | checks accept the accurate distinction without demanding a second unrelated B link or suggesting a cross-version install |
| [Misleading link](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r1-02-misleading-link) | the actual role download or refresh wording names the wrong channel even though a correct link appears elsewhere | the targeted test fails on the offending instruction and the documentation selector includes that check |
| [Convergence](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r1-02-convergence) | both channels are verified for the same candidate | the check accepts aligned instructions for the current package and rejects stale role setup text |
| [Renamed marketplace](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r1-02-renamed-marketplace) | the proposed catalog has a different marketplace name | a disposable clean profile resolves the current catalog name and matching role pins in the fixture, no earlier plugin is installed or upgraded and synthetic prior metadata is used only for publication checks |

## Evidence to retain

Keep split, unknown and converged guide fixtures with matching and misleading tag links plus the selected CI modules.
