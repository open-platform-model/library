# Tasks

## 1. Failed, and a status about an earlier generation

Seam: `health.Failed` and `health.Evaluate`

- [x] 1.1 `opm/k8s/health`: add tests for the scenarios of the delta
- [x] 1.2 `opm/k8s/health`: add `Failed` with its two reasons
- [x] 1.3 `opm/k8s/health`: hold a custom resource against its generation in `Evaluate`
- [ ] 1.4 `opm/k8s/health`: judge a kind of a foreign API group as a custom kind, and an object without a `Ready` condition by all its reports
- [x] 1.5 Describe both in the package documentation, `README.md` and the package map
- [ ] 1.6 Run `task check`
