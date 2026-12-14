# Decisions

The ledger tool printed this file from questions.yaml. Do not edit it: the next print writes it again.

## Least confident

### Which CUE values of the public API does the change remove?

> Only the rendered objects: kernel.Compiled and the types of the Kubernetes tier that are built on it

**Doubt:** The owner may read the rule that a frontend calls the kernel and nothing else as covering the artifact values and the schema access too, before 1.0.0.

### What happens to object.Resource and to the steps of the export?

> Remove Resource, NewResource, Resources and the methods of Resource. Export takes the kernel's Compiled. ExportStep and its two values go

**Doubt:** The owner may want the smaller break, because about 20 test files of the controller build a Resource and about 6 call ToUnstructured.

### Does the Kubernetes tier keep its permission to import the CUE SDK?

> No. The lint allow list of the tier drops the CUE SDK for non-test files

**Doubt:** A later package of the tier may need CUE for something that is no rendered object, and must then open the fence again.

### What are the names and the shape of the changed surface?

> Compiled.JSON holds the bytes. Export takes the list of Compiled and returns the same Exported as today. ExportError names the position, the component and the transformer. Exported.JSON is the slice of the Compiled, not a copy

**Doubt:** A caller that changes the bytes of Exported.JSON changes the Compiled too, because the two share one slice.

### How is the change cut into slices?

> Two slices: first the code (the kernel, the Kubernetes tier, the lint fence, their doc comments and tests), then the records and the docs

**Doubt:** The first slice is large: the kernel, the tier and about fifteen test files are true only together.

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| Which CUE values of the public API does the change remove? | Only the rendered objects: kernel.Compiled and the types of the Kubernetes tier that are built on it | agent |

### Which CUE values of the public API does the change remove?

> Only the rendered objects: kernel.Compiled and the types of the Kubernetes tier that are built on it

**Why:** The owner decided on the render output. The other values are inputs that the caller hands to the kernel or schema that the caller reads as CUE; each one is listed as an open point for the owner with a recommendation.

**Not chosen:**

- Every CUE value of the public API: the artifact values, their accessors, the config validation and the schema access too: The cli works on CUE itself in its eval, vet, publish and instance commands, so hiding those values needs new kernel verbs: feature work of several changes, and no cheap break before 1.0.0

---

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| Each rendered object is its JSON export | public-contract | Both frontends write these bytes to a cluster or a file and store a digest of them, so another byte changes what every consumer applies. | agent |
| One export returns each rendered object's JSON, decoded object and provenance | public-contract | The cli and the controller call this function for every object that they apply, and its signature changes. | agent |
| Compiled is declared in opm/kernel only | public-contract | The field set of this exported type is what every embedder of the kernel compiles against, and one field changes its name and type. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| What form does a rendered object take in the output of the kernel? | The JSON bytes of the object as CUE exports them, made once inside Render | rule |
| Where is the JSON made, and what happens when a value does not export? | In the decode step of Render, after the concreteness check. A value that does not export is a transform error of its pair, and the render fails | agent |
| What happens to object.Resource and to the steps of the export? | Remove Resource, NewResource, Resources and the methods of Resource. Export takes the kernel's Compiled. ExportStep and its two values go | agent |
| Does the Kubernetes tier keep its permission to import the CUE SDK? | No. The lint allow list of the tier drops the CUE SDK for non-test files | agent |
| How is the decision recorded? | An amendment of ADR-005: its status says that render output is bytes, and its second rule loses the sentence on a held build | rule |
| Test seam of the render output: where do its tests go? | Kernel.Render over the fixture trees and the parity harness, and the decode step inside the kernel package for the two cases that no render reaches: a number literal and a value that does not export | agent |
| Test seam of the Kubernetes export: where do its tests go? | object.Export, object.Duplicates and inventory.RenderDigest, with kernel.Compiled values built by hand | agent |
| Test seam of the tier fence: where do its tests go? | Not proven by a test. The lint gate passes only when no non-test file of the tier imports CUE; the refusal itself has no test, because the repo has no negative test for a lint rule | agent |
| Test seam of the records and the docs: where do its tests go? | Not proven by a test. Verify reads the docs list of the design | agent |

### What form does a rendered object take in the output of the kernel?

> The JSON bytes of the object as CUE exports them, made once inside Render

**Why:** ADR-005 records the move to bytes. The bytes are the ones that the export of the Kubernetes tier hands out today, so nothing that a frontend writes or hashes changes: the prototype found equal bytes for every object.

**Not chosen:**

- A decoded tree of Go maps and lists: A decoded map loses the order of the fields and forces one form of each number, and the render digest reads the number literals from the bytes
- An unstructured Kubernetes object: The kernel imports no Kubernetes package
- Both the bytes and a decoded tree: Two forms of one fact, and a consumer that needs only the bytes pays for a decode

---

### Where is the JSON made, and what happens when a value does not export?

