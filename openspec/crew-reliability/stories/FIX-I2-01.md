# FIX-I2-01 · Seal each transaction before activation

[Story index](README.md#f01) · [Finding I2](../findings.md#i2) · [F01 design](../../changes/protect-install-transactions/design.md) · [Tasks 2.1–2.2](../../changes/protect-install-transactions/tasks.md#2-fix-i2-01-seal-each-transaction-before-activation)

**P1** · Hold standalone delivery · Critical review · Proposed lead coder_pro

## Outcome

Each new transaction must bind its build identity and target set to the full ordered operation inventory, backup identities and before and after heads before it can become pending.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-I2-02](FIX-I2-02.md), [FIX-I1-02](FIX-I1-02.md).
- Earliest stage — 1.

## Work boundary

Define the transaction summary and commit point. Record counts, ordered content digests, target membership and checkpoint kinds. Refuse unsupported build or format state without importing or discarding it. Replace historical upgrade fixtures with static unsupported-state samples and current-build ownership controls. Keep the protections for files the user owns.

**Affected paths at review time**

- [installer/install.sh.in](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#requirement-fix-i2-01-seal-each-transaction-before-activation) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Complete install](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i2-01-complete-install) | a fresh install has staged operations and backups for several targets | the summary covers all target rows and heads before the pending pointer appears and identifies exactly one candidate build |
| [No file changes](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i2-01-no-file-changes) | an unchanged target participates in a joint change or an authorized adoption requires no bytes to move | the record distinguishes that intentional checkpoint from lost operations and a true repeated no-op creates no new transaction |
| [Unknown state](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i2-01-unknown-state) | a destination contains an unsupported or unidentified managed receipt | the installer names the conflict before mutation, preserves the data and directs the owner to prepare a clean location |
| [Historical fixture replacement](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i2-01-historical-fixture-replacement) | a fixture presents an unsupported managed tree or receipt next to a personal skill, including with --replace | no old code is run, nothing is adopted or retired and all personal files and historical state remain unchanged |

## Evidence to retain

Retain the expected summary, transaction IDs and publication order for ordinary and zero-write transactions. Exclude preference contents.
