# Tasks

## 1. The fields that an apply leaves alone

Seam: `fieldowner.KeepUnmanaged` and `labels.AnnotationUnmanagedFields`

- [ ] 1.1 `opm/k8s/fieldowner`, `opm/k8s/labels`: add tests for the scenarios of the delta, from recorded answers of an API server
- [ ] 1.2 `opm/k8s/labels`: add the key of the annotation
- [ ] 1.3 `opm/k8s/fieldowner`: add `KeepUnmanaged` and `Unmanaged`
- [ ] 1.4 Describe the annotation and the verdict in the package documentation, `GLOSSARY.md`, `README.md`, the package map and a decision record
- [ ] 1.5 Run `task check`
