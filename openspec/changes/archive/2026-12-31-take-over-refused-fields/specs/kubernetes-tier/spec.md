## ADDED Requirements

### Requirement: A refused apply takes over a Service port or a mount that the render replaced
When the API server refused an apply because two ports of a Service need a name, because two ports of a Service have one node port, or because a list entry names something that does not exist, `opm/k8s/fieldowner` SHALL take over the held entries to which that applies, that the render does not have, and that stand in a list or a container of the render. It SHALL give no takeover for any other required value.

#### Scenario: Two Service ports without a name

- **WHEN** `kubectl` changed the only port of a Service, which has no name, and the apply of another port was refused because both need one
- **THEN** the patch moves the port that `kubectl` holds to the applying manager

#### Scenario: A fixed node port

- **WHEN** `kubectl` changed the port of a Service whose node port the render sets, and the apply was refused because the node port is there twice
- **THEN** the patch moves the port that `kubectl` holds to the applying manager

#### Scenario: Two Service ports, one with a fixed node port

- **WHEN** `kubectl` changed two ports of a Service, the render sets the node port of one of them, and the answer names only that node port
- **THEN** one patch moves both ports, unless the render repeats the name of a port itself

#### Scenario: A node port twice, and a rendered port without a name

- **WHEN** the answer names a node port that is there twice, the port of the render has no name, and another port that was added by hand stays
- **THEN** there is no takeover

#### Scenario: The host network beside host ports by hand

- **WHEN** the render has the host network and `kubectl` set a host port that is not the container port
- **THEN** there is no takeover, because the answer names only one of the wrong ports

#### Scenario: A required value that the render lacks

- **WHEN** the render has a probe without a kind, and a container was added by hand
- **THEN** there is no takeover, and the container stays

#### Scenario: A mount without its volume

- **WHEN** `kubectl` changed the path of a mount, and the next version has neither the mount nor its volume
- **THEN** the patch moves that mount
- **AND** a volume and a mount that were added by hand stay with their manager

#### Scenario: A container added by hand mounts the volume

- **WHEN** a container that was added by hand mounts the volume that the next version drops, alone or beside a mount that was changed in a container of the render
- **THEN** there is no takeover, because the apply would stay refused

### Requirement: A refused apply takes over a field that excludes a rendered one
When the API server refused an apply because an entry that the render has, or the source of a variable in it, holds two fields of which only one is allowed, the package SHALL take over the one that the render does not set, and nothing else of that entry. An empty text excludes nothing.

#### Scenario: A variable that was pointed to a Secret

- **WHEN** the render sets a value and `kubectl` set a source for the same variable, or the other way round
- **THEN** the patch moves only the field that `kubectl` set
- **AND** another variable added by hand stays with its manager

#### Scenario: A variable that is empty in the render

- **WHEN** `kubectl` set a source for a variable whose rendered value is empty, and another variable is refused
- **THEN** the source of the empty one stays with `kubectl`, because the API server allows it

#### Scenario: A variable that was moved to another source

- **WHEN** the render reads a variable from a Secret and `kubectl` made it read a ConfigMap
- **THEN** the patch moves only the ConfigMap source

#### Scenario: A volume with another source

- **WHEN** `kubectl` gave a rendered volume another kind of source, whichever of the two the answer names
- **THEN** the patch moves only that source, also when the answer says too that a mount finds no volume
- **AND** each mount of that volume that was added by hand stays, in whatever container it is

#### Scenario: A detail of a volume or a probe

- **WHEN** `kubectl` changed only a detail of a volume source or a probe kind, and the render has another one
- **THEN** the patch moves the old one, also when the answer says too that it is incomplete

#### Scenario: A probe of another kind

- **WHEN** `kubectl` gave a rendered probe another kind, whichever of the two the answer names
- **THEN** the patch moves only that kind, and another field of the probe set by hand stays with its manager

#### Scenario: Two refusals at once

- **WHEN** the port and a variable of one object were both changed, and the answer names both
- **THEN** one patch moves both

### Requirement: A value that can be meant is not taken over
The package SHALL give no takeover for a refusal that no single field explains, and for a field that the render may not have.

#### Scenario: A limit below the request

- **WHEN** a memory limit set by hand is below the request of the render
- **THEN** there is no takeover

#### Scenario: A field that is not allowed there

- **WHEN** the render sets a hook in an init container, which Kubernetes forbids, and `kubectl` changed other fields of that container
- **THEN** there is no takeover
