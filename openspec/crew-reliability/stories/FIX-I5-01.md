# FIX-I5-01 · Report shared skill conflicts after committed recovery

[Story index](README.md#f02) · [Finding I5](../findings.md#i5) · [F02 design](../../changes/make-install-checks-consistent/design.md) · [Tasks 4.1–4.2](../../changes/make-install-checks-consistent/tasks.md#4-fix-i5-01-report-shared-skill-conflicts-after-committed-recovery)

**P2** · Shared client recovery · Critical review · Proposed lead coder_pro

## Outcome

Normal completion and recovery of a committed rollback must report the same affected readers and corrective choices without a second undo.

## Dependencies

- Requires — [FIX-I1-03](FIX-I1-03.md).
- Direct dependents — [FIX-M1-03](FIX-M1-03.md).
- Earliest stage — 4.

## Work boundary

Reuse the read-only notification with the recorded rollback targets, including when a later command differs. Preserve the committed-head retry guard and report an incomplete inspection separately from a failed undo.

**Affected paths at review time**

- [installer/install.sh.in](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)
- [tests/test_multi_client.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_multi_client.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#requirement-fix-i5-01-report-shared-skill-conflicts-after-committed-recovery) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Codex and Gemini share a skill](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i5-01-codex-and-gemini-share-a-skill) | one current build installs Codex, then Codex and Gemini together, and Codex undo stops after head publication | the retry reports Gemini’s affected folder and a corrective joint target list without undoing another transaction |
| [Cursor reads two folders](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i5-01-cursor-reads-two-folders) | a committed undo leaves Cursor reading different shared references across Codex and Claude folders and a different invocation finishes recovery | the diagnostic identifies each affected folder using the recorded targets before the new request proceeds |
| [No mismatch remains](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i5-01-no-mismatch-remains) | a committed retry restores compatible shared files | no spurious warning is printed and no committed file is written a second time |

## Evidence to retain

Compare messages, restored heads and remaining readers after normal completion, a handled signal and a hard stop.
