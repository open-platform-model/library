## 1. The mark in the delete verdict

- [x] 1.1 `opm/k8s/labels`: declare `AnnotationKeep`, and let the package documentation say who writes it. Tests: the key is the fixed literal, and no library code sets it.
- [x] 1.2 `opm/k8s/ownership`: add `MarkedKeep` and `InvalidKeep`. Tests: the allowed values, any other value, no annotations.
- [x] 1.3 `opm/k8s/ownership`: add `SkipMarkedKeep` and make it the last check of `CanDelete`. Tests: the scenarios of the delete verdict, the order of the reasons, an object that is being deleted, the message.
- [x] 1.4 `opm/k8s/ownership`: add `DeleteVerdict.Owned`. Tests: the answer for each reason.
- [x] 1.5 `opm/k8s/lifecycle`: test a whole plan with one marked object, its hold verdict and the reason in JSON. Update the package documentation where it lists the skips.
- [x] 1.6 Record the rule in a new ADR, add the term to `GLOSSARY.md`, and name the annotation in `references/package-map.md`.
- [x] 1.7 `task api:diff` reports additions only, and the checks of `task check` pass, here or in the CI of the pull request.
- [x] 1.8 `opm/k8s/fieldowner`: add `KeepSetByHand`. Tests: the scenarios of a mark that a user set by hand. Name it in the ADR and in the package documentation.
