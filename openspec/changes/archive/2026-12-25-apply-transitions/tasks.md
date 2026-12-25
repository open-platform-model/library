# Tasks

## 1. Whole numbers stay exact

- [x] 1.1 `opm/k8s/object`: add tests that cover "A long id stays exact", "A number that cannot be kept" and "A schema bound outside int64 is exported"
- [x] 1.2 `opm/k8s/object`: add `Decode` and `NumberRangeError`, and read in `Export` with `Decode`
- [x] 1.3 Run `task check:fast` and `task lint`

## 2. The verdicts of an apply

- [x] 2.1 `opm/k8s/fieldowner`: add tests for "Unreadable ownership gives no action", "An autoscaler takes over", "The field has another holder", "A removed key is returned" and "A key of another manager is left"
- [x] 2.2 `opm/k8s/fieldowner`: add `HandOverReplicas` and `RemovedSecretKeys`
- [x] 2.3 `opm/k8s/health`: add `ExpiresAfterFinish` and `EvaluateMissing`, with tests for "A finished task is gone" and "A Job without a TTL is gone"
- [x] 2.4 Run `task check`
