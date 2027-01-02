# FIX-O2-01 · Verify the storage home before claiming deletion

[Story index](README.md#f03) · [Finding O2](../findings.md#o2) · [F03 design](../../changes/guard-office-recording-ownership/design.md) · [Tasks 1.1–1.2](../../changes/guard-office-recording-ownership/tasks.md#1-fix-o2-01-verify-the-storage-home-before-claiming-deletion)

**P1** · Hold integrated Mac delivery · Critical review · Proposed lead coder_pro

## Outcome

The service must prove that the selected directory is the account recording location before deletion, cleanup retry or a confirmed Off result.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-O2-02](FIX-O2-02.md), [FIX-O1-01](FIX-O1-01.md).
- Earliest stage — 1.

## Work boundary

Inject account home lookup for tests and compare directory identities before the empty-root shortcut. Handle an unavailable lookup without retargeting either the recording store or scheduled job.

**Affected paths at review time**

- [visualizer/internal/office/service.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/service.go)
- [visualizer/internal/office/install.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/install.go)
- [visualizer/internal/office/lifecycle.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/lifecycle.go)
- [visualizer/internal/office/status.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/status.go)
- [visualizer/internal/office/install_test.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/install_test.go)

## Acceptance criteria

[OpenSpec requirement](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#requirement-fix-o2-01-verify-the-storage-home-before-claiming-deletion) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Different home](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o2-01-different-home) | the account has a recording and job in A and the process uses a different empty home B | status and deletion cannot claim confirmed Off, both roots and the job remain unchanged and the operator receives home-mismatch guidance |
| [Equivalent spelling](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o2-01-equivalent-spelling) | the selected path and the trusted account path denote the same allowed directory under different spellings | the identity check recognizes the same physical home without weakening path checks and explicit deletion can complete |
| [Account lookup unavailable](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o2-01-account-lookup-unavailable) | the account directory cannot be identified | the service gives an unconfirmed result without creating a replacement profile or silently choosing another path |

## Evidence to retain

Save a service result and both directory inventories using two distinct synthetic homes and a fake scheduler for each client.
