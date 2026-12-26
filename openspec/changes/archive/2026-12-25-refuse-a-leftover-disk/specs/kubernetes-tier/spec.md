## MODIFIED Requirements

### Requirement: A new version does not start a stateful app on an empty disk
`opm/k8s/disks` SHALL return a move for a volume of a rendered StatefulSet when the claim that holds its data exists and the first copy would mount another one. With a live StatefulSet it SHALL do so whether or not the other claim exists, and with none only when it does not. It SHALL judge a volume of a claim template and one that mounts a claim the same render brings. It SHALL read no cluster and take no setting that lifts a move.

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

- **WHEN** no StatefulSet is live and the claim the first copy would mount exists and is not being deleted
- **THEN** there is no move, also when a claim of the old form exists beside it

#### Scenario: A claim the module manages by hand

- **WHEN** a volume of the render mounts a claim that the render does not bring
- **THEN** there is no move for that volume

#### Scenario: A claim that may not be read

- **WHEN** the caller reports a claim as forbidden
- **THEN** there is a move only when the live StatefulSet shows the change of claim, and it names the missing right

#### Scenario: A leftover claim beside a running app

- **WHEN** the live StatefulSet uses a claim that exists and the first copy would mount another one that exists too
- **THEN** there is a move that says the new claim exists, in either direction

#### Scenario: The applies after a finished move

- **WHEN** the live StatefulSet already uses the claim the first copy would mount, also by a claim template with a pod volume of the same name, and the size or the number of copies changes
- **THEN** there is no move

### Requirement: The refusal names the data and the way out
`disks.Message` SHALL name, for each move, the app, the volume, the claim that holds the data and the claim the new version would mount, then point to the docs page "Move to catalog 5", and end with the commands that delete the old claims, after saying that the data goes with them. Where the running StatefulSet uses a claim, the commands SHALL delete the StatefulSet first.

#### Scenario: A running app

- **WHEN** a move comes from the live StatefulSet
- **THEN** the message ends with the command that deletes the StatefulSet and then the command that deletes the claim

#### Scenario: The new claim is there already

- **WHEN** a move says the new claim exists
- **THEN** the message says that the app runs on the old claim and that nobody checked the other one, and it neither calls that claim empty nor says to delete it
