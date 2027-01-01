# Delta for the Kubernetes tier

## MODIFIED Requirements

### Requirement: The field owner verdicts read the managed fields and perform nothing
`opm/k8s/fieldowner` SHALL judge from the live object, the rendered object and the field manager names the caller passes. It SHALL read no cluster and change neither object. It SHALL give no action when the object does not exist, or when it is being deleted. It SHALL give no action either when the managed fields of the live object are absent or cannot be read, except for the fields that an object names as unmanaged, which then keep the live value.

#### Scenario: Unreadable ownership gives no action

- **WHEN** a live object carries no managed fields that can be read
- **THEN** there is no hand-over and no key to remove

## ADDED Requirements

### Requirement: An object names the fields that OPM leaves alone
The annotation `opmodel.dev/unmanaged-fields` SHALL name fields of its object, one in each line. `opm/k8s/labels` SHALL hold its key. When the render has the annotation, also an empty one, its value SHALL count, and else the value of the live object, unless only the passed field managers hold the annotation there.

#### Scenario: The annotation stands on the live object

- **WHEN** a user set the annotation on the live object and the render has none
- **THEN** the named fields are left alone

#### Scenario: The module sets the annotation

- **WHEN** the render and the live object have different annotations
- **THEN** only the fields that the render names are left alone

#### Scenario: The module drops its annotation

- **WHEN** the render has no annotation, and only an OPM manager holds the one of the live object
- **THEN** what to apply is the rendered object itself

#### Scenario: Nothing is named

- **WHEN** neither has the annotation, or the object does not exist yet
- **THEN** what to apply is the rendered object itself

### Requirement: A named field keeps the value of the cluster
`opm/k8s/fieldowner` SHALL return an object to apply after which each named field has the value of the live object, over any number of applies. Every other field SHALL be as rendered. The result SHALL hold also after the frontend took over what `kubectl` holds.

#### Scenario: Three fields edited by hand

- **WHEN** the count, the image and a memory limit were edited, a variable too, and the annotation names the first three
- **THEN** the object to apply has the three live values and the rendered variable

#### Scenario: Another container stands in front

- **WHEN** another program put a container before the one that a line names
- **THEN** the named container keeps its live image

#### Scenario: A named entry that the module does not have

- **WHEN** a line names a variable that `kubectl` added
- **THEN** the object to apply has that variable with its live value

#### Scenario: The place of an entry that was added by hand

- **WHEN** a line names a container that `kubectl` put in front of the one of the module
- **THEN** the object to apply has it in front too

#### Scenario: The module drops the entry around a named field

- **WHEN** a line names the image of a container that OPM alone holds and that a new version of the module no longer has
- **THEN** the object to apply does not have that container, and the field is returned as different

#### Scenario: A field that was removed by hand

- **WHEN** the live object lacks a named field that the render has
- **THEN** the object to apply lacks it too

#### Scenario: The list entry is new

- **WHEN** a line names the image of a container that the live object does not have yet
- **THEN** the object to apply has the image of the render

#### Scenario: A list that is empty

- **WHEN** a named list is empty or absent in the live object
- **THEN** the object to apply adds no entry to it

#### Scenario: A key of a Secret

- **WHEN** a line names a key that the render has under `stringData`
- **THEN** the object to apply has the live value of that key under `data` and the key no longer under `stringData`

### Requirement: A field that another program holds is left out
The object to apply SHALL lack a named field, or the part of it, that a field manager other than the passed ones and those of `kubectl` holds, and SHALL keep the keys that name a list entry. A named key of a map that is owned as a whole SHALL keep its live value when the render has another key of that map. Where the managed fields cannot be read, the object to apply SHALL have the live value.

#### Scenario: The other program applies again

- **WHEN** another program holds a named field through server-side apply, and OPM applies the returned object
- **THEN** the value stays, and a later apply of that program meets no conflict

#### Scenario: Another program takes the field over later

- **WHEN** OPM alone held a named field, and another program takes it over between two applies
- **THEN** the value of that program is there after each of the next two applies

#### Scenario: One key of a map that is owned as a whole

- **WHEN** another program applied a node selector, a line names one key of it, and the render has no other key
- **THEN** the object to apply has no node selector

#### Scenario: The render has another key of that map

- **WHEN** another program applied a node selector, a line names one key of it, and the render has another key
- **THEN** the object to apply has the named key with its live value beside the other key

#### Scenario: The ownership is not known

- **WHEN** the managed fields are missing, cannot be read or are of another API version
- **THEN** the object to apply has the live value

### Requirement: A field is written as Kubernetes prints it in a conflict
A line SHALL be read in the form that the API server writes in a conflict, also with the dash that `kubectl` prints before it. The keys of a list entry SHALL match in any order, and a key that the render leaves out SHALL be read from the managed fields or as the default protocol. A missing first dot SHALL make no difference.

#### Scenario: Lines copied from kubectl

- **WHEN** the lines of a conflict that `kubectl apply --server-side` printed are the value of the annotation
- **THEN** each of them names its field

#### Scenario: The keys stand in another order

- **WHEN** a line names a port as `[protocol="TCP",containerPort=80]` and the render has no protocol
- **THEN** it names that port

#### Scenario: A key with dots and slashes

- **WHEN** a line names `.metadata.annotations.example.com/a.b`
- **THEN** it names the annotation `example.com/a.b`

### Requirement: A line that cannot be followed is reported and stops nothing
The verdict SHALL return each line, as it was written, that names no field of the live or the rendered object, that is a position or a JSON pointer, that has more than one meaning, or that names a field which no apply may set, such as `.status` or `.metadata.resourceVersion`. When the live object has another API version than the render, it SHALL return every line. All other lines SHALL still count.

#### Scenario: A typing error

- **WHEN** one line is `.spec.replcas` and another is `.spec.replicas`
- **THEN** the first is returned as not found, and the count is left alone

#### Scenario: Two entries match

- **WHEN** a line names an entry by a key that two entries have
- **THEN** the line is returned as not found, and the object to apply is as rendered

### Requirement: The fields that differ are named without a value
The verdict SHALL return each named field whose live value is not the one of the render, once, in the form of Kubernetes, and never a value. A value that the API server filled in and that no manager holds SHALL be no difference, and neither SHALL an amount that is written in another way.

#### Scenario: One of two fields differs

- **WHEN** two fields are named, and only the count is not the one of the module
- **THEN** only `.spec.replicas` is returned

#### Scenario: Kubernetes filled in a default

- **WHEN** a line names a port whose protocol the render leaves out
- **THEN** it is not returned as different

#### Scenario: The same amount in other words

- **WHEN** a line names a CPU request that is `1` in the live object and `1000m` in the render
- **THEN** it is not returned as different

### Requirement: OPM writes no mark that the module does not set
The object to apply SHALL have no annotation that begins with `opmodel.dev/` and that only a user set, also when a line names it or all annotations.

#### Scenario: A mark is named

- **WHEN** a user set an annotation that begins with `opmodel.dev/`, and a line names it
- **THEN** the object to apply does not have it
