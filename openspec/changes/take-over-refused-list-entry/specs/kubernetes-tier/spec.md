## ADDED Requirements

### Requirement: A refused apply takes over the list entry in its way
When the API server refused an apply because of a duplicate value in a list with keys, `opm/k8s/fieldowner` SHALL return a patch that moves the ownership of each colliding entry into the Apply entry of the applying manager, creating that entry when it is absent. An entry collides when the render does not have it, a manager holds it, and it has the refused field at the value of a rendered entry. The package SHALL also return the manager and the path of each entry it takes.

#### Scenario: A port changed with kubectl

- **WHEN** `kubectl edit` changed the port `http` of a container or of a Service, and the apply of another port of that name was refused
- **THEN** the patch moves the port that `kubectl-edit` holds to the applying manager
- **AND** the result names `kubectl-edit` and the path of the port

#### Scenario: Additions by hand stay

- **WHEN** a second port with a name of its own, a variable and a container were also added with `kubectl`
- **THEN** the managers that added them still hold them

#### Scenario: The other runtime holds the port

- **WHEN** only the other OPM runtime holds the port, and the applying one has no managed-fields entry
- **THEN** the patch gives the applying manager an Apply entry with that port, whatever managers the caller allows

### Requirement: The takeover patch holds only for the object that was read
The patch SHALL be a JSON merge patch of `metadata.managedFields` that carries the resource version and the uid of the live object. It SHALL change no other field, and the same input SHALL give the same patch.

#### Scenario: Only the ownership moves

- **WHEN** a takeover is returned
- **THEN** the patch holds the managed fields, the resource version and the uid, and nothing else

### Requirement: A takeover is refused where it would not help
The package SHALL take entries only from the managers the caller passes as OPM runtimes and from those the caller's function allows. It SHALL give no action when the package has no answer to a cause of the refusal, when the render repeats the value itself, or when a manager that is not allowed holds what would be taken too.

#### Scenario: Another program changed the port

- **WHEN** a manager that is not allowed holds the colliding port, alone or beside `kubectl`
- **THEN** there is no takeover
- **AND** the same call with a function that allows every manager names that manager

#### Scenario: The module has the mistake

- **WHEN** the render itself has two ports of the same name, or a second cause of the refusal is a mistake in the render
- **THEN** there is no takeover

### Requirement: A takeover needs a refusal and an ownership it can read
The package SHALL give no takeover when the error is not the refusal of an invalid object, when the managed fields cannot be read, when the applying manager or the holder of a colliding entry wrote at another API version, or when the object does not exist or is being deleted.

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
