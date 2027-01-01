## ADDED Requirements

### Requirement: A refused apply takes over the list entry in its way
When the API server refused an apply because of a duplicate value in a list with keys, `opm/k8s/fieldowner` SHALL return a patch that moves the ownership of each colliding entry into the Apply entry of the applying manager, creating that entry when it is absent. The package SHALL also return the manager and the path of each entry it takes.

#### Scenario: A port changed with kubectl

- **WHEN** `kubectl edit` changed the port `http` of a container or of a Service, and the apply of another port of that name was refused
- **THEN** the patch moves the port that `kubectl-edit` holds to the applying manager
- **AND** the result names `kubectl-edit` and the path of the port

#### Scenario: Additions by hand stay

- **WHEN** a second port with a name of its own, a variable and a container were also added with `kubectl`
- **THEN** the managers that added them still hold them

### Requirement: Only an entry that the apply cannot remove collides
An entry SHALL count as colliding when the render does not have it, when something else than the Apply entry of the applying manager holds the entry itself, and when it has the refused field, also after the apply, at the value of a rendered entry of the same list. For a host port or a node port, the protocol and the host address after the apply SHALL be the same too.

#### Scenario: One host port for two protocols

- **WHEN** the render or `kubectl` has a TCP and a UDP port with the same host port, and the container port of the TCP one was changed with `kubectl`
- **THEN** the patch moves only the port that collides

#### Scenario: The next version changes a second port itself

- **WHEN** `kubectl` changed one port, and the render has new numbers for that port and for another one that nobody changed
- **THEN** the patch moves only the port that `kubectl` holds

#### Scenario: Another program holds a field of a second port

- **WHEN** `kubectl` changed one port, another program set a field of a second port, and the render has new numbers for both
- **THEN** the patch moves the port that `kubectl` holds, because the apply removes the other one by itself

#### Scenario: Only the applying program holds the name

- **WHEN** `kubectl` holds a second port without its name, the applying program holds that name, and the render gives the name to another port
- **THEN** the second port stays with `kubectl`, because the apply removes the name by itself

#### Scenario: A container added by hand has the host port

- **WHEN** a container added by hand has a host port that the next version wants for a container of the render
- **THEN** there is no takeover

#### Scenario: The other runtime holds the port

- **WHEN** only the other OPM runtime holds the port, and the applying one has no managed-fields entry
- **THEN** the patch gives the applying manager an Apply entry with that port, whatever managers the caller allows

### Requirement: The takeover patch holds only for the object that was read
The patch SHALL be a JSON merge patch of `metadata.managedFields` that carries the resource version and the uid of the live object. It SHALL change no other field, and the same input SHALL give the same patch.

#### Scenario: Only the ownership moves

- **WHEN** a takeover is returned
- **THEN** the patch holds the managed fields, the resource version and the uid, and nothing else

### Requirement: A takeover is refused where it would not help
The package SHALL take entries only from the managers the caller passes as OPM runtimes and from those the caller's function allows. It SHALL give no action when the package has no answer to a cause of the refusal, when the answer names more places than the package found entries for, when the render repeats the value itself, or when a manager that is not allowed holds what would be taken too.

#### Scenario: Another program changed the port

- **WHEN** a manager that is not allowed holds the colliding port, alone or beside `kubectl`
- **THEN** there is no takeover
- **AND** the same call with a function that allows every manager names that manager

#### Scenario: The module has the mistake

- **WHEN** the render itself has two ports of the same name, or a second cause of the refusal is another mistake in the render than a missing name of a Service port
- **THEN** there is no takeover

#### Scenario: Another program holds only a field of the entry

- **WHEN** `kubectl` holds the colliding port itself, and a manager that is not allowed holds only a field of it, such as the host port
- **THEN** there is no takeover, because the field would go away with the port
- **AND** the same call with a function that allows every manager names that manager

#### Scenario: A mistake that shows only in the next dry run

- **WHEN** the API server would refuse the apply for something that it checks after the refusal it gave, or the render has a Service port without a name beside its other ports
- **THEN** the takeover can be given although the apply stays refused
- **AND** the ownership has moved, and no value has changed

### Requirement: A takeover needs a refusal and an ownership it can read
The package SHALL give no takeover when the error is not a refusal that it knows, when the managed fields cannot be read, when the applying manager or the holder of a colliding entry wrote at another API version, or when the object does not exist or is being deleted.

#### Scenario: Another API version

- **WHEN** the colliding entry was written at another API version than the one that is applied
- **THEN** there is no takeover

#### Scenario: Another error

- **WHEN** the apply failed with a conflict
- **THEN** there is no takeover

### Requirement: The managers of kubectl are recognised
The package SHALL report a field manager name as one of `kubectl` when it is `kubectl` or begins with `kubectl-`.

#### Scenario: Names of kubectl commands

- **WHEN** the name is `kubectl`, `kubectl-edit` or `kubectl-client-side-apply`
- **THEN** it is recognised
- **AND** `kubectlx` and `my-kubectl` are not
