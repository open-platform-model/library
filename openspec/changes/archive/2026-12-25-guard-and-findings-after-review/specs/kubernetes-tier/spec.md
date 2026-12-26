## MODIFIED Requirements

### Requirement: A new version does not start a stateful app on an empty disk
`opm/k8s/disks` SHALL return a move for a volume of a rendered StatefulSet when the claim that holds its data exists and the first copy would mount another one, with or without a live StatefulSet and whether or not the other claim exists. It SHALL judge a volume of a claim template and one that mounts a claim the same render brings. It SHALL read no cluster and take no setting that lifts a move.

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

- **WHEN** the live StatefulSet has no claim for a volume of the render and no labelled claim of the volume is left, or no claim of the volume exists
- **THEN** there is no move for that volume

#### Scenario: The new claim exists

- **WHEN** no StatefulSet is live, and both the claim that holds the data and the claim the first copy would mount exist
- **THEN** there is a move that says the new claim exists

#### Scenario: A claim the module manages by hand

- **WHEN** a volume of the render mounts a claim that the render does not bring
- **THEN** there is no move for that volume

#### Scenario: A claim that may not be read

- **WHEN** the caller reports a claim as forbidden
- **THEN** there is a move when the live StatefulSet shows the change of claim, or when none is live, the claim that holds the data was read and only the new one is forbidden, and it names the missing right

#### Scenario: A leftover claim beside a running app

- **WHEN** the live StatefulSet uses a claim that exists and the first copy would mount another one that exists too
- **THEN** there is a move that says the new claim exists, in either direction

#### Scenario: The applies after a finished move

- **WHEN** the live StatefulSet already uses the claim the first copy would mount, or none is live and the old claim is gone, as on a reinstall over kept claims
- **THEN** there is no move, also when the size or the number of copies changes

### Requirement: The claim that holds the data is found
For a volume of a live StatefulSet, the claim that holds the data SHALL be the one that StatefulSet uses. With none, or when that StatefulSet lacks the volume, it SHALL be a claim with the instance label that the new version mounts for no volume: one with the name of the claim template for the first copy, one with the catalog 4 name and no volume label, or one with the component and volume labels. A claim of another copy of the StatefulSet SHALL never count. The volume SHALL be matched by its name and by the volume label of the claim the render brings.

#### Scenario: Only the claim of another copy is left

- **WHEN** no StatefulSet is live and only the claim of a second copy exists
- **THEN** there is no move

#### Scenario: A claim without the instance label

- **WHEN** no StatefulSet is live and only a claim without the instance label has the name of the claim of the first copy
- **THEN** there is no move

#### Scenario: A volume that is switched on again

- **WHEN** the live StatefulSet lacks a volume whose labelled claim was kept, and the first copy would mount another claim
- **THEN** there is a move from the kept claim

#### Scenario: A claim of another volume

- **WHEN** a kept claim has the name or the label of a volume, and the render mounts it for another volume
- **THEN** there is no move from that claim

#### Scenario: A pod volume named apart from its claim

- **WHEN** a render brings a claim labelled `data` and mounts it as `storage`, and the data is on the claim of a template `data`
- **THEN** there is a move from that claim

### Requirement: The refusal names the data and the way out
`disks.Message` SHALL name, for each move, the app, the volume, the claim that holds the data and the claim the new version would mount, and point to the docs page "Move to catalog 5". It SHALL end with the delete commands, one line for each claim that carries the instance label, after saying that the data goes with them, and SHALL give no delete command for another claim. Where the running StatefulSet uses a claim, its line SHALL delete the StatefulSet first.

#### Scenario: A running app

- **WHEN** a move comes from the live StatefulSet
- **THEN** the message ends with the command that deletes the StatefulSet and then the command that deletes the claim

#### Scenario: The new claim is there already

- **WHEN** a move says the new claim exists
- **THEN** the message says that the app runs on the old claim and that nobody checked the other one, and it neither calls that claim empty nor says to delete it

#### Scenario: Two disks and no StatefulSet

- **WHEN** no StatefulSet is live and both claims exist and carry the instance label
- **THEN** the message also gives the command that takes the instance label from the old claim

#### Scenario: A claim that is not the instance's

- **WHEN** the claim that holds the data does not carry the instance label
- **THEN** the message names it and gives no command that deletes it
- **AND** where it says that the StatefulSet can be deleted, it says that the data stays on that claim and the app starts without it

## ADDED Requirements

### Requirement: A claim the user released is known
`disks.Released` SHALL report a claim that carries the instance identity label and no instance name label: OPM rendered it and its user took the label off, so its data is not the instance's to delete.

#### Scenario: The label is taken off

- **WHEN** a claim OPM rendered no longer carries `module-instance.opmodel.dev/name`
- **THEN** it is released

#### Scenario: A claim of the instance

- **WHEN** a claim carries both labels, or neither
- **THEN** it is not released
