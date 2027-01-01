## ADDED Requirements

### Requirement: The marks of a namespace are fixed in the label vocabulary

`opm/k8s/labels` SHALL declare two annotation keys that a user sets on a Kubernetes Namespace: `opmodel.dev/suspend`, which holds every app of the namespace that the controller manages as it is, and `opmodel.dev/prune`, which says whether the controller deletes the objects of those apps. No function in the library SHALL set either of them on an object.

#### Scenario: The keys are the fixed literals

- **WHEN** a test reads the two constants
- **THEN** they equal `opmodel.dev/suspend` and `opmodel.dev/prune`

#### Scenario: No library code sets a mark of a namespace

- **WHEN** every non-test Go file under `opm/` is parsed
- **THEN** no file outside `opm/k8s/labels` spells either literal or refers to either constant

### Requirement: A mark of a namespace is true, false or an error on the careful side

`opm/k8s/labels` SHALL provide one function for each mark. It takes the annotations of a Namespace and returns whether the mark is there, the value that counts, whether the written value is invalid, and the value as written. Only `true` and `false` SHALL be allowed, compared exactly. For any other value the suspend mark SHALL count as true and the prune mark SHALL count as false. A mark that is not there SHALL be reported as not set. The functions SHALL NOT change the annotations.

#### Scenario: An allowed value counts as written

- **WHEN** the annotation `opmodel.dev/suspend` or `opmodel.dev/prune` is `true` or `false`
- **THEN** its function reports the mark as set, with that value, and not as invalid

#### Scenario: No mark

- **WHEN** the annotations are nil, empty or hold only other keys
- **THEN** both functions report that the mark is not set and not invalid

#### Scenario: A wrong value suspends

- **WHEN** `opmodel.dev/suspend` is `True`, `yes`, `0`, or `false` with a space behind it
- **THEN** the mark is set, its value counts as true, and it is reported as invalid with the value as written

#### Scenario: A wrong value keeps

- **WHEN** `opmodel.dev/prune` is `True`, `yes`, `1`, or `true` with a space behind it
- **THEN** the mark is set, its value counts as false, and it is reported as invalid with the value as written

#### Scenario: An empty value is a wrong value

- **WHEN** one of the two annotations is there with an empty value
- **THEN** the mark is set, the careful side counts, and it is reported as invalid with an empty value as written

#### Scenario: One mark says nothing about the other

- **WHEN** only one of the two annotations is there
- **THEN** the function of the other one reports that its mark is not set
