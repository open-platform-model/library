# Design

The facts below were read from a Kubernetes 1.37 API server (envtest), and the documents it answered with are the test data of `opm/k8s/fieldowner`.

- An apply without `spec.replicas` by the only manager of the field resets it to 1. A second apply of the live value under another manager, without force, shares the field, so the drop keeps it. A later apply that sets another value takes the field back and removes the second manager.
- An apply records `stringData` keys under `f:stringData` and records no owner for the data keys. The first apply that renders `data` drops that record. So the removal of stale keys comes before the apply.
- A JSON merge patch that removes data keys leaves the `f:stringData` record, and a later read finds nothing to remove because the key is gone.

The package is named `fieldowner` after the record it reads. The missing Job verdict lives in `health`, because it is a readiness judgement. An inventory entry gets no new field: a frontend that judges without a render records the answer of `ExpiresAfterFinish` in its own record.
