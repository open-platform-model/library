## ADDED Requirements

### Requirement: The keep annotation key is fixed in the label vocabulary
`opm/k8s/labels` SHALL declare the keep annotation key `opmodel.dev/keep`. The author of a module or a user sets it on an object, and OPM then does not delete that object. No function in the library SHALL set it on an object, and the package documentation SHALL say so.

#### Scenario: The keep key is the fixed literal

- **WHEN** a test reads the keep annotation constant
- **THEN** it equals `opmodel.dev/keep`

#### Scenario: No library code sets the keep annotation

- **WHEN** every non-test Go file under `opm/` is parsed
- **THEN** no file outside `opm/k8s/labels` spells the literal `opmodel.dev/keep`
- **AND** no file outside `opm/k8s/labels`, `opm/k8s/ownership` and `opm/k8s/fieldowner`, which only read the key, refers to the keep annotation constant

### Requirement: A mark other than false holds the object
`ownership.MarkedKeep` SHALL report, from the annotations of an object, whether the keep annotation holds the object: it is there and its value is not exactly `false`. A value that is not allowed SHALL hold the object too, because an object that stayed by mistake can be deleted later and a deleted one does not come back.

#### Scenario: The allowed values

- **WHEN** the annotation is `true`
- **THEN** the object is marked to stay
- **AND** with the value `false`, with no keep annotation, or with no annotations at all, it is not

#### Scenario: Any other value keeps the object

- **WHEN** the annotation is the empty string, `yes`, `ture`, `True`, `False`, `FALSE` or `false` with a space around it
- **THEN** the object is marked to stay

### Requirement: A value of the mark that is not allowed is returned as written
`ownership.InvalidKeep` SHALL return the value of the keep annotation as written, and true, when the annotation is there with a value that is neither `true` nor `false`. Otherwise it SHALL return the empty string and false. It SHALL compare the value exactly, in small letters and with no whitespace trimmed.

#### Scenario: A value that is not allowed is reported

- **WHEN** the annotation is the empty string, `yes`, `ture`, `True`, `False`, `FALSE` or `false` with a space around it
- **THEN** the value is returned exactly as written, and reported as invalid

#### Scenario: An allowed value is not reported

- **WHEN** the annotation is `true` or `false`, or there is no keep annotation, or there are no annotations at all
- **THEN** the empty string is returned, and nothing is reported as invalid

### Requirement: The delete verdict leaves a marked object in place
The delete verdict SHALL skip an object that is the instance's own and that the keep annotation holds, as `marked-keep`, whatever the kind of the object. Its message SHALL name the object and the annotation key. An object that is being deleted already SHALL proceed with the mark as without it, because nothing can stop that delete.

#### Scenario: A marked object stays

- **WHEN** the live `Cluster` `guestbook-db` of the group `postgresql.cnpg.io` in the namespace `club` belongs to the instance and carries `opmodel.dev/keep` with the value `true`
- **THEN** the verdict skips as `marked-keep` with the message `Cluster/club/guestbook-db is marked with opmodel.dev/keep; left in place`
- **AND** it carries no UID and no resourceVersion, and yields no DELETE precondition

#### Scenario: The mark counts for every kind

- **WHEN** the marked object of the instance is a Secret, a PersistentVolumeClaim, a Job or a Deployment
- **THEN** the verdict skips as `marked-keep`

#### Scenario: A value that is not allowed keeps the object

- **WHEN** the keep annotation of the instance's own object is `ture`
- **THEN** the verdict skips as `marked-keep`

#### Scenario: An empty instance UUID does not lift the mark

- **WHEN** the object is OPM-managed, carries the keep annotation `true` and no adopt annotation, and the instance UUID is empty
- **THEN** the verdict skips as `marked-keep`

#### Scenario: The value false is no mark

- **WHEN** the keep annotation of the instance's own object is `false`
- **THEN** the verdict proceeds and carries the UID and the resourceVersion of the live object

#### Scenario: A marked object that is being deleted proceeds

- **WHEN** the instance's own object carries the keep annotation `true` and a deletion timestamp
- **THEN** the verdict proceeds

### Requirement: A delete verdict tells whether the object is the instance's own
`DeleteVerdict.Owned` SHALL report true when the verdict proceeds or skips as `marked-keep`, and false for every other skip. A frontend that asks the delete verdict only whether an object is the instance's own reads this answer, so a marked object does not count as somebody else's.

#### Scenario: Owned for each reason

- **WHEN** a test asks `Owned` of a verdict for each reason
- **THEN** it is true for a verdict that proceeds and for `marked-keep`
- **AND** it is false for `safety-excluded`, `already-absent`, `not-opm-managed`, `owner-mismatch` and `adopted-elsewhere`

