# Decisions

The ledger tool printed this file from questions.yaml. Do not edit it: the next print writes it again.

## Least confident

### How does a consumer that wants the merged values get them after the change?

> No new function: the consumer reads Instance.Values() of the instance that it builds, and the breaking note says so

**Doubt:** An embedder outside the two frontends may read the merged value today, and no search can show that; it would have to build an instance to get its values back.

### Does the change correct the test comment that says the controller calls this method?

> Correct the comment in this change: the controller made that check once and removed it

**Doubt:** The comment is in a test file that the owner did not ask to change, and the owner may want this change to hold the signature and nothing else.

### Do the unexported functions behind the method keep their merged-value result?

> No: validateSources, validateCompiled and validateValues return only an error, and their callers and the tests inside the package follow

**Doubt:** A later kernel verb that hands back merged values would bring the result of these functions back, and the wider edit touches the acquire and synthesis paths, which the owner did not name.

### How do the tests prove what they read off the merged value today?

> Through the method itself: a typed schema field shows that a source set it, an expected value passed as one more source shows the exact value, and a closed schema shows the unwrap

**Doubt:** An expected value passed as one more source changes the input of the test, so a test can pass for another reason than the one it names if the writer picks the wrong form for the fact.

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| Does Kernel.ValidateConfigDetailed keep its unused CUE result at 1.0.0? | Drop the result in its own small breaking change before 1.0.0 | owner |
| What does ValidateConfigDetailed return after the change? | Only an error: nil when the values satisfy the schema, nil for no values, and the errors of today for every refusal | agent |
| Does the method keep its name ValidateConfigDetailed? | The name stays ValidateConfigDetailed | rule |
| How does a consumer that wants the merged values get them after the change? | No new function: the consumer reads Instance.Values() of the instance that it builds, and the breaking note says so | agent |
| Which title and type does the pull request take? | feat(kernel)!: return only an error from ValidateConfigDetailed, with a BREAKING CHANGE footer that is the migration note | rule |
| Does the change correct the test comment that says the controller calls this method? | Correct the comment in this change: the controller made that check once and removed it | agent |

### Does Kernel.ValidateConfigDetailed keep its unused CUE result at 1.0.0?

> Drop the result in its own small breaking change before 1.0.0

