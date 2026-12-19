# Decisions

The context tool printed this file from the log. Do not edit it: the next print writes it again.

## Least confident

### Wording of the Controller line of Where it is raised

> The form of the peer pages: Ready=False and Stalled=True with reason CoreMajorMismatch and the kernel's text as the message, plus a Warning event of the same reason; see the Controller conditions entry

**Doubt:** A reader of the library page may need the fact that a running controller keeps the last good platform, which this page then leaves to the controller conditions entry.

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| Which statements of the page change? | The Controller line of Where it is raised and the controller sentence of The message | agent |
| Is the change part of a tracking item? | Part of open-platform-model/.github#46 | agent |
| Does this docs fix go to the enhancement store opm-enhancements? | No, one change in library | owner |
| Should the fixed page also go to the released library docs of v1.0.0-beta.15 by a docs revision? | No revision, the next library release carries it | owner |

### Which statements of the page change?

> The Controller line of Where it is raised and the controller sentence of The message

**Why:** Both are false since opm-controller#390: line 46 names BuildFailed, and line 12 says the message is prefixed 'building platform module: ', but platform_controller.go:641 passes mismatch.Error() with no prefix.

**Not chosen:**

- Only the Controller line of Where it is raised

---

### Is the change part of a tracking item?

> Part of open-platform-model/.github#46

**Why:** The owner named the item in the idea: 'Part of open-platform-model/.github#46.' The proposal gets a Part of line with its URL.

**Not chosen:**

- No tracking item

---

### Does this docs fix go to the enhancement store opm-enhancements?

> No, one change in library

**Why:** 

**Not chosen:**

- Yes, an enhancement entry: An enhancement is for a major feature; this is a two-line docs fix.

---

### Should the fixed page also go to the released library docs of v1.0.0-beta.15 by a docs revision?

> No revision, the next library release carries it

**Why:** 

**Not chosen:**

- Dispatch a docs revision after the merge: The site then names CoreMajorMismatch before a controller release reports it; a manual gh workflow run is needed.

### Critical behaviours

No behaviour of this change is marked as critical.

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| What are the parts of the change? | One part: the diagnostics page core-major-mismatch.md | agent |
| Seam of the diagnostics page | Not proven by a test; task docs:bundle:check proves that the bundle builds | agent |

### What are the parts of the change?

> One part: the diagnostics page core-major-mismatch.md

**Why:** The controller conditions page in opm-controller already names CoreMajorMismatch (opm-controller docs/site/diagnostics/controller-conditions.md:51); only the library page is stale.

**Not chosen:**

- The page and the controller conditions page

---

### Seam of the diagnostics page

> Not proven by a test; task docs:bundle:check proves that the bundle builds

**Why:** No test of the repo reads a diagnostics page, and the other pages have none; a text test on one comment adds a pattern for a two-line fix. The slice check greps the page for the new reason and the absence of BuildFailed.

**Not chosen:**

- A new Go test that reads the page text

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| Wording of the Controller line of Where it is raised | The form of the peer pages: Ready=False and Stalled=True with reason CoreMajorMismatch and the kernel's text as the message, plus a Warning event of the same reason; see the Controller conditions entry | agent |
| Wording of the controller sentence of The message | The controller's Platform message is the text with no wrap: the first block without the Kernel.AcquirePlatformFromDir wrap, or the second block as it stands | agent |
| Check against lists of the two comments | Add opm-controller/internal/controller/platform_controller.go to The message and opm-controller/internal/status/conditions.go to Where it is raised | agent |

### Wording of the Controller line of Where it is raised

> The form of the peer pages: Ready=False and Stalled=True with reason CoreMajorMismatch and the kernel's text as the message, plus a Warning event of the same reason; see the Controller conditions entry

**Why:** colliding-contracts.md:39, transform-failed.md:42 and the other diagnostics pages use this form; the controller conditions entry is the one home of the last-good platform and the recheck timing.

**Not chosen:**

- The same, plus that the controller keeps the last good platform

---

### Wording of the controller sentence of The message

> The controller's Platform message is the text with no wrap: the first block without the Kernel.AcquirePlatformFromDir wrap, or the second block as it stands

**Why:** platform_controller.go:641 passes mismatch.Error(), which errors.As finds under the wrap, and core_major.go:49-70 appends the cause when the platform did not build; the CLI sentence beside it stays, so the controller sentence stays too.

**Not chosen:**

- Drop the controller sentence

---

### Check against lists of the two comments

> Add opm-controller/internal/controller/platform_controller.go to The message and opm-controller/internal/status/conditions.go to Where it is raised

**Why:** Each new statement names the file that holds it, as the peer pages do.

**Not chosen:**

- Leave the lists as they are

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| The cut of the change | One slice: correct both comments of the page | agent |

### The cut of the change

> One slice: correct both comments of the page

**Why:** A change of one slice is not cut (CUT.md); both edits are text of one page with the same seam.

**Not chosen:**

- Two slices, one per comment
