## ADDED Requirements

### Requirement: A new version does not start a stateful app on an empty disk
`opm/k8s/disks` SHALL return a move for a volume of a rendered StatefulSet when the claim that holds its data exists, the claim the first copy would mount does not, and the two differ. It SHALL judge a volume of a claim template and one that mounts a claim the same render brings. It SHALL read no cluster and take no setting that lifts a move.

#### Scenario: A mounted claim becomes a claim template

- **WHEN** a render has a claim template where the live StatefulSet mounts a claim that exists, and the claim of the first copy does not exist
- **THEN** there is a move from the mounted claim to the claim of the first copy

#### Scenario: A claim template becomes a mounted claim

- **WHEN** a render mounts a claim it brings, which does not exist, where the live StatefulSet has a claim template whose first claim exists
- **THEN** there is a move from the claim of the first copy to the rendered claim

#### Scenario: The StatefulSet is gone and the claim is left

- **WHEN** no StatefulSet is live, a claim of the volume exists and the claim the first copy would mount does not
- **THEN** there is a move from that claim

#### Scenario: A volume that is new in the app

- **WHEN** the live StatefulSet has no claim for a volume of the render, or no claim of the volume exists
- **THEN** there is no move for that volume

#### Scenario: The new claim exists

- **WHEN** the claim the first copy would mount exists and is not being deleted
- **THEN** there is no move, also when a claim of the old form exists beside it

#### Scenario: A claim the module manages by hand

- **WHEN** a volume of the render mounts a claim that the render does not bring
- **THEN** there is no move for that volume

#### Scenario: A claim that may not be read

- **WHEN** the caller reports a claim as forbidden
- **THEN** there is a move only when the live StatefulSet shows the change of claim, and it names the missing right

### Requirement: The claim that holds the data is found
For a volume of a live StatefulSet, the claim that holds the data SHALL be the one that StatefulSet uses. With no live StatefulSet it SHALL be a claim with the name of the claim template for the first copy, a claim with the catalog 4 name and no volume label, or a claim with the instance, component and volume labels. A claim of another copy SHALL never count.

#### Scenario: Only the claim of another copy is left

- **WHEN** no StatefulSet is live and only the claim of a second copy exists
- **THEN** there is no move

### Requirement: The label vocabulary names the component and the volume
`opm/k8s/labels` SHALL declare `app.kubernetes.io/name` and `volume.opmodel.dev/name`, the keys by which the claims of a component and a volume are found.

#### Scenario: The keys are the fixed literals

- **WHEN** a test reads the two constants
- **THEN** they are `app.kubernetes.io/name` and `volume.opmodel.dev/name`

### Requirement: The claims to read by name are listed
`disks.ClaimNames` SHALL list, for each volume the guard judges, the claim the first copy would mount and each claim that could hold the data by its name alone.

#### Scenario: A claim without labels

- **WHEN** the live StatefulSet mounts a claim that carries no instance label
- **THEN** that claim is among the names

### Requirement: The refusal names the data and the way out
`disks.Message` SHALL name, for each move, the app, the volume, the claim that holds the data and the claim that would start empty, then point to the docs page "Move to catalog 5", and end with the commands that delete the old claims, after saying that the data goes with them. Where the running StatefulSet uses a claim, the commands SHALL delete the StatefulSet first.

#### Scenario: A running app

- **WHEN** a move comes from the live StatefulSet
- **THEN** the message ends with the command that deletes the StatefulSet and then the command that deletes the claim
