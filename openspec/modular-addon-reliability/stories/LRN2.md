# LRN2 · Publish a complete enrollment and detect missing stores

[Story index](README.md#a03) · [A03 design](../../changes/bind-learning-to-checkouts/design.md) · [Tasks 2.1–2.2](../../changes/bind-learning-to-checkouts/tasks.md#2-lrn2-publish-a-complete-enrollment-and-detect-missing-stores) · [Verification](../verification.md)

**P0** · Learning · Base plan · Planned

Review entries · [R01](../findings.md#r01), [R11](../findings.md#r11), [R43](../findings.md#r43) · [CLI cases](../README.md#installer-contract) · CLI3

## Outcome

Enrollment must publish complete local settings only after initialization succeeds and distinguish missing project data from a healthy empty store.

## Dependencies

- Requires — [LRN1](LRN1.md).
- Direct dependents — [LRN5](LRN5.md), [LRN3](LRN3.md), [LRN4](LRN4.md).
- Earliest stage — 2.

## Work boundary

Initialize the private store before publishing the marker. Replace complete markers atomically on enable and disable and make interrupted operations recoverable. Distinguish an unenrolled checkout, a disabled project, an empty healthy database and an enrolled project missing its data.

**Affected paths at the reviewed revision**

[`addons/learning/bin/crew-lessons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py) · [`tests/test_learning_addon.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_learning_addon.py)

## Acceptance criteria

Interrupt each enrollment step and retry. A partial marker is never treated as enabled. Doctor and retrieve return a clear failure for a missing, unreadable or non-file database in an enrolled project. No command silently replaces lost data. A healthy empty store succeeds. Read-only and disabled requests create no files.

[OpenSpec requirement](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#requirement-lrn2-publish-a-complete-enrollment-and-detect-missing-stores)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Interrupted publication](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#scenario-lrn2-interrupted-publication) | initialization or the marker replacement is interrupted during enable or disable | the visible state remains complete, no partial enrollment appears enabled and retry can finish without losing the previous project |
| [Unavailable store](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#scenario-lrn2-unavailable-store) | a locally enrolled project has no database or the location is unreadable or not a regular file | doctor and retrieve report a clear failure and neither silently creates a replacement nor reports a healthy empty store |
| [Empty or inactive](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#scenario-lrn2-empty-or-inactive) | a healthy empty database, disabled project and unenrolled checkout are examined separately | the empty enrolled store succeeds, inactive projects remain inactive and all diagnostic and read-only paths leave the filesystem untouched |

## Evidence to retain

Save an interruption matrix for enable and disable, status codes and before and after inventories for the retrieval and doctor cases.
