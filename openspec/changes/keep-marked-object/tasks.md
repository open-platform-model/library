## 1. The mark in the delete verdict

- [ ] 1.1 `opm/k8s/labels`: declare `AnnotationKeep`, and let the package documentation say who writes it. Tests: the key is the fixed literal, and no library code sets it.
- [ ] 1.2 `opm/k8s/ownership`: add `MarkedKeep` and `InvalidKeep`. Tests: the allowed values, any other value, no annotations.
- [ ] 1.3 `opm/k8s/ownership`: add `SkipMarkedKeep` and make it the last check of `CanDelete`. Tests: the scenarios of the delete verdict, the order of the reasons, an object that is being deleted, the message.
- [ ] 1.4 `opm/k8s/ownership`: add `DeleteVerdict.Owned`. Tests: the answer for each reason.
- [ ] 1.5 `opm/k8s/lifecycle`: test a whole plan with one marked object, its hold verdict and the reason in JSON. Update the package documentation where it lists the skips.
- [ ] 1.6 Record the rule in a new ADR, add the term to `GLOSSARY.md`, and name the annotation in `references/package-map.md`.
- [ ] 1.7 `task api:diff` reports additions only, and `task check` passes.