### Requirement: A deletion plan with a marked object completes
The deletion transition SHALL report a marked object as skipped with the reason `marked-keep` and the message of the delete verdict, SHALL name no delete for it, and SHALL go on with the next step. A plan whose steps were deleted or skipped for this reason SHALL count as complete for the hold verdict.

#### Scenario: One marked object in a plan

- **WHEN** a plan that prunes holds a Deployment, a marked `Cluster` and a Secret of the instance, and it is advanced to its end with each object read as live and each delete successful
- **THEN** the Deployment and the Secret are recorded as deleted, and the `Cluster` as skipped with `marked-keep`
- **AND** no delete is named for the `Cluster`
- **AND** the hold verdict releases with reason `cleanup-complete`

#### Scenario: The reason in JSON

- **WHEN** a state with the outcome of a marked object is written to JSON
- **THEN** the `skip` field of that outcome is `marked-keep`

### Requirement: A mark that a user set by hand wins over another value from the module
`fieldowner.KeepSetByHand` SHALL report true when the keep annotation holds the live object, the rendered object carries the annotation with another value, and not only the passed field managers hold it. It makes no difference whether the rendered value holds the object too. The frontend then leaves the annotation out of what it applies, so only a user takes such a mark off.

#### Scenario: A mark set with kubectl stays

- **WHEN** the rendered object carries `opmodel.dev/keep` with the value `false`, and the live object carries it with the value `true`, held by `kubectl-annotate`
- **THEN** the mark is reported as set by hand

#### Scenario: A module with a wrong value does not take the mark over

- **WHEN** the rendered value is `False` or `yes`, and the live value is `true`, held by `kubectl-annotate`
- **THEN** the mark is reported as set by hand

#### Scenario: The same value is shared

- **WHEN** the rendered value and the live value are both `true`, and the live value is held by `kubectl-annotate`
- **THEN** the mark is not reported as set by hand

#### Scenario: A wrong value that a user set stays too

- **WHEN** the rendered value is `false` or `true`, and the live value is `ture`, held by `kubectl-edit`
- **THEN** the mark is reported as set by hand

#### Scenario: A mark of an earlier version of the module may go

- **WHEN** the rendered value is `false`, and the live value is `true`, held only by the field manager of the cli or of the controller
- **THEN** the mark is not reported as set by hand

#### Scenario: A user and a runtime hold the same mark

- **WHEN** the rendered value is `false`, and the live value `true` is held by the field manager of the controller and by `kubectl`
- **THEN** the mark is reported as set by hand

#### Scenario: An owner that is not known counts as a user

- **WHEN** the rendered value is `false`, the live value is `true`, and the live object has no managed fields that can be read, or none of them holds the annotation
- **THEN** the mark is reported as set by hand

#### Scenario: Nothing to protect

- **WHEN** the rendered object carries no keep annotation, or the same value as the live object, or the live object is not marked, does not exist, or is being deleted
- **THEN** the mark is not reported as set by hand

## MODIFIED Requirements

### Requirement: The ownership verdicts are pure functions of explicit inputs
The library SHALL provide `opm/k8s/ownership` with a per-object delete verdict and a per-object apply verdict, as pure functions of explicit inputs. Each reason SHALL be a string equal to the contract literal for it, and the literal of a kept object is `marked-keep`. Source: enhancement 0012 ("The library owns the whole deletion sequence but only the per-object verdict and the order for apply"), ADR-008, ADR-011.

#### Scenario: Reasons are the contract's literals

- **WHEN** a test reads the skip and refusal reason constants
- **THEN** the skip reasons are `safety-excluded`, `already-absent`, `not-opm-managed`, `owner-mismatch`, `adopted-elsewhere` and `marked-keep`
- **AND** the refusal reasons are `terminating`, `foreign-object`, `other-instance` and `adopted-elsewhere`

### Requirement: The delete verdict decides in a fixed order
The delete verdict SHALL decide in the order that scenario "The delete verdict order" lists and stop at the first match: skip as `safety-excluded`, `already-absent`, `not-opm-managed`, `owner-mismatch`, `adopted-elsewhere` or `marked-keep`, otherwise proceed. Source: enhancement 0012 ("The library owns the whole deletion sequence but only the per-object verdict and the order for apply").

#### Scenario: A protected kind is skipped without a live read

- **WHEN** the delete verdict is asked for a core Namespace with no live object
- **THEN** it skips as `safety-excluded`

#### Scenario: A gone object is skipped as already absent

- **WHEN** the delete verdict is asked for a Deployment with no live object
- **THEN** it skips as `already-absent`

#### Scenario: A foreign object is skipped

- **WHEN** the live Deployment's managed-by label is `helm`
- **THEN** the verdict skips as `not-opm-managed` and its message names the Deployment

#### Scenario: Another instance's object is skipped

