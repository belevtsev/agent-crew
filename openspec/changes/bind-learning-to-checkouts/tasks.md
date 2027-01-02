# A03 · Preserve consent and lesson data per checkout

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/learning-enrollment/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

Base work. Native integrated checks apply only when the release offers Visualisation. Each pair covers the change and the evidence needed before marking the story complete.

## 1. LRN1 Require local consent for this checkout

[LRN1](../../modular-addon-reliability/stories/LRN1.md) · [Acceptance](specs/learning-enrollment/spec.md#requirement-lrn1-require-local-consent-for-this-checkout) · P0 · Learning · Requires None

- [ ] 1.1 Installing `--addon self-improving` supplies the Learning runtime and companion only. Keep per-project enablement explicit. Make explicit enablement establish a private local enrollment bound to the checkout. A tracked or copied marker alone conveys no consent. Use a separate enrollment for every clone and worktree. Keep the marker local and document how to exclude it from version control.
- [ ] 1.2 Keep separate synthetic project IDs, read-only filesystem snapshots and a matrix of clones, worktrees, state roots and consent states.

## 2. LRN2 Publish a complete enrollment and detect missing stores

[LRN2](../../modular-addon-reliability/stories/LRN2.md) · [Acceptance](specs/learning-enrollment/spec.md#requirement-lrn2-publish-a-complete-enrollment-and-detect-missing-stores) · P0 · Learning · Requires [LRN1](../../modular-addon-reliability/stories/LRN1.md)

- [ ] 2.1 Initialize the private store before publishing the marker. Replace complete markers atomically on enable and disable and make interrupted operations recoverable. Distinguish an unenrolled checkout, a disabled project, an empty healthy database and an enrolled project missing its data.
- [ ] 2.2 Save an interruption matrix for enable and disable, status codes and before and after inventories for the retrieval and doctor cases.

## 3. LRN5 Read consistent lesson snapshots and return structured errors

[LRN5](../../modular-addon-reliability/stories/LRN5.md) · [Acceptance](specs/learning-enrollment/spec.md#requirement-lrn5-read-consistent-lesson-snapshots-and-return-structured-errors) · P1 · Learning · Requires [LRN2](../../modular-addon-reliability/stories/LRN2.md)

- [ ] 3.1 Read lesson rows and outcome totals in one SQLite read transaction for retrieve and doctor. Handle invalid encodings, data types, markers and database errors with stable machine-readable messages. Keep reads side-effect free.
- [ ] 3.2 Keep the coordinated reader and writer schedule, redacted error objects, exit codes and read-only state comparison.

## 4. LRN8 Explain the Learning runtime prerequisite

[LRN8](../../modular-addon-reliability/stories/LRN8.md) · [Acceptance](specs/learning-enrollment/spec.md#requirement-lrn8-explain-the-learning-runtime-prerequisite) · P1 · Learning CLI · Requires None

- [ ] 4.1 For the Python CLI in this PR, check the interpreter before loading version-specific modules and document Python 3.11 or later for Learning. Keep the normal installer and Core independent of the optional CLI. Do not add a second runtime or expand the separate Go migration.
- [ ] 4.2 Save supported and unsupported interpreter results and the offline doctor process log for an isolated fixture.
