# A02 · Finish interrupted commands exactly once

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/addon-transaction-recovery/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

Base work. Native integrated checks apply only when the release offers Visualisation. Each pair covers the change and the evidence needed before marking the story complete.

## 1. INS3 Make one rollback safe to retry and keep cancellation working

[INS3](../../modular-addon-reliability/stories/INS3.md) · [Acceptance](specs/addon-transaction-recovery/spec.md#requirement-ins3-make-one-rollback-safe-to-retry-and-keep-cancellation-working) · P0 · Installer · Requires None

- [ ] 1.1 Retain committed rollback evidence during signal cleanup until a matching retry consumes it. Keep Core’s final cleanup protected. Restore handlers at the transition to more work, including the first addon after Core. Bound download waits and report cancellation.
- [ ] 1.2 Retain the pause point, process exit, heads, journal and exact retry result for both addon and Core-only cases.

## 2. INS4 Restore permissions and clean up interrupted repairs

[INS4](../../modular-addon-reliability/stories/INS4.md) · [Acceptance](specs/addon-transaction-recovery/spec.md#requirement-ins4-restore-permissions-and-clean-up-interrupted-repairs) · P0 · Installer · Requires [INS1](../../modular-addon-reliability/stories/INS1.md)

- [ ] 2.1 Journal original and resulting modes as well as contents. Clean staging before skipping an unchanged file. Preserve the prior mode from its own transaction.
- [ ] 2.2 Capture modes and hashes before repair, after each separate undo, and after recovery on both sides of the staged move.

## 3. INS6 Plan every requested change before the first write

[INS6](../../modular-addon-reliability/stories/INS6.md) · [Acceptance](specs/addon-transaction-recovery/spec.md#requirement-ins6-plan-every-requested-change-before-the-first-write) · P0 · Installer · Requires [INS2](../../modular-addon-reliability/stories/INS2.md), [INS4](../../modular-addon-reliability/stories/INS4.md), [INS5](../../modular-addon-reliability/stories/INS5.md)

- [ ] 3.1 Validate target and platform support, then stage the selected Core provider, all addon packages, receipts and per-client plans before writing. A missing plugin or an unsupported client cannot trigger a partial Core installation. Resolve conflicts, available backups and original heads for the whole command. Acquire locks in a fixed order and confirm the plan is still current before publishing any change.
- [ ] 3.2 Compare the complete client, settings, receipt and backup snapshots before and after a failed preflight with both addon orders.

## 4. INS7 Resume an interrupted multi-component command

[INS7](../../modular-addon-reliability/stories/INS7.md) · [Acceptance](specs/addon-transaction-recovery/spec.md#requirement-ins7-resume-an-interrupted-multi-component-command) · P0 · Installer · Requires [INS3](../../modular-addon-reliability/stories/INS3.md), [INS6](../../modular-addon-reliability/stories/INS6.md)

- [ ] 4.1 Persist the operation, release identity, canonical component set and application order, profiles, flags, original and intended heads before the first commit. On retry reconcile each real head with this record before asserting that every current head exists. Resume incomplete components only. Keep completion evidence until final cleanup is safe.
- [ ] 4.2 Save the command identity, per-component original and intended heads, completion records and snapshots for every retry boundary.

## 5. INS8 Prove upgrade, contention and recovery behavior

[INS8](../../modular-addon-reliability/stories/INS8.md) · [Acceptance](specs/addon-transaction-recovery/spec.md#requirement-ins8-prove-upgrade-contention-and-recovery-behavior) · P1 · Installer tests · Requires [INS7](../../modular-addon-reliability/stories/INS7.md)

- [ ] 5.1 Add deterministic two-release fixtures and exercise real installer transitions in isolation. Extend the existing constructed journal test with controlled pauses. Keep the key assertions beside each repair.
- [ ] 5.2 Retain deterministic fixture versions, controlled failure points and before and after snapshots. Keep native Mac evidence separate from simulated client checks.