**Why:** recommendation: No frontend reads the value (the lookup of library's change on the render output), and after 1.0.0 the removal is a new major.

**Not chosen:**

- Keep the result at 1.0.0: An unread CUE value stays in the signature until a new major

---

### What does ValidateConfigDetailed return after the change?

> Only an error: nil when the values satisfy the schema, nil for no values, and the errors of today for every refusal

**Why:** The owner's answer removes the result. Which values are refused, and with which error, stays as it is: the validation path changes only what it hands back.

**Not chosen:**

- An error and a bool that says whether values were supplied: No caller asks whether values were supplied, a caller that wants to know counts its own sources, and the bool would be one more result to keep after 1.0.0

---

### Does the method keep its name ValidateConfigDetailed?

> The name stays ValidateConfigDetailed

**Why:** The config-validation spec names ValidateConfigDetailed as the one validation method and says that ValidateConfig does not exist. No rule of the repo asks for another name.

---

### How does a consumer that wants the merged values get them after the change?

> No new function: the consumer reads Instance.Values() of the instance that it builds, and the breaking note says so

**Why:** The instance holds the merged values as evaluated, and both frontends read values there. Principle VII of the constitution defers a new public symbol until a consumer needs it.

**Not chosen:**

- A new kernel function that returns the merged values: No consumer needs it today, and a new exported function before 1.0.0 is a contract with no user behind it

---

### Which title and type does the pull request take?

> feat(kernel)!: return only an error from ValidateConfigDetailed, with a BREAKING CHANGE footer that is the migration note

**Why:** Principle VI of the constitution: until the first GA release a breaking change of opm/ is a feat! commit whose BREAKING CHANGE footer is the migration note. It releases the next beta, 1.0.0-beta.13.

---

### Does the change correct the test comment that says the controller calls this method?

> Correct the comment in this change: the controller made that check once and removed it

**Why:** The comment explains why the test exists, and its fact is wrong today. The file changes anyway.

**Not chosen:**

- Leave the comment and name it as a lead: A comment that is known to be false would stay in a file that this change edits

---

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| Single Kernel Validation Primitive | public-contract | The signature of Kernel.ValidateConfigDetailed is exported Go API that the cli and every embedder compile against. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| Which parts does the change have? | Two parts: the validation entry (the method, with the functions behind it), and the records and docs | agent |
| Where do the tests of the validation entry go? | Kernel.ValidateConfigDetailed with schemas and sources built in the test, a read of the method's type with reflect, and the tests inside the package for the mode without concreteness | agent |
| Where do the tests of the records and docs go? | Not proven by a test: the docs build and the citation check of task check catch a broken page or a wrong citation, and verify reads the docs list | agent |

### Which parts does the change have?

> Two parts: the validation entry (the method, with the functions behind it), and the records and docs

**Why:** A part is what a caller can reach. The functions behind the method are the inside of the validation entry.

**Not chosen:**

- Three parts, with the unexported functions as a part of their own: The unexported functions are reached only through the method and through the acquire and synthesis verbs, so they have no interface of their own for a test

---

### Where do the tests of the validation entry go?

> Kernel.ValidateConfigDetailed with schemas and sources built in the test, a read of the method's type with reflect, and the tests inside the package for the mode without concreteness

**Why:** The repo tests this kind of part at this seam only: every test of validation calls the method or, for the mode with no public door, the function behind it. Catches: a second result, a value that is refused or accepted differently, a lost origin in a position, a lost marker on a validation failure, a values field that is not unwrapped, sources that are not merged, an import that does not resolve through the kernel's registry. Misses: that the cli compiles against the new signature, which the consumer build job of the pull request shows and which fails by design until the cli moves. Outside systems: the in-process registry for the two tests of imports, and the real registry through the shared module cache for the flow test.

---

### Where do the tests of the records and docs go?

> Not proven by a test: the docs build and the citation check of task check catch a broken page or a wrong citation, and verify reads the docs list

**Why:** The repo has no test that reads the words of a doc. Catches: a broken docs build (task docs:bundle:check) and a wrong citation (task cite-lint). Misses: the words themselves, which verify reads against the Docs section of the design. Outside systems: none.

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| What does a caller of the validation entry see? | func (k *Kernel) ValidateConfigDetailed(schema cue.Value, sources []Source) error, with the errors of today: a *ConfigValidationError for values that do not satisfy the schema, the raw error for a source that does not compile or load, and nil for no values | agent |
| Do the unexported functions behind the method keep their merged-value result? | No: validateSources, validateCompiled and validateValues return only an error, and their callers and the tests inside the package follow | agent |
| How do the tests prove what they read off the merged value today? | Through the method itself: a typed schema field shows that a source set it, an expected value passed as one more source shows the exact value, and a closed schema shows the unwrap | agent |
| Where does the test of the method's type go? | In opm/kernel/kernel_test.go, beside the test of the exported surface | agent |

### What does a caller of the validation entry see?

> func (k *Kernel) ValidateConfigDetailed(schema cue.Value, sources []Source) error, with the errors of today: a *ConfigValidationError for values that do not satisfy the schema, the raw error for a source that does not compile or load, and nil for no values

**Why:** The owner's answer removes the first result and nothing else. The arguments, the order of the sources and each error keep their meaning.

---

### Do the unexported functions behind the method keep their merged-value result?

> No: validateSources, validateCompiled and validateValues return only an error, and their callers and the tests inside the package follow

**Why:** No production caller reads the value at any level, so the result is dead code on the whole path. Principle VII of the constitution asks for the simplest form.

**Not chosen:**

- Yes: only the exported method drops the value: Three functions would return a value that no caller in the repo reads

---

### How do the tests prove what they read off the merged value today?

> Through the method itself: a typed schema field shows that a source set it, an expected value passed as one more source shows the exact value, and a closed schema shows the unwrap

**Why:** A probe ran each form against the method as it is today and each one passed and failed where it should. A schema that pins the value itself cannot show that a source set it, so no test proves presence that way.

**Not chosen:**

- Through a test-only door of the package that returns the merged value: A test-only door keeps the value alive inside the package and tests the inside of the method, not what a caller can see

---

### Where does the test of the method's type go?

> In opm/kernel/kernel_test.go, beside the test of the exported surface

**Why:** The repo keeps its tests of the kernel's surface in that file.

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is the change cut into slices? | One slice: the tests of the new signature first, then the method, the functions behind it, the doc comments, the guide and the plan of the site page | agent |

### How is the change cut into slices?

> One slice: the tests of the new signature first, then the method, the functions behind it, the doc comments, the guide and the plan of the site page

**Why:** The tree builds only when the method and every caller in the tests move together, and the docs that remain are two files. Its seam is both rows of the seam map.

**Not chosen:**

- Two slices: the code, then the records and docs: The doc comment of the method changes with its signature, and what is left for a second slice is two files with no scenario of their own
