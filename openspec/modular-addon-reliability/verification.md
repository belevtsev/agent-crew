# V1 · Review one frozen candidate and refresh the PR evidence

[Roadmap](README.md) · [Stories](stories/README.md) · [Review entry L03](findings.md#l03)

**Gate · Pending**. V1 is the final decision on the applicable candidate. It is separate from the 32 planned stories. Approving the plan does not accept a release.

## Dependencies

**Base candidate** · [DOC2](stories/DOC2.md), [DOC3](stories/DOC3.md), [INS8](stories/INS8.md), [LRN7](stories/LRN7.md), [LRN8](stories/LRN8.md), [DX1](stories/DX1.md), [DX2](stories/DX2.md), [DX3](stories/DX3.md), [DX4](stories/DX4.md), [EV3](stories/EV3.md), [BLD1](stories/BLD1.md), [BLD2](stories/BLD2.md), [REL2](stories/REL2.md). These 13 direct prerequisites cover all 30 base stories transitively.

**Only when offering Visualisation** · Also require [VIS2](stories/VIS2.md). Its prerequisites include VIS1 and the matching Mac artifact. A base-only pass leaves CLI2, CLI3 and the integrated CLI4 case unqualified.

## Candidate and evidence

Rerun all applicable checks on the final revision. Record the exact base, head, test results, skipped checks and size of the actual artifacts. Remove the extra blank line in the doctor source. The implementer, independent verifier and final reviewer record their own evidence.

Every required scenario has a result or an explicit release limitation. No open data-loss, retry, consent or evidence issue remains. Check both builds, all required CI jobs and the current PR diff. Update the PR description only in a later authorized implementation or publication task. No automatic merge or release. Record the CLI4 preservation check for archive-only releases. For releases with Visualisation, require a matching integrated package and native checks for CLI2, CLI3 and the CLI4 rerun with both addons installed.

## Acceptance criteria

1. Each source entry has a passing regression, a checked documentation correction or a reasoned disposition. Keep both reviewers’ observations attached to shared work. The verifier checks retries after faults, all target orders, Core-only and partial updates with addons present, retained project data and disabled or read-only behavior.
2. Follow the repository’s test rules. Use `tools/disposable.sh` for manual installer cases. Run focused installer, addon, Learning, doctor, live-evidence, build and release tests as applicable. For skill or role text, include the required rationale and six wording suites. Leave the full suite to CI where repository guidance requires it.
3. Rebuild the five base artifacts twice and compare bytes. Build premium separately. Run syntax checks, ShellCheck, release preflight, offline upload simulations and CI on the frozen commit. Check the installer size limit. For a Visualisation release, also verify the matching Mac artifact, install it in disposable profiles and check CLI2 and CLI3 in fresh native sessions.
4. A separate verifier records results. A reviewer checks the candidate and a second reviewer examines recovery and data-loss behavior. Update the PR evidence only after authorization. Implementation, publishing, merging and release are outside this planning task.

## Required observations

| Case | Required result | Where to look |
| --- | --- | --- |
| CLI1 | Fresh Core has one workflow, the expected native roles and no optional component or consent change. | Every selected supported client on the appropriate hosts. |
| CLI2 | Visualisation provides one integrated entry, matching roles, a persistent source and recording off on first use. | Fresh Codex and Claude sessions on Apple silicon when offered. |
| CLI3 | Both addons are present. Learning remains disabled until explicit enrollment. | Fresh native discovery plus an isolated project consent check when offered. |
| CLI4 | Repeat, Core-only update and partial selection preserve all omitted addon files, versions, registrations, approvals, settings and data. | Always exercise the archive path. Include the integrated rerun when offered. |
| Recovery | An early conflict changes nothing. A retry after one commit completes the remaining work exactly once. | Snapshots of files, modes, heads, pending records and selected profiles across controlled interruption points. |
| Learning | Private data survives removal. Only eligible local lessons follow verified repair and the required reviews. | Distinct project fixtures, 30-day boundary checks, approval records and disabled read-only paths. |
| Diagnostics and evaluation | A missing file or expected companion fails. An absent native observation remains unverified. | Synthetic installation records, native events, role and skill catalogs, selected asset digests and comparison mode. |
| Release | Expected names and hashes match across builds, draft recovery and readback. An optional Mac build cannot silently substitute for base assets. | Five reproducible local files, premium control, four current public base assets and a distinct conditional Mac artifact. |

Follow [repository testing instructions](../../AGENTS.md). Run manual installer and client checks through the disposable runner, never the real home. Native client work requires the applicable authorization. Record skips and limits separately from passes.

## Decision record

Keep the reviewed base and head, release inputs, host and client versions, exact commands, results, skipped checks and remaining limitations. Identify the implementer, separate verifier, correctness reviewer and reviewer responsible for recovery and data integrity. A candidate change reopens affected checks.

Keep installer, privacy, learning, evidence and publication work open until the relevant acceptance checks pass. The Mac scope can remain unoffered without blocking the base candidate. The final record must distinguish a verified base release from a verified integrated release.

## Validate this plan

From the repository root, run these document checks with OpenSpec 2.4.2. All change tasks remain unchecked until the actual work is verified.

```sh
set -eu
for change in select-core-and-addons \
  recover-addon-commands \
  bind-learning-to-checkouts \
  govern-repair-capture \
  diagnose-managed-addons \
  bind-addon-evaluation-evidence \
  verify-modular-release-assets \
  deliver-optional-visualisation \
  document-modular-installation
do
  openspec validate "$change" --type change --strict --no-interactive
done
openspec validate --changes --no-interactive
```

Compare repository-wide strict results against the reviewed commit. Its pre-existing length warnings are AC-06-02, AC-06-07, AC-12-08, AC-13-01 and AC-13-08. Require no new warnings or failures.

Check 32 distinct cards, one matching requirement and two open tasks per card, 118 scenarios, all 69 source mappings and all relative links. Verify the dependency graph once without VIS1 and VIS2 and once with the conditional V1 prerequisite included.
