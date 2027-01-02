# FIX-R1-01 · Separate standalone and served marketplace versions

[Story index](README.md#f09) · [Finding R1](../findings.md#r1) · [F09 design](../../changes/qualify-fresh-release-assets/design.md) · [Tasks 2.1–2.2](../../changes/qualify-fresh-release-assets/tasks.md#2-fix-r1-01-separate-standalone-and-served-marketplace-versions)

**P2** · Publication recovery · Critical review · Proposed lead coder_pro

## Outcome

Release records must identify the verified standalone tag independently of the version actually served by the marketplace and the matching roles.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-R1-02](FIX-R1-02.md).
- Earliest stage — 1.

## Work boundary

Keep PUBLISHED_VERSION tied to verified standalone downloads. Identify each served directory and role source from trusted readback. Use an explicit unavailable state if the served version cannot be established. Preserve publication pins and rerun checks.

**Affected paths at review time**

- [PUBLISHED_VERSION](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/PUBLISHED_VERSION)
- [tools/release_context.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/release_context.py)
- [docs/release.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/release.md)
- [docs/install.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/install.md)
- [tests/test_release_workflows.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_workflows.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#requirement-fix-r1-01-separate-standalone-and-served-marketplace-versions) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Partial publication](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r1-01-partial-publication) | the standalone checks pass for tag B while a directory push fails and the marketplace still serves A | the standalone marker may advance to B, the marketplace stays identified as A with its own role reference and no mixed package is recommended |
| [Corrective release](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r1-01-corrective-release) | the next candidate is validated while the two channel identities differ | its predecessor check uses verified B metadata, leaves A and B immutable and refuses any drift of the recorded pins |
| [Channel catches up](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r1-01-channel-catches-up) | readback proves the marketplace now serves B | the plugin reference, matching role instructions and advertised availability advance together |

## Evidence to retain

Keep synthetic channel snapshots, tag and digest evidence and the resulting corrective release preflight inputs. Do not download or run an older package.
