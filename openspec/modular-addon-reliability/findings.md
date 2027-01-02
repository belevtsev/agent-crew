# Review register for modular Core and addons

[Roadmap](README.md) · [Story index](stories/README.md) · [Verification](verification.md)

[PR #34](https://github.com/belevtsev/agent-crew/pull/34) · [Reviewed diff](https://github.com/belevtsev/agent-crew/compare/1cdb6990516dd7bad994ac74239609aff35c5833...fcf7db6aff32a9cbdb798d385cf1118ce96e66ef)

Every observation points to its source in the reviewed commit and the work that addresses it. The 69 entries include overlaps, policy questions, future compatibility risks and one refuted claim. The register preserves original severities. Story priorities represent delivery order.

**Original review** uses B, H, M and L identifiers. **Second review** retains its numbered order as R01–R15. R16–R54 follow its additional notes in source order.

**Prior run** records an earlier check of the reviewed revision. **Rechecked** covers an additional observation or part of a scenario. **Source** means source inspection. **Qualified** narrows a claim or records a choice. **Refuted** identifies contrary evidence. None of these labels means a fix passed.

**Rechecked in a disposable profile.** Roles-only Learning passed check with no companion. Offline diagnostics passed with a missing companion and separately with a missing addon directory. Corrected guidance returned the old content identity. Removing a synthetic database temporarily still produced healthy responses. Core rollback left the companion, addon head and database present. The test never erased project data.

**Corrections and qualifications.** Five OpenSpec files reference the previous Archify directory. One omits the final slash. The claimed missing diagram fallback is contradicted by [the existing role instructions](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/roles/diagram_writer.md#L11-L24). An empty archive list is appropriate only when the reviewed catalog has no archive addons. A multiline formatted-string fixture changed on Python 3.14 and 3.15, while both shipped doctors remained equivalent on every checked version.

**Evidence limits.** The original review recorded 192 local passes, three skips, five reproducible artifacts and nine passing [CI jobs](https://github.com/belevtsev/agent-crew/actions/runs/53304159811). Green CI did not cover all the reproduced failures. The second review’s timing and mutation counts were not independently repeated. The plan provides no security sign-off, paid live evaluation, live release rehearsal or native plugin qualification.

## Original review

### B01

**Interrupted addon rollback can roll back twice** · Blocking · Prior run

Exit 143 after the previous head was restored. The identical retry removed the remaining Claude installation.

Follow-up · [INS3](stories/INS3.md), [INS7](stories/INS7.md)

[installer/install.sh.in · 475–478](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L475-L478) · [installer/install.sh.in · 1849–1855](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1849-L1855) · [installer/install.sh.in · 1999–2006](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1999-L2006)

### B02

**Multi-addon operations can partially commit and produce destructive retries** · Blocking · Prior run

A conflict in Archify followed a committed Learning rollback. Retrying removed an extra version. A combined install also wrote Core settings before a conflict.

Follow-up · [INS6](stories/INS6.md), [INS7](stories/INS7.md)

[installer/install.sh.in · 1904–1919](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1904-L1919) · [installer/install.sh.in · 2173–2185](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L2173-L2185)

### H01

**Client-specific rollback removes another client's companion skill** · High · Prior run

A Claude-only request removed the Codex companion. Treat any transaction that changes an excluded client as ineligible.

Follow-up · [INS2](stories/INS2.md)

[installer/install.sh.in · 1945–1957](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1945-L1957) · [installer/install.sh.in · 1993–1998](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1993-L1998)

### H02

**Core installation leaves cancellation signals disabled during addon installation** · High · Prior run

TERM during the addon phase was ignored after Core committed. Restore handlers only when entering more work.

Follow-up · [INS3](stories/INS3.md)

[installer/install.sh.in · 1626–1633](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1626-L1633) · [installer/install.sh.in · 2183–2184](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L2183-L2184)

### H03

**Evaluation reports can associate addon checksums with the wrong addons** · High · Prior run

A successful preflight reversed both archive labels. Archify began 9d110fa2 and Learning 7897f2e8.

Follow-up · [EV1](stories/EV1.md)

[tools/live_eval.py · 1146–1149](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_eval.py#L1146-L1149) · [tools/live_eval.py · 1214–1219](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_eval.py#L1214-L1219) · [installer/install.sh.in · 1879–1892](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1879-L1892)

### H04

**Live evaluation cannot establish whether the Learning companion skill loaded** · High · Prior run

Two synthetic native catalogs, with and without the expected companion, yielded the same Core observation. Native client activation remains untested.

Follow-up · [EV2](stories/EV2.md), [EV3](stories/EV3.md)

[tools/live_eval.py · 267–270](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_eval.py#L267-L270) · [tools/live_eval.py · 956–957](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_eval.py#L956-L957) · [tools/live_trace.py · 385–398](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_trace.py#L385-L398) · [tools/check_evidence.py · 619–626](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/check_evidence.py#L619-L626)

### H05

**Following the Codex plugin instructions can install unintended standalone skills** · High · Prior run

Following the plugin instructions added two standalone skills. The fresh local example skipped Core.

Follow-up · [INS5](stories/INS5.md), [DOC2](stories/DOC2.md), [VIS2](stories/VIS2.md)

[tools/prepare_directories.py · 31–33](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/prepare_directories.py#L31-L33) · [tools/prepare_directories.py · 94–105](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/prepare_directories.py#L94-L105) · [installer/install.sh.in · 2175–2184](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L2175-L2184)

### M01

**Permission-only repairs cannot be rolled back correctly** · Medium · Prior run

One undo after a mode repair left 0755 instead of 0644. The shipped test asserts only after two undos.

Follow-up · [INS4](stories/INS4.md)

[installer/install.sh.in · 1859–1864](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1859-L1864) · [installer/install.sh.in · 1950–1952](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1950-L1952) · [tests/test_addons.py · 296–308](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py#L296-L308)

### M02

**Expired Learning drafts interfere with recording repeated incidents** · Medium · Prior run

At day 31 the original ID returned until verification marked the draft expired.

Follow-up · [LRN3](stories/LRN3.md)

[addons/learning/bin/crew-lessons.py · 503–526](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L503-L526) · [addons/learning/bin/crew-lessons.py · 593–607](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L593-L607)

### M03

**Learning lifecycle events are declared without an automatic delivery mechanism** · Medium · Source

Manifest declarations and instructions exist. No runtime delivery of review.completed or repair.succeeded was found.

Follow-up · [LRN7](stories/LRN7.md)

[docs/addons.md · 67–77](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/addons.md#L67-L77) · [addons/learning/addon.toml · 11](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/addon.toml#L11) · [addons/learning/skills/agent-crew-learning/SKILL.md · 12–18](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/skills/agent-crew-learning/SKILL.md#L12-L18) · [tools/addons.py · 144](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/addons.py#L144)

### M04

**Pixel Office's canonical builder can import itself** · Medium · Prior run

The direct builder failed to resolve PLUGIN_SKILL when the tools directory was already on PYTHONPATH.

Follow-up · [BLD1](stories/BLD1.md)

[addons/pixel-office/build.py · 19–25](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/pixel-office/build.py#L19-L25) · [addons/pixel-office/build.py · 62–64](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/pixel-office/build.py#L62-L64)

### M05

**Source compaction changes the behavior of valid shell and Python inputs** · Medium · Prior run

Valid shell and Python samples changed. Both shipped doctor modules retained equivalent syntax trees.

Follow-up · [BLD2](stories/BLD2.md)

[tools/build.py · 444–515](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/build.py#L444-L515)

### L01

**Pixel Office installation status is misleading** · Low / Nit · Source

The inventory searches a shared archive path for a client-managed plugin. No native plugin install was performed.

Follow-up · [DX3](stories/DX3.md), [VIS1](stories/VIS1.md)

[installer/install.sh.in · 327–341](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L327-L341) · [addons/pixel-office/build.py · 272–280](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/pixel-office/build.py#L272-L280)

### L02

**Documentation still describes the previous architecture** · Low / Nit · Source

Current docs contradict the optional renderer and conditional CI rules. The old directory has five references when the search includes the path without its final slash.

Follow-up · [REL2](stories/REL2.md), [DOC3](stories/DOC3.md)

[README.md · 179](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/README.md#L179) · [docs/roles.md · 43](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/roles.md#L43) · [docs/tools.md · 18](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/tools.md#L18) · [docs/release.md · 3–9](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/release.md#L3-L9)

### L03

**PR verification information is stale** · Low / Nit · Prior run

The description cites b286454 and 126,994 bytes. At fcf7db6 the rendered installer was 110,807 bytes, preflight passed and diff checking flagged the trailing blank line.

Follow-up · [V1](verification.md)

[installer/doctor.py · 543](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/doctor.py#L543)

## Second review

### R01

**Project consent and store ownership** · High · Source

Private state is selected by the marker’s ID. The reviewed code lacks a separate checkout enrollment. Require local opt-in. Cross-project access and deletion were not exercised.

Follow-up · [LRN1](stories/LRN1.md), [LRN2](stories/LRN2.md)

[addons/learning/bin/crew-lessons.py · 301–329](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L301-L329) · [addons/learning/bin/crew-lessons.py · 435–482](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L435-L482) · [addons/learning/references/learning.md · 7–11](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/references/learning.md#L7-L11)

### R02

**Uninstall can discard lessons and receipts** · High · Rechecked

Core removal retained the CLI, companion, addon head and database. The guide allows deletion of their parent state directory. The review stopped before that deletion.

Follow-up · [DOC1](stories/DOC1.md)

[docs/install.md · 583–597](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/install.md#L583-L597) · [docs/addons.md · 14–17](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/addons.md#L14-L17) · [addons/learning/references/learning.md · 7–11](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/references/learning.md#L7-L11)

### R03

**A batch retry rolls the first addon back twice** · Medium · Prior run

Same failure as B02. Keep comma lists and repeated flags. Rejecting multi-addon rollback would remove an advertised capability and would not fix mixed installs.

Follow-up · [INS6](stories/INS6.md), [INS7](stories/INS7.md)

[installer/install.sh.in · 1911–1919](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1911-L1919) · [installer/install.sh.in · 2173–2184](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L2173-L2184)

### R04

**Signal after head publication loses recovery evidence** · Medium · Prior run

Same failure as B01. A controlled signal established the issue. The second review’s frequency estimate was not independently measured.

Follow-up · [INS3](stories/INS3.md), [INS7](stories/INS7.md)

[installer/install.sh.in · 1849–1856](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1849-L1856) · [installer/install.sh.in · 1999–2006](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1999-L2006)

### R05

**Signals ignored after Core** · Medium · Prior run

Same failure as H02. The recommended restoration point is the next unit of work. Add a bounded wait on downloads.

Follow-up · [INS3](stories/INS3.md)

[installer/install.sh.in · 1629](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1629) · [installer/install.sh.in · 2016](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L2016) · [installer/install.sh.in · 2183–2184](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L2183-L2184)

### R06

**Rollback ignores targets** · Medium · Prior run

Same as H01, with the reverse client order. Add both orders to the test matrix.

Follow-up · [INS2](stories/INS2.md)

[installer/install.sh.in · 54](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L54) · [installer/install.sh.in · 1931–2007](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1931-L2007)

### R07

**Roles-only Learning omits its companion** · Medium · Rechecked

A fresh install and check both returned success without the Codex companion. The existing rerun test covers preservation, a different case.

Follow-up · [INS5](stories/INS5.md), [DOC2](stories/DOC2.md), [VIS2](stories/VIS2.md)

[installer/install.sh.in · 2035–2054](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L2035-L2054) · [tests/test_addons.py · 260–280](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py#L260-L280)

### R08

**Missing addon directory reports clean** · Medium · Rechecked

With the payload temporarily absent and its receipt retained, doctor returned ADDONS_NONE and exit 0.

Follow-up · [DX1](stories/DX1.md)

[installer/doctor.py · 498–510](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/doctor.py#L498-L510) · [installer/install.sh.in · 440–443](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L440-L443)

### R09

**Missing companion reports clean** · Medium · Rechecked

With the Claude companion temporarily absent, doctor returned ADDON_OK and exit 0.

Follow-up · [DX1](stories/DX1.md)

[installer/doctor.py · 521–542](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/doctor.py#L521-L542)

### R10

**Corrected guidance is silently discarded** · Medium · Rechecked

A changed recommendation for the same incident returned the old ID and digest with success. Exact duplicates and distinct content need separate outcomes.

Follow-up · [LRN3](stories/LRN3.md)

[addons/learning/bin/crew-lessons.py · 493–526](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L493-L526)

### R11

**An enrolled project with a missing store reports success** · Medium · Rechecked

With the synthetic database temporarily absent, doctor and retrieve both reported enabled and successful. The non-file case follows the same source branch.

Follow-up · [LRN2](stories/LRN2.md)

[addons/learning/bin/crew-lessons.py · 332–338](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L332-L338) · [addons/learning/bin/crew-lessons.py · 683–690](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L683-L690) · [addons/learning/bin/crew-lessons.py · 825–836](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L825-L836)

### R12

**Unsupported Python gives no actionable prerequisite** · Medium · Source

Learning imports tomllib before parsing commands. The Core doctor already documents 3.11. The Learning CLI needs its own explicit prerequisite. No claim about a universal macOS default.

Follow-up · [LRN8](stories/LRN8.md)

[addons/learning/bin/crew-lessons.py · 23–36](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L23-L36) · [docs/addons.md · 100–106](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/addons.md#L100-L106)

### R13

**Plugin instructions install standalone Core** · Medium · Prior run

Same as H05. Correct both the command selection and the examples that expose it.

Follow-up · [INS5](stories/INS5.md), [DOC2](stories/DOC2.md), [VIS2](stories/VIS2.md)

[tools/prepare_directories.py · 31–33](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/prepare_directories.py#L31-L33) · [docs/tools.md · 88–92](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/tools.md#L88-L92) · [skills/agent-crew/references/archify.md · 5](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/skills/agent-crew/references/archify.md#L5)

### R14

**Five statements call Archify bundled** · Medium · Source

Confirmed. Update only current guidance. Deliberate descriptions of an older published version can remain historical.

Follow-up · [DOC3](stories/DOC3.md)

[docs/install.md · 487](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/install.md#L487) · [docs/tools.md · 5](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/tools.md#L5) · [docs/tools.md · 18](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/tools.md#L18) · [docs/roles.md · 43](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/roles.md#L43) · [README.md · 179](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/README.md#L179)

### R15

**Installer regression coverage is incomplete** · Medium · Qualified

Tests include unknown names, a manually prepared journal and a mode check. They miss the key transitions. The exact 11-of-11 mutation score is reviewer-reported and was not rerun.

Follow-up · [INS8](stories/INS8.md), [DX4](stories/DX4.md)

[tests/test_addons.py · 245–376](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py#L245-L376) · [tests/test_release_workflows.py · 441](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_release_workflows.py#L441) · [tests/test_release_workflows.py · 548–568](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_release_workflows.py#L548-L568)

## Additional installer notes

### R16

**Archive validation is late** · Low / Nit · Source

The early path checks existence. Full archive validation occurs inside the addon after Core may have committed.

Follow-up · [INS6](stories/INS6.md)

[installer/install.sh.in · 1914–1918](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1914-L1918) · [installer/install.sh.in · 2008–2019](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L2008-L2019) · [installer/install.sh.in · 2183–2184](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L2183-L2184)

### R17

**Staged file after an interrupted permission repair** · Low / Nit · Source

The equal-content skip precedes staging cleanup. Test the interrupt explicitly alongside M01.

Follow-up · [INS4](stories/INS4.md)

[installer/install.sh.in · 1859–1864](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1859-L1864)

### R18

**Switching the active Claude profile can retire the previous companion** · Low / Nit · Source

Active rows are selected by client. Enforce the documented state and profile pairing before planning retirement.

Follow-up · [INS1](stories/INS1.md)

[installer/install.sh.in · 2065–2090](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L2065-L2090) · [docs/install.md · 599–601](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/install.md#L599-L601)

### R19

**Check does not require a usable managed receipt** · Low / Nit · Source

The old file is optional even when a head exists. Validate completeness and schema before comparing payload files.

Follow-up · [INS1](stories/INS1.md)

[installer/install.sh.in · 2065–2089](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L2065-L2089)

### R20

**Bare macOS directory aliases are inconsistent** · Low / Nit · Source

The path conversion handles descendants. Cover the alias itself using a fixture, without installing into a system directory.

Follow-up · [DX2](stories/DX2.md)

[installer/install.sh.in · 93–97](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L93-L97) · [installer/install.sh.in · 327–334](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L327-L334) · [installer/install.sh.in · 394](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L394)

### R21

**Retirement message omits the optional renderer** · Low / Nit · Qualified

Improve the existing note only where it is still emitted. The fresh-install scope adds no legacy migration.

Follow-up · [DOC3](stories/DOC3.md)

[installer/install.sh.in · 1057–1094](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L1057-L1094)

## Build notes

### R22

**Shell compaction changes literals and continuations** · Low / Nit · Prior run

Overlap with M05. Observed with unquoted and double-quoted heredocs and an escaped newline. No general claim about every shell input.

Follow-up · [BLD2](stories/BLD2.md)

[tools/build.py · 444–494](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/build.py#L444-L494)

### R23

**Python multiline formatted strings can change** · Low / Nit · Rechecked

The same fixture retained its syntax tree on 3.11.18 and changed on 3.14.11 and 3.15.3. Both production doctors matched on all three. The 3.12 and 3.13 boundaries were not tested.

Follow-up · [BLD2](stories/BLD2.md)

[tools/build.py · 497–515](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/build.py#L497-L515)

### R24

**Declared doctor may be absent from the archive** · Low / Nit · Source

The builder checks for a source file and packages a narrower selection. Assert membership in the final payload.

Follow-up · [DX4](stories/DX4.md)

[tools/addons.py · 174–182](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/addons.py#L174-L182) · [tools/addons.py · 250–285](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/addons.py#L250-L285)

## Release notes

### R25

**Exact candidate asset inventory** · Low / Nit · Source

Require affirmative name membership and complete digest values before comparing with the expected inventory. This is a defensive acceptance criterion. No release API was called.

Follow-up · [REL1](stories/REL1.md)

[.github/workflows/release.yml · 174–187](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/.github/workflows/release.yml#L174-L187)

### R26

**Empty addon inventory** · Low / Nit · Qualified

An intentional archive-free catalog is valid. A build that declares Archify and Learning must deliver both. Treat the latter discrepancy as the failure.

Follow-up · [REL1](stories/REL1.md)

[.github/workflows/release.yml · 60–69](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/.github/workflows/release.yml#L60-L69) · [.github/workflows/release.yml · 122–141](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/.github/workflows/release.yml#L122-L141) · [tools/verify_public.sh · 230–261](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/verify_public.sh#L230-L261) · [tools/release_context.py · 77–82](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/release_context.py#L77-L82)

### R27

**Release guide assumes a two-file candidate** · Low / Nit · Source

Overlap with L02. Distinguish the current candidate, predecessor pins, directory artifacts and conditional WebKit checks.

Follow-up · [REL2](stories/REL2.md)

[docs/release.md · 3–9](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/release.md#L3-L9) · [docs/release.md · 75](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/release.md#L75) · [docs/release.md · 79](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/release.md#L79) · [docs/release.md · 104](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/release.md#L104)

## Doctor notes

### R28

**Offline manifest confirmation** · Low / Nit · Source

Offline diagnosis reads the local manifest. Reconcile it with the independent install receipt and report incomplete evidence separately.

Follow-up · [DX1](stories/DX1.md)

[installer/doctor.py · 513–538](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/doctor.py#L513-L538) · [installer/install.sh.in · 2032–2035](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L2032-L2035)

### R29

**Desktop metadata remaining after removal** · Low / Nit · Qualified

Top-level hidden entries are already filtered. Check the narrower case of an otherwise empty visible addon directory after rollback. An active receipt still requires its data.

Follow-up · [DX2](stories/DX2.md)

[installer/doctor.py · 498–519](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/doctor.py#L498-L519)

### R30

**Diagnostic labels must be safe to display** · Low / Nit · Source

Use bounded display labels and exactly one structured finding per issue. No hostile inputs were exercised.

Follow-up · [DX2](stories/DX2.md)

[installer/doctor.py · 500–519](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/doctor.py#L500-L519)

### R31

**A failing parser can halt later checks** · Low / Nit · Source

Parsing has a narrow per-addon exception handler and a broad outer one. Isolate parser failures and test continued reporting.

Follow-up · [DX2](stories/DX2.md)

[installer/doctor.py · 510–519](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/doctor.py#L510-L519) · [installer/install.sh.in · 440–443](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L440-L443)

### R32

**XDG diagnostic is too specific** · Low / Nit · Source

An empty normalized result can stand for several path errors. Report the actual reason without the user’s path.

Follow-up · [DX2](stories/DX2.md)

[installer/install.sh.in · 394](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L394) · [installer/doctor.py · 492–494](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/doctor.py#L492-L494)

### R33

**Archify standalone read failures** · Low / Nit · Source

Digest reads run with immediate shell exit. Normalize error text and distinguish unreadable runtime from a missing tool. Exact stderr varies by shell.

Follow-up · [DX4](stories/DX4.md)

[addons/archify/bin/doctor.sh · 15–33](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/archify/bin/doctor.sh#L15-L33)

### R34

**Future runtime version may look corrupt** · Low / Nit · Qualified

The doctor pins one runtime. Treat release skew as a compatibility test for independent addon updates. No current release mismatch was reproduced.

Follow-up · [DX1](stories/DX1.md)

[installer/doctor.py · 479](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/doctor.py#L479) · [installer/doctor.py · 537–540](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/doctor.py#L537-L540)

## Learning notes

### R35

**Critical approval must represent a real user decision** · Low / Nit · Source

Recorded actor names are not evidence of consent by themselves. Bind a user decision to the reviewed content and leave the lesson pending otherwise.

Follow-up · [LRN6](stories/LRN6.md)

[addons/learning/bin/crew-lessons.py · 275–298](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L275-L298) · [addons/learning/bin/crew-lessons.py · 883–887](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L883-L887) · [addons/learning/skills/agent-crew-learning/SKILL.md · 14–17](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/skills/agent-crew-learning/SKILL.md#L14-L17)

### R36

**Broad reserved path policy** · Low / Nit · Qualified

Both top-level trees are reserved. Treat this as a scope policy. Document the boundary and preserve existing Core prompt protection.

Follow-up · [LRN4](stories/LRN4.md)

[addons/learning/bin/crew-lessons.py · 48–52](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L48-L52) · [addons/learning/bin/crew-lessons.py · 263–272](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L263-L272)

### R37

**Scope normalization must be stable** · Low / Nit · Source

Whitespace adjacent to a path boundary can produce a different result on a second normalization. Reject ambiguous input before storing.

Follow-up · [LRN4](stories/LRN4.md)

[addons/learning/bin/crew-lessons.py · 234–260](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L234-L260) · [addons/learning/bin/crew-lessons.py · 376–387](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L376-L387)

### R38

**Expired draft captures a repeat** · Low / Nit · Prior run

Same as M02. Both incident and same-content lookups need the expiry transition first.

Follow-up · [LRN3](stories/LRN3.md)

[addons/learning/bin/crew-lessons.py · 503–526](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L503-L526) · [addons/learning/bin/crew-lessons.py · 593–607](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L593-L607)

### R39

**Implicit global scope** · Low / Nit · Source

Empty and dot-only values map to global today. Propose an explicit star as the sole way to request global applicability.

Follow-up · [LRN4](stories/LRN4.md)

[addons/learning/bin/crew-lessons.py · 237–257](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L237-L257)

### R40

**Unsupported glob scopes** · Low / Nit · Source

The matcher supports exact paths, descendants and the global star. Reject unsupported pattern syntax explicitly.

Follow-up · [LRN4](stories/LRN4.md)

[addons/learning/bin/crew-lessons.py · 263–272](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L263-L272) · [addons/learning/bin/crew-lessons.py · 664–675](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L664-L675)

### R41

**Data errors need predictable CLI responses** · Low / Nit · Source

Validate encoding and field types before processing. Exact platform-dependent tracebacks were not reproduced.

Follow-up · [LRN5](stories/LRN5.md)

[addons/learning/bin/crew-lessons.py · 308–311](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L308-L311) · [addons/learning/bin/crew-lessons.py · 376–387](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L376-L387) · [addons/learning/bin/crew-lessons.py · 933–947](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L933-L947)

### R42

**Concurrent retrieval and outcome recording** · Low / Nit · Source

Row retrieval and counter validation use separate statements. Add a deterministic shared-snapshot test. No race frequency is asserted.

Follow-up · [LRN5](stories/LRN5.md)

[addons/learning/bin/crew-lessons.py · 410–424](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L410-L424) · [addons/learning/bin/crew-lessons.py · 695–699](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L695-L699) · [addons/learning/bin/crew-lessons.py · 838–842](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L838-L842)

### R43

**Enrollment marker publication** · Low / Nit · Source

Marker writes happen directly and enable publishes before opening the store. Require ordered initialization and atomic publication.

Follow-up · [LRN2](stories/LRN2.md)

[addons/learning/bin/crew-lessons.py · 442–453](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L442-L453) · [addons/learning/bin/crew-lessons.py · 465–471](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py#L465-L471)

## Evaluation notes

### R44

**Addon identifiers paired by position** · Low / Nit · Prior run

Same as H03. Use the same map for the archive staged, installed and reported.

Follow-up · [EV1](stories/EV1.md)

[tools/live_eval.py · 1146–1149](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_eval.py#L1146-L1149) · [tools/live_eval.py · 1214–1219](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_eval.py#L1214-L1219)

### R45

**Companion absent from installed catalog** · Low / Nit · Prior run

Same as H04. Distinguish what is present on disk from what a running client observed.

Follow-up · [EV2](stories/EV2.md)

[tools/live_eval.py · 267–270](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_eval.py#L267-L270) · [tools/live_eval.py · 1214–1219](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_eval.py#L1214-L1219)

### R46

**Missing addon metadata handling** · Low / Nit · Qualified

The helper lacks a missing-member handler. Normal preflight invokes the installer first. Treat as an error-handling gap until a full CLI reproduction exists.

Follow-up · [EV1](stories/EV1.md)

[tools/live_eval.py · 229–238](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_eval.py#L229-L238) · [tools/live_eval.py · 253–269](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_eval.py#L253-L269)

### R47

**Evaluation mode and artifact binding** · Low / Nit · Source

The current path checks metadata shape and Core assets. Require an explicit mode and comparison to the selected addon inputs. No claim of a live qualification.

Follow-up · [EV3](stories/EV3.md)

[tools/release_gate.py · 181–191](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/release_gate.py#L181-L191) · [tools/check_evidence.py · 232–236](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/check_evidence.py#L232-L236) · [tools/check_evidence.py · 614–626](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/check_evidence.py#L614-L626)

## Documentation and role notes

### R48

**Fresh local example omits Core** · Low / Nit · Prior run

Same as H05. Passing just a local addon archive installed only Archify.

Follow-up · [INS5](stories/INS5.md), [DOC2](stories/DOC2.md)

[docs/addons.md · 94–98](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/addons.md#L94-L98) · [installer/install.sh.in · 2175–2184](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L2175-L2184)

### R49

**Diagram Writer catalog is renderer-specific** · Low / Nit · Source

Align the short description with the role’s editable Mermaid default and optional rendering.

Follow-up · [DOC3](stories/DOC3.md)

[roles/catalog.toml · 54](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/roles/catalog.toml#L54) · [roles/diagram_writer.md · 11–19](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/roles/diagram_writer.md#L11-L19)

### R50

**Claim that fallback for an existing Archify source is absent** · Low / Nit · Refuted

The role explicitly preserves existing sources, forbids overwriting them with Mermaid, and calls for an editable draft and missing-prerequisite report. Keep a regression check. No new rule needed.

Follow-up · [DOC3](stories/DOC3.md)

[roles/diagram_writer.md · 11–24](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/roles/diagram_writer.md#L11-L24) · [roles/diagram_writer.md · 32–34](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/roles/diagram_writer.md#L32-L34)

### R51

**Installer option table lacks addon flags** · Low / Nit · Source

Document addon lists, local archives and inventory alongside the other options.

Follow-up · [DOC2](stories/DOC2.md)

[docs/install.md · 541–557](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/install.md#L541-L557) · [installer/install.sh.in · 44–47](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in#L44-L47)

### R52

**Declared lifecycle events lack an emitter** · Low / Nit · Source

Same as M03. A declaration and an instruction do not demonstrate automatic capture.

Follow-up · [LRN7](stories/LRN7.md)

[docs/addons.md · 67–77](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/addons.md#L67-L77) · [addons/learning/addon.toml · 11](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/addon.toml#L11) · [addons/learning/skills/agent-crew-learning/SKILL.md · 14](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/skills/agent-crew-learning/SKILL.md#L14)

### R53

**Privacy text omits Learning** · Low / Nit · Source

Describe local enrollment and retention, covered content, project boundaries, disabling, removal and deletion.

Follow-up · [DOC1](stories/DOC1.md)

[PRIVACY.md · 1–11](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/PRIVACY.md#L1-L11) · [addons/learning/references/learning.md · 5–11](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/references/learning.md#L5-L11)

### R54

**Five specifications mention the previous Archify location** · Low / Nit · Source

Correction to L02. Four references have the trailing slash. AC-11-01 names the directory itself, bringing the total to five files.

Follow-up · [DOC3](stories/DOC3.md)

[openspec/changes/remove-bundled-python-runtime/design.md · 7](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/openspec/changes/remove-bundled-python-runtime/design.md#L7) · [openspec/changes/remove-bundled-python-runtime/proposal.md · 23](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/openspec/changes/remove-bundled-python-runtime/proposal.md#L23) · [openspec/evaluations-and-failure-prevention/stories/AC-11-01.md · 9](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/openspec/evaluations-and-failure-prevention/stories/AC-11-01.md#L9) · [openspec/evaluations-and-failure-prevention/stories/AC-11-02.md · 9](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/openspec/evaluations-and-failure-prevention/stories/AC-11-02.md#L9) · [openspec/evaluations-and-failure-prevention/stories/AC-11-03.md · 9](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/openspec/evaluations-and-failure-prevention/stories/AC-11-03.md#L9)