> In the decode step of Render, after the concreteness check. A value that does not export is a transform error of its pair, and the render fails

**Why:** The export is the same call that the Kubernetes tier makes today, moved before the return of Render, so the build can be collected when Render returns. No probed value passes the concreteness check and fails the export, so the new error is a guard.

**Not chosen:**

- Later, when the caller first reads the object: A late export must keep the CUE value, and the change exists to remove it

---

### What happens to object.Resource and to the steps of the export?

> Remove Resource, NewResource, Resources and the methods of Resource. Export takes the kernel's Compiled. ExportStep and its two values go

**Why:** After the change a Resource is a Compiled. The production code of both frontends calls no accessor of Resource and reads each object from the result of Export. One type and one enum less stand on the public surface at 1.0.0.

**Not chosen:**

- Keep Resource with a JSON field in place of the CUE value, keep its accessors and the two steps: Resource would repeat Compiled field for field, the marshal step could no longer fail in the tier, and both frontends change each place that builds a Resource in any case

---

### Does the Kubernetes tier keep its permission to import the CUE SDK?

> No. The lint allow list of the tier drops the CUE SDK for non-test files

**Why:** After the change no non-test file of the tier imports CUE. With the rule, the lint gate fails when a CUE value comes back into the tier.

**Not chosen:**

- Yes. The allow list stays as it is: The reason for the permission is gone, because the output types of the kernel carry no CUE type, and without the rule nothing proves that the tier stays free of CUE values

---

### How is the decision recorded?

> An amendment of ADR-005: its status says that render output is bytes, and its second rule loses the sentence on a held build

**Why:** ADR-005 holds the decision and its deadline. The repo amended the status of that record in the same way on 2026-10-03.

**Not chosen:**

- A new decision record: The decision is not new: ADR-005 made it, and a new record would repeat it

---

### Test seam of the render output: where do its tests go?

> Kernel.Render over the fixture trees and the parity harness, and the decode step inside the kernel package for the two cases that no render reaches: a number literal and a value that does not export

**Why:** The repo tests a render through Kernel.Render and holds its bytes against the pure-CUE oracle in the parity harness. No fixture renders a float, and no value reaches the export failure, so those two tests hand the decode step a value.

---

### Test seam of the Kubernetes export: where do its tests go?

> object.Export, object.Duplicates and inventory.RenderDigest, with kernel.Compiled values built by hand

**Why:** The packages of the tier are tested through their exported functions today, and a Compiled is now plain data that a test builds from a JSON literal.

---

### Test seam of the tier fence: where do its tests go?

> Not proven by a test. The lint gate passes only when no non-test file of the tier imports CUE; the refusal itself has no test, because the repo has no negative test for a lint rule

**Why:** The other lint rules of the tier are held the same way: by the lint gate on the real tree.

---

### Test seam of the records and the docs: where do its tests go?

> Not proven by a test. Verify reads the docs list of the design

**Why:** The repo has no test that reads the words of a record or of a guide.

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| What are the names and the shape of the changed surface? | Compiled.JSON holds the bytes. Export takes the list of Compiled and returns the same Exported as today. ExportError names the position, the component and the transformer. Exported.JSON is the slice of the Compiled, not a copy | agent |
| Which version and which note does the change take? | The title is feat with the breaking mark and the scope kernel, the footer says what a consumer must change, and the change releases as the next beta, 1.0.0-beta.12 | rule |

### What are the names and the shape of the changed surface?

> Compiled.JSON holds the bytes. Export takes the list of Compiled and returns the same Exported as today. ExportError names the position, the component and the transformer. Exported.JSON is the slice of the Compiled, not a copy

**Why:** The field name matches Exported.JSON. The pair is the provenance that every Compiled holds, so the error can always name it.

**Not chosen:**

- ExportError keeps naming the object by kind, namespace and name, and Export copies the bytes: A failed decode has no kind and no name to print, while the pair that made the object is always known; a copy of each object costs memory for a case that no caller has

---

### Which version and which note does the change take?

> The title is feat with the breaking mark and the scope kernel, the footer says what a consumer must change, and the change releases as the next beta, 1.0.0-beta.12

**Why:** The rule of the repo for a break on the beta line. Other cheap breaking items are listed for the owner and are not added to this change.

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is the change cut into slices? | Two slices: first the code (the kernel, the Kubernetes tier, the lint fence, their doc comments and tests), then the records and the docs | agent |

### How is the change cut into slices?

> Two slices: first the code (the kernel, the Kubernetes tier, the lint fence, their doc comments and tests), then the records and the docs

**Why:** The type of one field changes, and the kernel, the tier and their tests compile only together. The records and the docs make no test red and follow as their own slice.

**Not chosen:**

- Three slices: add the bytes beside the CUE value, switch the tier, then remove the value and Resource: The middle state needs a Resource that carries both forms, which is code that the next slice deletes
