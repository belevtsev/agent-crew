# F03 · Require current authority for recording and deletion

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/office-recording-ownership/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [O2](../../crew-reliability/findings.md#o2), [O1](../../crew-reliability/findings.md#o1), [O3](../../crew-reliability/findings.md#o3)
Review · Critical · Proposed lead `coder_pro`

## Why

An old cleanup request can coincide with a new generation, a different account home or an in-flight profile change. Each has a different owner and a different recovery action.

## What Changes

- [FIX-O2-01 · Verify the storage home before claiming deletion](../../crew-reliability/stories/FIX-O2-01.md).
- [FIX-O2-02 · Surface unconfirmed cleanup in every control](../../crew-reliability/stories/FIX-O2-02.md).
- [FIX-O1-01 · Distinguish a stop decision from a recoverable activation](../../crew-reliability/stories/FIX-O1-01.md).
- [FIX-O1-02 · Keep a stale retry from deleting newer recordings](../../crew-reliability/stories/FIX-O1-02.md).
- [FIX-O3-01 · Give each recording handover a distinct identity](../../crew-reliability/stories/FIX-O3-01.md).
- [FIX-O3-02 · Recheck consent when committing delayed events](../../crew-reliability/stories/FIX-O3-02.md).

## Capabilities

### New Capabilities

- `office-recording-ownership`: Apply to the Codex and Claude Code recording services, the CLI helper, native tools and both controls. Recording remains off on a fresh installation. The integrated Mac release alone needs external qualification of the ZIP.

## Impact

Misidentifying a directory or recording generation can cause irreversible loss. Preserve state on doubt. A stuck scheduler or partial cleanup must remain visible and retryable.

### Dependencies

No other change supplies a prerequisite.

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

[Scope decisions](../../crew-reliability/scope.md) · [Verification and release decisions](../../crew-reliability/verification.md)
