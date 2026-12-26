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

#### Scenario: The same version is restored

- **WHEN** no live StatefulSet uses a claim for the volume, the caller says that the render is the one last applied, and the claim it mounts exists
- **THEN** there is no move, also when another labelled claim of the volume exists

#### Scenario: A claim that may not be read

- **WHEN** the caller reports a claim as forbidden
- **THEN** there is a move when the live StatefulSet shows the change of claim, or when none is live, the claim that holds the data was read and only the new one is forbidden, and it names the missing right

#### Scenario: A leftover claim beside a running app

- **WHEN** the live StatefulSet uses a claim that exists and the first copy would mount another one that exists too
- **THEN** there is a move that says the new claim exists, in either direction

#### Scenario: The applies after a finished move

- **WHEN** the live StatefulSet already uses the claim the first copy would mount, or none is live and the old claim is gone, as on a reinstall over kept claims
- **THEN** there is no move, also when the size or the number of copies changes

### Requirement: A claim the user released is known
`disks.Released` SHALL report a claim, listed in the record of an instance, that carries no instance name label: OPM stamps that label on every claim it renders, so its user took it off, and its data is not the instance's to delete.

#### Scenario: The label is taken off

- **WHEN** a listed claim no longer carries `module-instance.opmodel.dev/name`, with or without its other labels
- **THEN** it is released

#### Scenario: A claim of the instance

- **WHEN** a claim carries the instance name label
- **THEN** it is not released
