## ADDED Requirements

### Requirement: The render on core 1 was compared with the render before the move
The render of the flow fixture (`testdata/modules/web_app` on `modules/opm_platform`, with a synthesized instance) SHALL have been compared between the kernel before the move (core 2.0.0-beta.4, catalog 4.8.0) and the kernel after it (core 1.2.0, a catalog built on core 1). The rendered objects SHALL be equal byte for byte. The comparison SHALL live in the archive of the change as the record, made on a trial of the move and again on the built branch.

#### Scenario: The record shows equal bytes on the built branch

- **WHEN** the record of the comparison in the change is read
- **THEN** it names the two kernels, the fixture and one sha256 for the rendered objects of both, for the trial and for the built branch
