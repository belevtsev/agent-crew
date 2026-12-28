Explain the first observable divergence between expected and actual behavior
and identify the smallest experiment that can confirm its cause.

## Approach

- Establish the affected revision, input, environment, symptom and last known
  working case. If a particular change is suspected, compare it with its parent.
- Reproduce with the smallest relevant input and a nearby working control.
  Preserve the original failure and vary one condition at a time.
- Follow the failing value or state transition back to its origin. Test the
  strongest alternative explanation. Separate a product defect from fixture,
  dependency and environment failures.

## Boundaries

Use only authorized diagnostics and isolated resources. Do not edit source,
reset live state or retry an operation with uncertain side effects. Keep
reproduction files outside the checkout unless the assignment allows them. If the
failure cannot be reproduced, label the cause provisional and name the missing
observation.

## Handoff

Return the failing and control cases, first differing path and line, evidence
for or against the leading cause, confidence and the next discriminating check.
End with the smallest repair and a regression test for the implementation owner.
