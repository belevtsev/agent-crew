# Additional review checks

## Challenge proposed removals

Before accepting a material code removal or dropping a check, ask a fresh `agents-crew:reviewer`, or `agents-crew:risk-reviewer` when the removal is high risk, to look for an overlooked consumer. Inspect configuration, build and installation scripts, generated consumers, dynamic loading, downstream contracts and supported configurations. Compare behavior in an isolated fixture. Reject or narrow the removal when it breaks a consumer. Record an uncertainty when usage cannot be established. A test with unknown coverage requires evidence before removal.

## Learn from a reproducible failure

When a recurring or consequential failure exposes a workflow gap, preserve the smallest authorized example. Use synthetic inputs in shared or public tests. Retain the instruction versions, tool outcomes, expected assertions and prohibited side effects. Keep private transcripts and credentials out of fixtures and reports.

Confirm that the original behavior fails for the observed reason. Keep a control that should still pass. Repeat both cases after the fix. If the initial failure cannot be reproduced, call the result unconfirmed. Distinguish simulated checks from live verification.