- **WHEN** the live Deployment is OPM-managed and its UUID label differs from the non-empty instance UUID
- **THEN** the verdict skips as `owner-mismatch`

#### Scenario: The delete verdict order

- **WHEN** the delete verdict is asked for an object
- **THEN** it skips as `safety-excluded` when the kind is safety-excluded, whatever the live object
- **AND** it skips as `already-absent` when there is no live object
- **AND** it skips as `not-opm-managed` when the live managed-by label is not an OPM runtime's value
- **AND** it skips as `owner-mismatch` when the live UUID label and the instance's UUID are both non-empty and differ
- **AND** it skips as `adopted-elsewhere` when the live adopt annotation, compared with surrounding whitespace trimmed, is non-blank and differs from the instance's UUID
- **AND** it skips as `marked-keep` when the live keep annotation is there with a value other than `false` and the live object has no deletion timestamp
- **AND** otherwise it proceeds

#### Scenario: An earlier reason wins over the mark

- **WHEN** a live object carries `opmodel.dev/keep` with the value `true`, and it is a CustomResourceDefinition, or its managed-by label is `helm`, or its UUID label names another instance, or its adopt annotation names another instance
- **THEN** the verdict skips as `safety-excluded`, `not-opm-managed`, `owner-mismatch` or `adopted-elsewhere`, and never as `marked-keep`

### Requirement: Empty UUIDs and blank annotations pass the delete verdict
An empty UUID on either side SHALL pass the owner comparison. A blank adopt annotation SHALL pass the adoption comparison, and with an empty instance UUID any non-blank adopt annotation SHALL count as another instance's, since an empty UUID can never be the one an annotation names. Source: enhancement 0012 ("The library owns the whole deletion sequence but only the per-object verdict and the order for apply").

#### Scenario: An empty UUID on either side passes

- **WHEN** the live Deployment is OPM-managed, carries no adopt annotation and no keep annotation, and either its UUID label or the instance UUID is empty
- **THEN** the verdict proceeds

#### Scenario: An empty instance UUID skips an annotated object

- **WHEN** the live Deployment is OPM-managed and its adopt annotation is `u-1`, for an empty instance UUID
- **THEN** the verdict skips as `adopted-elsewhere`

### Requirement: An annotation naming this instance and a deleting object pass the delete verdict
The owner comparison and the adoption comparison are those of requirement "Empty UUIDs and blank annotations pass the delete verdict". An adopt annotation naming this instance SHALL change nothing. An object being deleted SHALL NOT be skipped for that reason. Source: enhancement 0012 ("The library owns the whole deletion sequence but only the per-object verdict and the order for apply").

#### Scenario: An object being deleted proceeds

- **WHEN** the live OPM-managed object of this instance has a deletion timestamp
- **THEN** the verdict proceeds

#### Scenario: An annotation naming this instance changes nothing on delete

- **WHEN** the live Deployment is OPM-managed, carries UUID label `u-9` and no keep annotation, and its adopt annotation is `u-9`, for instance UUID `u-9`
- **THEN** the verdict proceeds

### Requirement: Every other step is read, judged, and then skipped or deleted
Every step that is not safety-excluded SHALL be read before it is judged, and the library's delete verdict SHALL judge it against the plan's instance UUID. A skip verdict SHALL be reported as skipped with the verdict's reason and message. A proceed verdict SHALL name a delete with Foreground propagation and the verdict's UID precondition. Source: enhancement 0012 ("The library owns the whole deletion sequence but only the per-object verdict and the order for apply").

#### Scenario: An owned object is read, then deleted with Foreground propagation

- **WHEN** a Deployment step is read and the live object is OPM-managed, carries the plan's instance UUID and no adopt or keep annotation, and has UID `u1`
- **THEN** the next action deletes that Deployment with Foreground propagation and a precondition on UID `u1`

#### Scenario: A foreign object is skipped with the verdict's reason

- **WHEN** a step's live object is not OPM-managed
- **THEN** the next action is a skip with reason `not-opm-managed` and the delete verdict's message

#### Scenario: Another instance's object is skipped

- **WHEN** a step's live object carries a different, non-empty instance UUID than the plan's non-empty owner UUID
- **THEN** the next action is a skip with reason `owner-mismatch`

### Requirement: The field owner verdicts read the managed fields and perform nothing
`opm/k8s/fieldowner` SHALL judge from the live object, the rendered object and the field manager names the caller passes. It SHALL read no cluster and change neither object, and it SHALL give no action when the managed fields of the live object are absent or cannot be read, when the object does not exist, or when it is being deleted. The one exception is `fieldowner.KeepSetByHand`: a mark whose owner is not known counts as set by hand.

#### Scenario: Unreadable ownership gives no action

- **WHEN** a live object carries no managed fields that can be read
- **THEN** there is no hand-over and no key to remove
