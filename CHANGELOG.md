# Changelog

## [1.9.0](https://github.com/open-platform-model/library/compare/v1.8.0...v1.9.0) (2027-01-02)


### Features

* **k8s:** say when an object failed, and leave named fields alone ([#333](https://github.com/open-platform-model/library/issues/333)) ([2f6decd](https://github.com/open-platform-model/library/commit/2f6decd609ceaef80e1ea002b3d3df22816cf489))

## [1.8.0](https://github.com/open-platform-model/library/compare/v1.7.0...v1.8.0) (2027-01-01)


### Features

* **k8s:** read the suspend and prune marks of a namespace ([#329](https://github.com/open-platform-model/library/issues/329)) ([8762c00](https://github.com/open-platform-model/library/commit/8762c0009a7ac47d921705a068d44d55a5b7c742))

## [1.7.0](https://github.com/open-platform-model/library/compare/v1.6.1...v1.7.0) (2027-01-01)


### Features

* **k8s:** keep an object that is marked with opmodel.dev/keep ([#328](https://github.com/open-platform-model/library/issues/328)) ([2345345](https://github.com/open-platform-model/library/commit/2345345a93c9e8b0b282fcb1a18471c1e118c1fb))

## [1.6.1](https://github.com/open-platform-model/library/compare/v1.6.0...v1.6.1) (2026-12-31)


### Bug Fixes

* **k8s:** let an apply through that is refused because of a changed list entry ([#327](https://github.com/open-platform-model/library/issues/327)) ([1f8036b](https://github.com/open-platform-model/library/commit/1f8036ba81126e3bc430fe21b573de28c82e9163))

## [1.6.0](https://github.com/open-platform-model/library/compare/v1.5.0...v1.6.0) (2026-12-26)


### Features

* **release:** share the version number of the cli and the controller ([#324](https://github.com/open-platform-model/library/issues/324)) ([cc3a058](https://github.com/open-platform-model/library/commit/cc3a0585a7e797217eb41ef1d301df61e952c9a3))

## [1.5.0](https://github.com/open-platform-model/library/compare/v1.4.0...v1.5.0) (2026-12-26)


### Features

* **k8s:** refuse a new version that leaves the data on another disk ([#320](https://github.com/open-platform-model/library/issues/320)) ([06fae55](https://github.com/open-platform-model/library/commit/06fae55baa7d4d9122276c2a1dbad88bdca0485f))


### Bug Fixes

* **k8s:** let the last version come back beside a leftover disk ([#322](https://github.com/open-platform-model/library/issues/322)) ([4963ba0](https://github.com/open-platform-model/library/commit/4963ba03b3b1797aba724de7d767489427747162))

## [1.4.0](https://github.com/open-platform-model/library/compare/v1.3.1...v1.4.0) (2026-12-25)


### Features

* **k8s:** judge replica hand-over, removed secret keys and finished jobs ([#317](https://github.com/open-platform-model/library/issues/317)) ([e160cf9](https://github.com/open-platform-model/library/commit/e160cf98fabbc4df2be467b6958a5c8ab781d7f2))

## [1.3.1](https://github.com/open-platform-model/library/compare/v1.3.0...v1.3.1) (2026-12-24)


### Bug Fixes

* **errors:** hide mistyped secrets and name the failed module ([#316](https://github.com/open-platform-model/library/issues/316)) ([df2a3b1](https://github.com/open-platform-model/library/commit/df2a3b1b609cf13b2b0710d0b5fb7e12fd458743))
* **errors:** say what a registry really answered ([#314](https://github.com/open-platform-model/library/issues/314)) ([f22ccde](https://github.com/open-platform-model/library/commit/f22ccde8ffa31f9c36c28b14b75ea8070e33abac))

## [1.3.0](https://github.com/open-platform-model/library/compare/v1.2.0...v1.3.0) (2026-12-24)


### Features

* **errors:** explain kernel errors in the user's words ([#312](https://github.com/open-platform-model/library/issues/312)) ([4512516](https://github.com/open-platform-model/library/commit/4512516451e4caaa7a7820e4d4460a86095eaf07))

## [1.2.0](https://github.com/open-platform-model/library/compare/v1.1.0...v1.2.0) (2026-12-24)


### Features

* **kernel:** limit the wait for a silent registry ([#310](https://github.com/open-platform-model/library/issues/310)) ([a0192a4](https://github.com/open-platform-model/library/commit/a0192a4a478e64c62432b2f433f314406f14f1e7))
* **kernel:** read JSON and YAML values files ([#309](https://github.com/open-platform-model/library/issues/309)) ([9f6783c](https://github.com/open-platform-model/library/commit/9f6783cc66b2ea1783df811a2476fe9f50c047d3))

## [1.1.0](https://github.com/open-platform-model/library/compare/v1.0.2...v1.1.0) (2026-12-24)


### Features

* **registration:** judge a transformer claim in the library ([#306](https://github.com/open-platform-model/library/issues/306)) ([f2b78ac](https://github.com/open-platform-model/library/commit/f2b78ac0a7268f40be25fc9a1a5f50d006a74466))

## [1.0.2](https://github.com/open-platform-model/library/compare/v1.0.1...v1.0.2) (2026-12-24)


### Bug Fixes

* **loader:** carry embedded data files in the overlay ([#304](https://github.com/open-platform-model/library/issues/304)) ([0d81de7](https://github.com/open-platform-model/library/commit/0d81de7180b9952d436c7a44f9fc97bc85fce541))

## [1.0.1](https://github.com/open-platform-model/library/compare/v1.0.0...v1.0.1) (2026-12-23)


### Bug Fixes

* **errors:** name the failed field in a transform error ([#298](https://github.com/open-platform-model/library/issues/298)) ([c389a99](https://github.com/open-platform-model/library/commit/c389a994b06a14adcf1b70ec11fadd1a6db64d59))
* **kernel:** quote a values field named try ([#296](https://github.com/open-platform-model/library/issues/296)) ([be27917](https://github.com/open-platform-model/library/commit/be27917608a4206ce1daeed1460e004ab1d66da2))

## [1.0.0](https://github.com/open-platform-model/library/compare/v1.0.0-beta.15...v1.0.0) (2026-12-21)


### Features

* release library 1.0.0 ([#291](https://github.com/open-platform-model/library/issues/291)) ([1bebf5b](https://github.com/open-platform-model/library/commit/1bebf5b9fc937c6cca6b61a38faa8d4f95ff8443))

## [1.0.0-beta.15](https://github.com/open-platform-model/library/compare/v1.0.0-beta.14...v1.0.0-beta.15) (2026-12-18)


### ⚠ BREAKING CHANGES

* **kernel:** opm/errors no longer exports CatalogCoreMismatchError, and Kernel.Render no longer explains a failed pair with it. Kernel.AcquirePlatformFromDir now refuses a platform whose module or enabled catalog is on another core major than the kernel, and returns CoreMajorMismatchError. Kernel.Render returns the same error before staging, for a platform built by hand. A caller that matched CatalogCoreMismatchError on a render error matches CoreMajorMismatchError on the error of AcquirePlatformFromDir or Render.

### Features

* **kernel:** refuse a platform on another core major at acquire ([#284](https://github.com/open-platform-model/library/issues/284)) ([4838224](https://github.com/open-platform-model/library/commit/483822402b99223334a7733e134f3237908f6b17))

## [1.0.0-beta.14](https://github.com/open-platform-model/library/compare/v1.0.0-beta.13...v1.0.0-beta.14) (2026-12-16)


### Features

* **kernel:** name a core major mismatch in a failed render ([#277](https://github.com/open-platform-model/library/issues/277)) ([5c92fa5](https://github.com/open-platform-model/library/commit/5c92fa549896978c493f9887bd61b1811cea5992))

## [1.0.0-beta.13](https://github.com/open-platform-model/library/compare/v1.0.0-beta.12...v1.0.0-beta.13) (2026-12-14)


### ⚠ BREAKING CHANGES

* **kernel:** Kernel.ValidateConfigDetailed returns only an error and no longer returns the merged CUE value. At each call, remove the first result: write err := k.ValidateConfigDetailed(schema, sources). The values that the method refuses and its errors are unchanged, and a call with no values still returns nil. A caller that needs the merged values reads Instance.Values() of the instance that it builds.

### Features

* **kernel:** return only an error from ValidateConfigDetailed ([#275](https://github.com/open-platform-model/library/issues/275)) ([4dd8091](https://github.com/open-platform-model/library/commit/4dd809159eb36cf18a98943e4fb17af167752a8c))

## [1.0.0-beta.12](https://github.com/open-platform-model/library/compare/v1.0.0-beta.11...v1.0.0-beta.12) (2026-12-14)


### ⚠ BREAKING CHANGES

* **kernel:** the render output holds no CUE value. kernel.Compiled.Value is replaced by kernel.Compiled.JSON, the JSON of the object as CUE exports it. In opm/k8s/object, Resource, NewResource and Resources are removed: pass RenderResult.Compiled to Export and read each object from Exported.Object and Exported.JSON. ExportStep, ExportMarshal, ExportDecode and ExportError.Step are removed, and ExportError.Resource is replaced by ExportError.Component and ExportError.Transformer. An output that CUE cannot export to JSON now fails Render with a transform error. A kernel.Compiled value is no longer comparable with ==, because it holds a byte slice; a pointer to one still is.

### Features

* **kernel:** return each rendered object as JSON bytes ([#273](https://github.com/open-platform-model/library/issues/273)) ([442dc50](https://github.com/open-platform-model/library/commit/442dc509163710ae2fa5f9423759f87f508686bf))

## [1.0.0-beta.11](https://github.com/open-platform-model/library/compare/v1.0.0-beta.10...v1.0.0-beta.11) (2026-12-14)


### ⚠ BREAKING CHANGES

* **schema:** the kernel builds on opmodel.dev/core at major 1. schema.DefaultSchemaModule is "opmodel.dev/core@v1.2.0" (was "opmodel.dev/core@v2.0.0-beta.4") and platformmodule.CorePath is "opmodel.dev/core@v1". Each generated platform module and each synthesized instance is on core major 1. schema.ProvidedBySince and schema.ProvidesSince are "1.2.0", and PlatformCoreTooOldError names release 1.2.0. Core 1.2.0 holds the same schema as core 2.0.0-beta.4, so no definition changes. To migrate: first, pin a catalog that is built on core 1, opmodel.dev/catalogs/opm at v4.9.0 or later, in every platform and module; a render with catalog 4.8.0 or older fails in a transformer with "output is not concrete". Second, give every module opmodel.dev/core at major 1 in its dependency list, through its own imports or through a catalog on core 1; without it SynthesizeInstance fails with "cannot find module providing package". Third, move a platform module that imports core to opmodel.dev/core at major 1, version v1.2.0. Fourth, a consumer that passes its own schema.OCILoader names a core 1 release.

### Features

* **schema:** build the kernel on core 1.2.0 ([#272](https://github.com/open-platform-model/library/issues/272)) ([84ed23e](https://github.com/open-platform-model/library/commit/84ed23eb8f7fb4b0ed3f9cf254d20a52cdc4ea7a))


### Bug Fixes

* **deps:** bump k8s.io/apimachinery to v0.37.1 and refresh pins ([#250](https://github.com/open-platform-model/library/issues/250)) ([e16060f](https://github.com/open-platform-model/library/commit/e16060f526360e64d5205a26ddbd6e48c6863107))

## [1.0.0-beta.10](https://github.com/open-platform-model/library/compare/v1.0.0-beta.9...v1.0.0-beta.10) (2026-10-21)


### Bug Fixes

* **deps:** bump golang.org/x/net to v0.61.0 ([#235](https://github.com/open-platform-model/library/issues/235)) ([12a7a20](https://github.com/open-platform-model/library/commit/12a7a20f054d0bd5d5ffef05153d89fb25b8edc9))

## [1.0.0-beta.9](https://github.com/open-platform-model/library/compare/v1.0.0-beta.8...v1.0.0-beta.9) (2026-10-09)


### ⚠ BREAKING CHANGES

* remove the install admission and the deprecated surface shims ([#228](https://github.com/open-platform-model/library/issues/228))

### Features

* remove the install admission and the deprecated surface shims ([#228](https://github.com/open-platform-model/library/issues/228)) ([41c2f1c](https://github.com/open-platform-model/library/commit/41c2f1cc9f70d7e222f2d722c218f556ed89042a))

## [1.0.0-beta.8](https://github.com/open-platform-model/library/compare/v1.0.0-beta.7...v1.0.0-beta.8) (2026-10-08)


### ⚠ BREAKING CHANGES

* tidy the public surface before v1.0.0 ([#223](https://github.com/open-platform-model/library/issues/223))

### Features

* tidy the public surface before v1.0.0 ([#223](https://github.com/open-platform-model/library/issues/223)) ([d21adc9](https://github.com/open-platform-model/library/commit/d21adc95d087daf2daa3612ae9b789aba1d2c624))


### Bug Fixes

* **errors:** classify a token endpoint refusal by its status ([#222](https://github.com/open-platform-model/library/issues/222)) ([c81e7fd](https://github.com/open-platform-model/library/commit/c81e7fd39c5aedcb0cc09839b53f90ec9f768c21))
* **kernel:** name every unset required config value ([#227](https://github.com/open-platform-model/library/issues/227)) ([0cef88f](https://github.com/open-platform-model/library/commit/0cef88f0891ae2a228c0ee60a653951e1ec681e1))

## [1.0.0-beta.7](https://github.com/open-platform-model/library/compare/v1.0.0-beta.6...v1.0.0-beta.7) (2026-10-05)


### ⚠ BREAKING CHANGES

* **k8s:** ownership.CanApply now refuses as adopted-elsewhere an inventoried object whose opmodel.dev/adopt annotation names another instance; refuses as adopted-elsewhere an object outside the inventory whose annotation names another instance (including an admitted one); and reports an object outside the inventory whose annotation equals its UUID label as adopted-elsewhere instead of other-instance. ownership.CanDelete (and so the lifecycle deletion plan) skips as adopted-elsewhere an object whose annotation names another instance. A frontend must never fail the apply on any adopted-elsewhere refusal; it drops an inventoried one from the next inventory it records, keeps applying the instance's other objects, and never deletes it.
* **kernel:** SynthesizeInstance and AcquireInstanceFromDir now refuse an instance whose values leave a required #config value unset (a field declared foo!, or a bare type such as string or _ with no default), even when no component reads it. The same holds for a value whose default disagrees with the #config default. In the cli this affects instance-directory renders, path arguments to opm instance commands (a name or UUID still works), and module renders that use debugValues without -f. To migrate, set the value, give the #config field a default, or mark it optional with ?.
* **k8s:** thirteen `opm/k8s/object` Weight constants change value to agree with Flux's staged apply: WeightClusterRoleBinding 5 -> 7, WeightStorageClass 20 -> 6, WeightCronJob 110 -> 105, WeightPDB 200 -> 108, WeightWebhook 500 -> 2000; WeightPersistentVolume 20, WeightPVC 20, WeightDaemonSet 100, WeightJob 110, WeightIngress 150, WeightNetworkPolicy 150, WeightHPA 200 and WeightVPA 200 -> 1000. New: WeightClass 6, WeightResourceQuota 8, WeightLimitRange 60. Moved kinds: webhook configurations after custom resources; StorageClass, PriorityClass, RuntimeClass, IngressClass, GatewayClass, ClusterClass, VolumeSnapshotClass and any *Class kind right after ClusterRoles, then ClusterRoleBinding; ResourceQuota before ServiceAccounts; LimitRange before Deployments; CronJob and PodDisruptionBudget right after StatefulSets; PersistentVolume, PersistentVolumeClaim, DaemonSet, ReplicaSet, Job, Ingress, NetworkPolicy and the autoscalers with custom resources; CustomResourceDefinition, Namespace or ClusterRole outside their canonical group with the class kinds. The cli's apply, prune and delete order changes when it takes this release (delete is the reverse).

### Features

* **errors:** type author-defect resolution failures as ResolutionError ([#218](https://github.com/open-platform-model/library/issues/218)) ([a0c49ec](https://github.com/open-platform-model/library/commit/a0c49ec82770a163a23118ce0e51c82232b8b93a))
* **k8s:** add opm/k8s/lifecycle with the deletion plan, its transition and the hold verdict ([#209](https://github.com/open-platform-model/library/issues/209)) ([84b71ac](https://github.com/open-platform-model/library/commit/84b71ac200b91743865c2439e8204d9c6aad2b38))
* **k8s:** order kinds the way Flux applies them ([#214](https://github.com/open-platform-model/library/issues/214)) ([88afdfb](https://github.com/open-platform-model/library/commit/88afdfbb1e9c3d9aff88be3259a8bd8e7f8eb575))
* **k8s:** refuse an object another instance adopted ([#220](https://github.com/open-platform-model/library/issues/220)) ([b3ed767](https://github.com/open-platform-model/library/commit/b3ed767e4423d0a4df382fa2df161e7ed487b818))
* **kernel:** refuse an instance that leaves a required config value unset ([#217](https://github.com/open-platform-model/library/issues/217)) ([3396759](https://github.com/open-platform-model/library/commit/3396759e87866bacbcb7039957c7313ebc2ecb62))
* **platform:** decode the core floor and contract inventory at construction ([#208](https://github.com/open-platform-model/library/issues/208)) ([f6b29e0](https://github.com/open-platform-model/library/commit/f6b29e0f82621727d99760dc246be305a80c9925))


### Bug Fixes

* **loader:** refuse an acquire whose synthetic root exists on disk ([#213](https://github.com/open-platform-model/library/issues/213)) ([af2bf84](https://github.com/open-platform-model/library/commit/af2bf84b627c53fcb0892864c93a0e6e251c7c81))


### Code Refactoring

* **render:** stage the render module in memory and share one registry client per kernel ([#212](https://github.com/open-platform-model/library/issues/212)) ([9404209](https://github.com/open-platform-model/library/commit/9404209a968afbf7a465319eb5d200c1b1f42ac3))

## [1.0.0-beta.6](https://github.com/open-platform-model/library/compare/v1.0.0-beta.5...v1.0.0-beta.6) (2026-10-05)


### Features

* **k8s:** add opm/k8s/ownership with the apply and delete verdicts ([#202](https://github.com/open-platform-model/library/issues/202)) ([b008be8](https://github.com/open-platform-model/library/commit/b008be8d8cce270b80b6fab2a249a4149d2aa6f6))
* **k8s:** add the opm/k8s/health readiness evaluator ([#199](https://github.com/open-platform-model/library/issues/199)) ([f419d1c](https://github.com/open-platform-model/library/commit/f419d1c0ce315d055fc0e4feb0abf5811f8484eb))
* **k8s:** add the opm/k8s/inventory package ([#203](https://github.com/open-platform-model/library/issues/203)) ([9f5ddc9](https://github.com/open-platform-model/library/commit/9f5ddc9e8af7be24f8fa676be880ef0dde6fed99))
* **kernel:** type fetch failures and check cancellation between stages ([#205](https://github.com/open-platform-model/library/issues/205)) ([0a21558](https://github.com/open-platform-model/library/commit/0a215580658a758cb655d599fef503772e82443e))

## [1.0.0-beta.5](https://github.com/open-platform-model/library/compare/v1.0.0-beta.4...v1.0.0-beta.5) (2026-10-05)


### ⚠ BREAKING CHANGES

* **deps:** bump core to v2.0.0-beta.4 ([#206](https://github.com/open-platform-model/library/issues/206))

### Features

* **catalog:** read the provider set core derives for a catalog ([#195](https://github.com/open-platform-model/library/issues/195)) ([893c670](https://github.com/open-platform-model/library/commit/893c670bb12ad71d58a2f0b20908dfedc2545b24))
* **k8s:** add the opm/k8s/labels and opm/k8s/object packages ([#196](https://github.com/open-platform-model/library/issues/196)) ([ca7c56b](https://github.com/open-platform-model/library/commit/ca7c56b69b21ffe283747b5dc1dcd6f9f88a8ffc))
* **render:** report every contract a render requires and add instance reads ([#194](https://github.com/open-platform-model/library/issues/194)) ([e34ea0a](https://github.com/open-platform-model/library/commit/e34ea0a85c0ebbd51359ecb374128b8d1942cc9c))


### Bug Fixes

* consolidate version helpers, path checks and metadata decoders ([#184](https://github.com/open-platform-model/library/issues/184)) ([e636384](https://github.com/open-platform-model/library/commit/e636384b5298acf64f3698fbdf66ff813d0e5ae2))
* **deps:** bump core to v2.0.0-beta.4 ([#206](https://github.com/open-platform-model/library/issues/206)) ([d12c26e](https://github.com/open-platform-model/library/commit/d12c26e847c769dc3f61f7493b76d2ad8ff33e95))
* **kernel:** attribute synthesized values conflicts to their source ([#197](https://github.com/open-platform-model/library/issues/197)) ([83eda8c](https://github.com/open-platform-model/library/commit/83eda8c3536bb2667dc724bfd14cded004741fe4))


### Performance Improvements

* **render:** drop failed pairs from the render glue ([#186](https://github.com/open-platform-model/library/issues/186)) ([66e5b32](https://github.com/open-platform-model/library/commit/66e5b3235821c2f121f17c4f93bcac6b78436a73))


### Code Refactoring

* **kernel:** acquire directories from one read of the tree ([#188](https://github.com/open-platform-model/library/issues/188)) ([222e948](https://github.com/open-platform-model/library/commit/222e9484f7e2a2e5464b9112d0383539c3438088))

## [1.0.0-beta.4](https://github.com/open-platform-model/library/compare/v1.0.0-beta.3...v1.0.0-beta.4) (2026-10-04)


### Code Refactoring

* **docs:** publish the Go API reference as Library at /docs/reference/library/ ([#178](https://github.com/open-platform-model/library/issues/178)) ([da68090](https://github.com/open-platform-model/library/commit/da680904087c5006f3b3896a9c02d74d0e5e7cf5))

## [1.0.0-beta.3](https://github.com/open-platform-model/library/compare/v1.0.0-beta.2...v1.0.0-beta.3) (2026-10-03)


### Bug Fixes

* **deps:** pin core v2.0.0-beta.2 ([#173](https://github.com/open-platform-model/library/issues/173)) ([3c3b8c1](https://github.com/open-platform-model/library/commit/3c3b8c102cd7b57d280c64d7e11a668e635e441c))

## [1.0.0-beta.2](https://github.com/open-platform-model/library/compare/v1.0.0-beta.1...v1.0.0-beta.2) (2026-10-03)


### ⚠ BREAKING CHANGES

* **kernel:** AcquireInstanceFromDir now fails when an instance package's own values contain a key the module's #config does not declare, a value of the wrong type, or a violated constraint; these were ignored before. Fix the instance's values.cue (or its values field), or add the setting to the module's #config.

### Features

* **kernel:** validate the instance package's own values on acquire ([#154](https://github.com/open-platform-model/library/issues/154)) ([f1d9908](https://github.com/open-platform-model/library/commit/f1d9908cfa0c65dd393e780870ee8d88f3290d76))


### Bug Fixes

* key duplicate identities on group and refuse errored schema builds ([#168](https://github.com/open-platform-model/library/issues/168)) ([9bc0cd2](https://github.com/open-platform-model/library/commit/9bc0cd2c74773c985d6c04ce7d0778c5fc055ff1))
* **loader:** accept bare and v-prefixed semver in the registry verbs and platform generation ([#170](https://github.com/open-platform-model/library/issues/170)) ([64799d5](https://github.com/open-platform-model/library/commit/64799d573e5250b789bd8bf9e562e09fbd8ccb71))


### Code Refactoring

* drop the retired k8s catalog ([#161](https://github.com/open-platform-model/library/issues/161)) ([508ef61](https://github.com/open-platform-model/library/commit/508ef619c741619bcdcbad5284c109c929b79e50))

## [1.0.0-beta.1](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.36...v1.0.0-beta.1) (2026-09-30)


### Bug Fixes

* **deps:** pin core v2.0.0-beta.1 ([#152](https://github.com/open-platform-model/library/issues/152)) ([6081afd](https://github.com/open-platform-model/library/commit/6081afd01b46d0f09d153c7d0dffa7d28e288ece))


### Documentation

* **site:** adopt the hugo page dialect ([#149](https://github.com/open-platform-model/library/issues/149)) ([e623d40](https://github.com/open-platform-model/library/commit/e623d40b45976dae83fe0c676a52867374e647e2))
* **site:** name the cli and operator collision surfaces ([#150](https://github.com/open-platform-model/library/issues/150)) ([46c8ca3](https://github.com/open-platform-model/library/commit/46c8ca3b45033dff664cc59fffb4c81664e9efad))

## [1.0.0-alpha.36](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.35...v1.0.0-alpha.36) (2026-09-30)


### Features

* **kernel:** refuse a platform whose enabled entries share contract keys ([#147](https://github.com/open-platform-model/library/issues/147)) ([3a53aed](https://github.com/open-platform-model/library/commit/3a53aed0e78983b5e5513d3a76a1f0574376ba70))

## [1.0.0-alpha.35](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.34...v1.0.0-alpha.35) (2026-09-29)


### ⚠ BREAKING CHANGES

* **kernel:** Platform.Contracts refuses a platform whose #contracts lacks providedBy (a platform module pinning core older than 2.0.0-alpha.12) with the new typed errors.PlatformCoreTooOldError, which every since-guard now returns, the missing-inventory case included. Re-pin opmodel.dev/core in the platform module.

### Features

* **kernel:** read the provider count from the platform's core ([#146](https://github.com/open-platform-model/library/issues/146)) ([a0c6ed2](https://github.com/open-platform-model/library/commit/a0c6ed2eafe9f52617ea1e22cec94c0397a55765))


### Documentation

* **site:** document the cli skip-unprovided flag and platform precedence ([#144](https://github.com/open-platform-model/library/issues/144)) ([bec8ddd](https://github.com/open-platform-model/library/commit/bec8dddb1bddc76b12bb6c5e3b657e5a19b0f179))

## [1.0.0-alpha.34](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.33...v1.0.0-alpha.34) (2026-09-29)


### Features

* **kernel:** let a render skip unprovided provider-fulfilled demands ([#141](https://github.com/open-platform-model/library/issues/141)) ([fc1aafd](https://github.com/open-platform-model/library/commit/fc1aafd2bf0b855f6ef97dc6c526f2ccd4db6fbe))


### Documentation

* **openspec:** allow NNNN:DN:Rn enhancement requirement citations ([b6dbc6b](https://github.com/open-platform-model/library/commit/b6dbc6bfd85aa13bd32e3a7fb1fdb617d3c0ea08))
* **site:** add the pages library owns on the documentation site ([afcfe0a](https://github.com/open-platform-model/library/commit/afcfe0ac3ca663dd12160cf52c71ebc4f2c51e9d))

## [1.0.0-alpha.33](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.32...v1.0.0-alpha.33) (2026-09-19)


### Features

* **helper:** detect duplicate rendered object identities ([#136](https://github.com/open-platform-model/library/issues/136)) ([437f51c](https://github.com/open-platform-model/library/commit/437f51cfb3ab32741ee347532d41f6af450a2380))

## [1.0.0-alpha.32](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.31...v1.0.0-alpha.32) (2026-09-18)


### Features

* **platform:** read the comparable-predicate report off a built platform ([#134](https://github.com/open-platform-model/library/issues/134)) ([5524fad](https://github.com/open-platform-model/library/commit/5524fadb572f206b8791bb6e1594735eb49d3bec))

## [1.0.0-alpha.31](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.30...v1.0.0-alpha.31) (2026-09-15)


### Features

* **kernel:** acquire a catalog from a registry or a directory ([#133](https://github.com/open-platform-model/library/issues/133)) ([291f78f](https://github.com/open-platform-model/library/commit/291f78fd959ec25a4b6d00eac5f3b238dae04e81))


### Bug Fixes

* **kernel:** emit sorted metadata, apply WithRegistry to values sources ([#131](https://github.com/open-platform-model/library/issues/131)) ([254439a](https://github.com/open-platform-model/library/commit/254439ac3e4453754f95314f712f97bc961146e7))


### Documentation

* **adr:** add ADR-008, the kernel plans lifecycle and never runs it ([535f567](https://github.com/open-platform-model/library/commit/535f56728d31c637fa9418bbae5ac7e82e3cf980))

## [1.0.0-alpha.30](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.29...v1.0.0-alpha.30) (2026-09-13)


### Features

* **platform:** read the contract inventory off a built platform ([#128](https://github.com/open-platform-model/library/issues/128)) ([cd629b4](https://github.com/open-platform-model/library/commit/cd629b4d1d56ad3f2c68e992da0318d7eb5971e3))

## [1.0.0-alpha.29](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.28...v1.0.0-alpha.29) (2026-09-09)


### Features

* **render:** honour local-module.cue replacements under an opt-in ([#126](https://github.com/open-platform-model/library/issues/126)) ([08cc88c](https://github.com/open-platform-model/library/commit/08cc88c1f22a7bb76eff130548ec39a67c083c6b))


### Performance Improvements

* **renderstage:** serve overlay-mode inputs from memory ([#124](https://github.com/open-platform-model/library/issues/124)) ([8c9fc4f](https://github.com/open-platform-model/library/commit/8c9fc4f024c15beb73f836fcf1ac4c6c71d2ea74))

## [1.0.0-alpha.28](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.27...v1.0.0-alpha.28) (2026-09-09)


### ⚠ BREAKING CHANGES

* **kernel:** Kernel.CueContext is removed; kernel.Source is {Origin string; Data []byte} instead of carrying a cue.Value; schema.Cache.Get takes no context. Values compiled by a consumer become LoadSourceFromBytes calls, and a consumer that compiled against the schema uses the Context of the value Get returns.

### Features

* **kernel:** read the synth core release off the pin, not the schema ([#120](https://github.com/open-platform-model/library/issues/120)) ([fda0ab7](https://github.com/open-platform-model/library/commit/fda0ab70ba752c251d5a5e094368f2fb6c2833c0))


### Code Refactoring

* **kernel:** build every verb in its own cue.Context ([#123](https://github.com/open-platform-model/library/issues/123)) ([5db1a8c](https://github.com/open-platform-model/library/commit/5db1a8ca1b6b16e1cb674a661ef786e0cbe719f2))

## [1.0.0-alpha.27](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.26...v1.0.0-alpha.27) (2026-09-08)


### ⚠ BREAKING CHANGES

* **compat:** opm/compat is deleted. Check, CheckAtLevel, Violation and its Kind constants, Level with ParseLevel and Enforced, CompareAPIVersions and HighestStable no longer ship in the library. The cli receives the comparator and the ladder verbatim as internal/compat and the float selector as an unexported scaffold helper.
* **kernel:** let the render build own every verdict ([#118](https://github.com/open-platform-model/library/issues/118))
* **kernel:** the raw value tier and the per-call load options are gone. LoadModulePackage / LoadInstancePackage / LoadPlatformPackage and the NewModuleFromValue / NewPlatformFromValue wrappers are removed; use the acquire verbs and read the artifact's Package field. AcquirePlatformFromDir and AcquireInstanceFromDir drop LoadOptions, and AcquireOption / WithValues become a variadic Source tail. SynthesizeInstance takes kernel.InstanceInput with Values as []Source. opm/helper/loader and opm/helper/synth move to opm/internal/loader and opm/internal/synth, with their sentinels declared in opm/errors. module.Source.Overlay carries bytes and gains WriteTo.
* **loader:** a module declaring a major-free metadata.modulePath, the core v0/v1 shape, now fails Kernel.AcquireModuleFromRegistry with a typed identity error. Core v2 requires the major suffix, so no renderable module is affected. The synth import path is the declared path verbatim, and the v1-only synth integration tests are re-homed on core-v2 kernel fixtures.
* **kernel:** see openspec/changes/cut-dead-surface/proposal.md for every removed name and its replacement.

### Code Refactoring

* **compat:** move the catalog comparator out of the library ([#119](https://github.com/open-platform-model/library/issues/119)) ([e4c8d6f](https://github.com/open-platform-model/library/commit/e4c8d6f412bc2ec608db2668cbe35cde8df3312b))
* **kernel:** cut dead surface ([#112](https://github.com/open-platform-model/library/issues/112)) ([3dbe20d](https://github.com/open-platform-model/library/commit/3dbe20dcee4dea9621db3aa09a4a87dd34de33b5))
* **kernel:** fold the loader and synth helpers into one API tier ([#117](https://github.com/open-platform-model/library/issues/117)) ([ce61647](https://github.com/open-platform-model/library/commit/ce61647201c6f858f983393956899fd1c911fa9f))
* **kernel:** let the render build own every verdict ([#118](https://github.com/open-platform-model/library/issues/118)) ([8fbb35e](https://github.com/open-platform-model/library/commit/8fbb35efbd84f4e814496a45a033ef845b94a6fe))
* **loader:** strict module identity and single-sourced internals ([#116](https://github.com/open-platform-model/library/issues/116)) ([1edba54](https://github.com/open-platform-model/library/commit/1edba544510e97528fabb94ed431f3abf930aa2b))

## [1.0.0-alpha.26](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.25...v1.0.0-alpha.26) (2026-09-04)


### Features

* platform module generator helper and layered instance values (0019:D5/D13) ([#110](https://github.com/open-platform-model/library/issues/110)) ([0c8dd2e](https://github.com/open-platform-model/library/commit/0c8dd2ea24e3da34bd577c72210448d26b005e87))

## [1.0.0-alpha.25](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.24...v1.0.0-alpha.25) (2026-09-04)


### Bug Fixes

* **renderstage:** mark each input module default so its self-imports resolve ([#108](https://github.com/open-platform-model/library/issues/108)) ([4234b65](https://github.com/open-platform-model/library/commit/4234b65343800b491415d45f694bad4e86805206))

## [1.0.0-alpha.24](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.23...v1.0.0-alpha.24) (2026-09-03)


### ⚠ BREAKING CHANGES

* **kernel:** a frontend acquires a platform module with AcquirePlatformFromDir and renders with Kernel.Render; no other render path exists.
* **kernel:** synth.Instance returns (cue.Value, *module.Source, error). No direct callers exist in cli or opm-operator; pre-GA, no migration fragment.

### Features

* **kernel:** add Kernel.Render single-build render path (0019:D9) ([#104](https://github.com/open-platform-model/library/issues/104)) ([3d83129](https://github.com/open-platform-model/library/commit/3d83129ba902ad72ce936a57da0707fc033b4b8a))
* **kernel:** carry staged source on instances and platforms ([#101](https://github.com/open-platform-model/library/issues/101)) ([9fe1ee9](https://github.com/open-platform-model/library/commit/9fe1ee92a0a8c0c8764553642b0366e172f13e7c))
* **kernel:** make Render the sole render path, drop the old pipeline ([#106](https://github.com/open-platform-model/library/issues/106)) ([7ca0198](https://github.com/open-platform-model/library/commit/7ca0198a2ab8be3bd83de413d8d3dd860e726587))
* **render:** single-provider guard in-build, Compile-vs-Render proof ([#105](https://github.com/open-platform-model/library/issues/105)) ([d3badf3](https://github.com/open-platform-model/library/commit/d3badf39005a51ce128adfc44dbe6ef6f0cea9a8))


### Documentation

* **adr:** add ADR-005 shares-nothing renders, supersede ADR-002 ([#107](https://github.com/open-platform-model/library/issues/107)) ([dd47001](https://github.com/open-platform-model/library/commit/dd470013c2ca5aa9d722f6d1b95b3484958c4e42))
* **adr:** add ADR-006 single-build construction, supersede ADR-003 ([850daa1](https://github.com/open-platform-model/library/commit/850daa14986494b48c2e746787e15ebd86806ce1))
* **openspec:** scaffold library-render-cutover change ([6b335c5](https://github.com/open-platform-model/library/commit/6b335c5e20f716943f47006a9cd335e10025e16d))

## [1.0.0-alpha.23](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.22...v1.0.0-alpha.23) (2026-09-01)


### ⚠ BREAKING CHANGES

* **library:** prune unread diagnostics, adapter contract and DI slots ([#99](https://github.com/open-platform-model/library/issues/99))

### Code Refactoring

* **library:** prune unread diagnostics, adapter contract and DI slots ([#99](https://github.com/open-platform-model/library/issues/99)) ([8be2c07](https://github.com/open-platform-model/library/commit/8be2c077cab663dcdaca3691625deeb6f685f3ae))

## [1.0.0-alpha.22](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.21...v1.0.0-alpha.22) (2026-08-31)


### ⚠ BREAKING CHANGES

* **kernel:** prune phase surface to match and compile ([#96](https://github.com/open-platform-model/library/issues/96))
* **library:** remove dead exported symbols with no consumers ([#95](https://github.com/open-platform-model/library/issues/95))

### Documentation

* **kernel:** retract the shared-platform concurrency promise ([#93](https://github.com/open-platform-model/library/issues/93)) ([0019aab](https://github.com/open-platform-model/library/commit/0019aab6f16de7d471701a76b068759f56f40351))
* **migrations:** replace monolith with per-change migration fragments ([#97](https://github.com/open-platform-model/library/issues/97)) ([556d062](https://github.com/open-platform-model/library/commit/556d062703ee2311a9d3e6b63446f0aea7ee35fe))


### Code Refactoring

* **kernel:** prune phase surface to match and compile ([#96](https://github.com/open-platform-model/library/issues/96)) ([27baac6](https://github.com/open-platform-model/library/commit/27baac6b13a4c5a0653169dd071b5a39c7c2eb5b))
* **library:** remove dead exported symbols with no consumers ([#95](https://github.com/open-platform-model/library/issues/95)) ([248d69d](https://github.com/open-platform-model/library/commit/248d69d220e54391ab16e4ca6461668f46b55c58))

## [1.0.0-alpha.21](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.20...v1.0.0-alpha.21) (2026-08-30)


### ⚠ BREAKING CHANGES

* **compile:** remove FinalizeValue, Kernel.Finalize and Execute's dataComponents ([#91](https://github.com/open-platform-model/library/issues/91))

### Code Refactoring

* **compile:** remove FinalizeValue, Kernel.Finalize and Execute's dataComponents ([#91](https://github.com/open-platform-model/library/issues/91)) ([2707d73](https://github.com/open-platform-model/library/commit/2707d73510322641f2a033f3fbecb1808f335cab))

## [1.0.0-alpha.20](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.19...v1.0.0-alpha.20) (2026-08-28)


### Features

* **compat:** report an optional field made required ([#88](https://github.com/open-platform-model/library/issues/88)) ([6cc0988](https://github.com/open-platform-model/library/commit/6cc0988214d6aad53d14599247ce32ed607babdf))

## [1.0.0-alpha.19](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.18...v1.0.0-alpha.19) (2026-08-28)


### Bug Fixes

* **loader:** name the default when an identity field is a defaulted disjunction ([#86](https://github.com/open-platform-model/library/issues/86)) ([66ab9d5](https://github.com/open-platform-model/library/commit/66ab9d5bae3b16a2a1dafd0246203c7d74f09cb8))


### Documentation

* **openspec:** archive loader-gate-defaulted-disjunction-diagnostic ([410b65b](https://github.com/open-platform-model/library/commit/410b65b04712c5408ee1b9d08838a96a977ea738))

## [1.0.0-alpha.18](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.17...v1.0.0-alpha.18) (2026-08-27)


### Miscellaneous Chores

* **deps:** bump catalogs/opm to v2.0.0-alpha.6 and re-pin the parity harness ([#77](https://github.com/open-platform-model/library/issues/77)) ([588a638](https://github.com/open-platform-model/library/commit/588a638201e72083cea36055becfe996df414c36))

## [1.0.0-alpha.17](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.16...v1.0.0-alpha.17) (2026-08-27)


### Miscellaneous Chores

* **release:** re-trigger release-please after Actions outage ([262d266](https://github.com/open-platform-model/library/commit/262d2667871cdca7d9ad3e058aa94d40e2348a63))

## [1.0.0-alpha.16](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.15...v1.0.0-alpha.16) (2026-08-26)


### Features

* **compat:** skip nested provenance, walk lists, silence identical leaves ([#74](https://github.com/open-platform-model/library/issues/74)) ([3de7ac2](https://github.com/open-platform-model/library/commit/3de7ac2a2fda51e5daeb09b7a48154807dd28df9))

## [1.0.0-alpha.15](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.14...v1.0.0-alpha.15) (2026-08-26)


### Features

* **compile:** fill #component from the evaluated components value ([#70](https://github.com/open-platform-model/library/issues/70)) ([093119d](https://github.com/open-platform-model/library/commit/093119d7c83e59c276dba189bec2aa97afbb9d8a))
* **compile:** fill #moduleInstance with the whole evaluated instance ([#71](https://github.com/open-platform-model/library/issues/71)) ([c951799](https://github.com/open-platform-model/library/commit/c95179957b960360a1277bb2c597f21b78adb163))
* **openspec:** wire enhancement delivery-log declarations into the workflow ([11da9b0](https://github.com/open-platform-model/library/commit/11da9b0379095c464ffd16cfbe664c1325fe7b79))


### Documentation

* **openspec:** archive library-parity-harness and library-component-fill ([5bdb845](https://github.com/open-platform-model/library/commit/5bdb845689d3cd5eed70ac634251644bd913b8d1))
* **openspec:** drop D4 from archived 0019 declarations, it is excused in no_work ([0ad1807](https://github.com/open-platform-model/library/commit/0ad180745d704c1ec9a04882a89c18247bbcf50c))


### Miscellaneous Chores

* **deps:** bump core to v2.0.0-alpha.6 and repin the parity fixtures ([#73](https://github.com/open-platform-model/library/issues/73)) ([0e5a7d5](https://github.com/open-platform-model/library/commit/0e5a7d5891a83cbb12a61aa6ea9430dad06a8ada))
* **openspec:** regenerate skills to 1.9.0, preserving local additions ([b386b31](https://github.com/open-platform-model/library/commit/b386b31f77391ecd7686fa3db2c9fe0ecc9b7601))

## [1.0.0-alpha.14](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.13...v1.0.0-alpha.14) (2026-08-15)


### Miscellaneous Chores

* **openspec:** deny delivery-operation tasks in tasks.md ([#61](https://github.com/open-platform-model/library/issues/61)) ([34c67e0](https://github.com/open-platform-model/library/commit/34c67e00d76459dfe70819bf125a3f221984a69d))

## [1.0.0-alpha.13](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.12...v1.0.0-alpha.13) (2026-08-14)


### ⚠ BREAKING CHANGES

* synth.SubscriptionSpec drops Filter for a required Version; unresolved resource demands and non-optional unhandled traits now fail Plan and Compile; matching reads matchLabels instead of metadata.labels. See MIGRATIONS.md for migration recipes.

### Features

* compat comparator, scalar subscriptions, load-bearing matching ([#59](https://github.com/open-platform-model/library/issues/59)) ([80afd09](https://github.com/open-platform-model/library/commit/80afd096bf5d8014326366d7e0defa0cf6e234a2))

## [1.0.0-alpha.12](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.11...v1.0.0-alpha.12) (2026-08-11)


### ⚠ BREAKING CHANGES

* **schema:** retarget the default core schema to core v2 (second landing) ([#54](https://github.com/open-platform-model/library/issues/54))
* **schema:** retarget the default core schema to core v2 ([#52](https://github.com/open-platform-model/library/issues/52))
* **schema:** retarget the default core schema to core v2 ([#51](https://github.com/open-platform-model/library/issues/51))

### Features

* **schema:** retarget the default core schema to core v2 ([#51](https://github.com/open-platform-model/library/issues/51)) ([9199bdf](https://github.com/open-platform-model/library/commit/9199bdfaeaa26e8061a1a0c49dd1416adeb9ceab))
* **schema:** retarget the default core schema to core v2 (second landing) ([#54](https://github.com/open-platform-model/library/issues/54)) ([bdb9ac6](https://github.com/open-platform-model/library/commit/bdb9ac660c9e1fecd792b46743521256367e8f14))


### Reverts

* **schema:** retarget the default core schema to core v2 ([#52](https://github.com/open-platform-model/library/issues/52)) ([329cbc1](https://github.com/open-platform-model/library/commit/329cbc1eadb3f5d2f10ff6def7c40eeaa0bee981))


### Documentation

* allow plain Claude co-author trailer; keep session-ID ban ([bf8595d](https://github.com/open-platform-model/library/commit/bf8595d4cc91b51e2c27fba6a204ef63d6454283))
* **openspec:** rewrite library-core-retarget for the redo ([#53](https://github.com/open-platform-model/library/issues/53)) ([28e0acd](https://github.com/open-platform-model/library/commit/28e0acdb72ea9a9c3e3139562e34d992b1e2eecf))


### Miscellaneous Chores

* **registry:** resolve reads from ghcr, gate local publish ([012f4fe](https://github.com/open-platform-model/library/commit/012f4feb016267c604cadfbf1631d9bf61273031))

## [1.0.0-alpha.11](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.10...v1.0.0-alpha.11) (2026-08-07)


### Documentation

* forbid bare at-sign mentions in GitHub-destined text ([5b37fe2](https://github.com/open-platform-model/library/commit/5b37fe246aea3111685feab9f5b1ce84723b0b2c))

## [1.0.0-alpha.10](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.9...v1.0.0-alpha.10) (2026-07-31)


### Bug Fixes

* **testdata:** publish the web_app fixture under testing.opmodel.dev ([#47](https://github.com/open-platform-model/library/issues/47)) ([c89470f](https://github.com/open-platform-model/library/commit/c89470fb2883352e63a17561f09490d50f5153c9))

## [1.0.0-alpha.9](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.8...v1.0.0-alpha.9) (2026-07-28)


### Documentation

* forbid AI attribution and session links in commits and PRs ([314d6fd](https://github.com/open-platform-model/library/commit/314d6fdfb57e312d0fd4b26fa292b3650a7b849c))

## [1.0.0-alpha.8](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.7...v1.0.0-alpha.8) (2026-07-23)


### Documentation

* **openspec:** draft closedness-canary-and-filter-tests change ([#42](https://github.com/open-platform-model/library/issues/42)) ([a013ff6](https://github.com/open-platform-model/library/commit/a013ff65a82e59192bf25663f5e978621bc69702))

## [1.0.0-alpha.7](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.6...v1.0.0-alpha.7) (2026-07-16)


### Miscellaneous Chores

* adopt CUE v0.17.1 toolchain and add a closedness canary ([#40](https://github.com/open-platform-model/library/issues/40)) ([56ec296](https://github.com/open-platform-model/library/commit/56ec2967e6fedd896a1714761262afabc952cec1))

## [1.0.0-alpha.6](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.5...v1.0.0-alpha.6) (2026-07-16)


### Miscellaneous Chores

* update cue v0.17 findings, migrate web_app fixture to catalog@v1 ([#38](https://github.com/open-platform-model/library/issues/38)) ([fb9f835](https://github.com/open-platform-model/library/commit/fb9f8358412d358c53f106be29b52f59b335d014))

## [1.0.0-alpha.5](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.4...v1.0.0-alpha.5) (2026-07-01)


### ⚠ BREAKING CHANGES

* **inventory:** opm/inventory (InventoryEntry, NewEntryFromResource, IdentityEqual, K8sIdentityEqual, ComputeStaleSet, ComputeDigest, ApplyComponentRenameSafetyCheck, the pre-apply collision predicate) is removed from the public opm/ surface. No known importer; each frontend keeps its own local inventory logic.

### Reverts

* **inventory:** remove runtime-neutral shared inventory package ([#36](https://github.com/open-platform-model/library/issues/36)) ([738a694](https://github.com/open-platform-model/library/commit/738a6946dcb8377e281eb644fb3aeefe5cd5c9b1))


### Documentation

* **openspec:** archive revert-library-inventory-pkg ([d5badb7](https://github.com/open-platform-model/library/commit/d5badb767d74d524e157b1e211a6bf1ed217aa7d))

## [1.0.0-alpha.4](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.3...v1.0.0-alpha.4) (2026-06-30)


### Features

* **inventory:** add runtime-neutral shared inventory package ([#34](https://github.com/open-platform-model/library/issues/34)) ([27acbfa](https://github.com/open-platform-model/library/commit/27acbfac1d2c1c555e847fc54de8a31bb4838a12))

## [1.0.0-alpha.3](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.2...v1.0.0-alpha.3) (2026-06-28)


### Features

* **synth:** synth instance in module root ([#32](https://github.com/open-platform-model/library/issues/32)) ([a30507e](https://github.com/open-platform-model/library/commit/a30507e85fd3b5e805e928babc12a441af8e8be9))

## [1.0.0-alpha.2](https://github.com/open-platform-model/library/compare/v1.0.0-alpha.1...v1.0.0-alpha.2) (2026-06-27)


### Documentation

* **openspec:** add migration-guard change ([7d16942](https://github.com/open-platform-model/library/commit/7d1694241110fc411bd63229d19485ff6f481233))


### Miscellaneous Chores

* **ci:** add migration guard ([#29](https://github.com/open-platform-model/library/issues/29)) ([7d16942](https://github.com/open-platform-model/library/commit/7d1694241110fc411bd63229d19485ff6f481233))

## [1.0.0-alpha.1](https://github.com/open-platform-model/library/compare/v0.7.0...v1.0.0-alpha.1) (2026-06-27)


### ⚠ BREAKING CHANGES

* **module:** rename release to instance ([#27](https://github.com/open-platform-model/library/issues/27))

### Features

* **module:** rename release to instance ([#27](https://github.com/open-platform-model/library/issues/27)) ([92dfaf8](https://github.com/open-platform-model/library/commit/92dfaf8e9936305d48385d97fecc6ea8a82ab3ad))


### Miscellaneous Chores

* configure release-please for the v1 alpha prerelease line ([ec35b3c](https://github.com/open-platform-model/library/commit/ec35b3c62f2ddecd46b3ae0651a14b4524400ede))
* release 1.0.0-alpha.1 ([c8e2f8d](https://github.com/open-platform-model/library/commit/c8e2f8d5a87f414d63ebbf3ac873c4f65edfdaa9))

## [0.7.0](https://github.com/open-platform-model/library/compare/v0.6.0...v0.7.0) (2026-06-22)


### ⚠ BREAKING CHANGES

* **materialize:** MaterializedPlatform.Composed and .Package are removed; read transforms off .Transformers, the reverse index off .Matchers, and the closed spec off .Source.Package. Recorded in MIGRATIONS.md.

### Code Refactoring

* **materialize:** federate native transformer surfaces ([#25](https://github.com/open-platform-model/library/issues/25)) ([9e6cf28](https://github.com/open-platform-model/library/commit/9e6cf288c50ba1f28f9e2b88d93378e0d1cd9781))

## [0.6.0](https://github.com/open-platform-model/library/compare/v0.5.3...v0.6.0) (2026-06-17)


### Features

* **renderer:** simplify render single build ([#23](https://github.com/open-platform-model/library/issues/23)) ([adbe9bc](https://github.com/open-platform-model/library/commit/adbe9bc3be6365522a69d2a701055323f1a9c3d6))

## [0.5.3](https://github.com/open-platform-model/library/compare/v0.5.2...v0.5.3) (2026-06-17)


### Miscellaneous Chores

* **docs:** single build cue evaluation invariant and render/materialize plans ([#21](https://github.com/open-platform-model/library/issues/21)) ([c3ec31d](https://github.com/open-platform-model/library/commit/c3ec31df262a825314f382265f42c8ab73af2e92))
* **docs:** Update status on closedness document ([62866e3](https://github.com/open-platform-model/library/commit/62866e3f550f794e184c9a991802e8916bbd6401))

## [0.5.2](https://github.com/open-platform-model/library/compare/v0.5.1...v0.5.2) (2026-06-17)


### Miscellaneous Chores

* **docs:** cue closedness regression alpha2 ([#18](https://github.com/open-platform-model/library/issues/18)) ([5305aaa](https://github.com/open-platform-model/library/commit/5305aaa193dd2de488ab548a5a70febb89b9321e))

## [0.5.1](https://github.com/open-platform-model/library/compare/v0.5.0...v0.5.1) (2026-06-15)


### Bug Fixes

* **materialize:** source transforms from open composed map ([#16](https://github.com/open-platform-model/library/issues/16)) ([045414c](https://github.com/open-platform-model/library/commit/045414cd2b52ab86c638bf338315e95332d16d3b))

## [0.5.0](https://github.com/open-platform-model/library/compare/v0.4.0...v0.5.0) (2026-06-13)


### Features

* **loader:** add registry module loader for published modules ([#14](https://github.com/open-platform-model/library/issues/14)) ([c315f8d](https://github.com/open-platform-model/library/commit/c315f8d00dcdd1b48c4e68634d288c09a07397d0))

## [0.4.0](https://github.com/open-platform-model/library/compare/v0.3.1...v0.4.0) (2026-06-13)


### Features

* **security-audit:** add cue-kernel security audit skill ([e53a2b1](https://github.com/open-platform-model/library/commit/e53a2b17236f4722f0e05617f9ef94815c5005eb))

## [0.3.1](https://github.com/open-platform-model/library/compare/v0.3.0...v0.3.1) (2026-06-07)


### Documentation

* **changelog:** backfill v0.3.0 entries lost to squash merge ([8a0b522](https://github.com/open-platform-model/library/commit/8a0b522bdea010853c289eeeb802e1da4a50db32))

## [0.3.0](https://github.com/open-platform-model/library/compare/v0.2.1...v0.3.0) (2026-06-06)


### ⚠ BREAKING CHANGES

* **compile:** `compile.NewModule` now takes a `*cue.Context` as its first argument. `Kernel.Compile` is the only in-tree caller and downstream consumers go through `Kernel`, so they are unaffected. See MIGRATIONS.md.

### Features

* **helper:** add platform synthesis from typed inputs — `synth.Platform` + `Kernel.SynthesizePlatform`, the typed in-memory path to a `#Platform` (peer of release synthesis; stops before `Materialize`) ([4b973ec](https://github.com/open-platform-model/library/commit/4b973ec52894009eeb463141612dfbe91ba20b70))
* **kernel:** guarantee concurrent render against a shared platform — a once-materialized `*MaterializedPlatform` is safe to read concurrently from many per-goroutine Kernels' `Compile` calls ([4b973ec](https://github.com/open-platform-model/library/commit/4b973ec52894009eeb463141612dfbe91ba20b70))

### Code Refactoring

* **compile:** source `cue.Context` from the caller Kernel — renders build in the caller's context, consuming the materialized platform as read-only input (lands the v0.16-landable half of adr/002) ([4b973ec](https://github.com/open-platform-model/library/commit/4b973ec52894009eeb463141612dfbe91ba20b70))

### Documentation

* **openspec:** add platform-synthesis change proposal ([4b973ec](https://github.com/open-platform-model/library/commit/4b973ec52894009eeb463141612dfbe91ba20b70))
* **openspec:** sync concurrent-render-recontract deltas to specs ([4b973ec](https://github.com/open-platform-model/library/commit/4b973ec52894009eeb463141612dfbe91ba20b70))

### Miscellaneous Chores

* **openspec:** archive concurrent-render-recontract ([4b973ec](https://github.com/open-platform-model/library/commit/4b973ec52894009eeb463141612dfbe91ba20b70))
* **openspec:** archive remove-library-catalog ([4b973ec](https://github.com/open-platform-model/library/commit/4b973ec52894009eeb463141612dfbe91ba20b70))
* **spike:** add cross-context cue concurrency spike ([4b973ec](https://github.com/open-platform-model/library/commit/4b973ec52894009eeb463141612dfbe91ba20b70))

> Note: this 0.3.0 section was authored by hand. PR #8 squash-merged with a
> non-conventional title (`Feat/concurrent render recontract`), so
> release-please could not parse it; the entries above were reconstructed
> from the squash commit body (`4b973ec`). Hidden `build`/`ci`/`test` work
> (CUE v0.17 toolchain adoption, the hermetic kernel integration suite,
> `setup-cue` pin) shipped in the same merge — see MIGRATIONS.md.

## [0.2.1](https://github.com/open-platform-model/library/compare/v0.2.0...v0.2.1) (2026-05-29)


### Documentation

* **changelog:** backfill v0.2.0 entries lost to squash merge ([2f458f7](https://github.com/open-platform-model/library/commit/2f458f7e5d112a2ff85c5c2db20d0ec7144f3514))

## [0.2.0](https://github.com/open-platform-model/library/compare/v0.1.0...v0.2.0) (2026-05-29)


### ⚠ BREAKING CHANGES

* **compile:** Match/Plan/Compile take *materialize.MaterializedPlatform; callers must Materialize first. Compose/ComposePlatform removed. See MIGRATIONS.md.
* **schema:** replace embedded schema with OCI loader; opm/schema gains a Loader interface + OCILoader resolving opmodel.dev/core@v0 via CUE_REGISTRY. library/apis removed; SchemaValue/EmbeddedSchema removed; synth.ReleaseInput requires a SchemaCache field.
* **kernel:** drop api binding dispatch; centralise schema knowledge in opm/schema
* **api:** rename defaultNamespace annotation to kebab-case
* **loader:** replace LoadPlatformFile with LoadPlatformPackage
* **library:** all github.com/open-platform-model/library/pkg/* import paths are now github.com/open-platform-model/library/opm/*. Downstream consumers must rewrite imports accordingly.
* **loader:** unify module and release loading as packages
* **synth:** add release synthesis helper and Binding.SchemaValue
* **kernel:** remove deprecated ParseModuleRelease alias
* **compile:** MatchPlan.Ambiguous, CompileResult.Ambiguous, PlanResult.Ambiguous, *MultiFulfillerError, and the schema's _noMultiFulfiller / _invalid projections are removed. Catalog transformers that emit multiple resources must use list outputs instead of map-keyed-by-name.
* **apis:** implement 014 platform construct schemas
* **apis:** hoist core CUE module to apis/core/ root
* **kernel:** redesign config validation around CUE-native errors
* **kernel:** fold deprecated free functions into Kernel
* **kernel:** slim Match/Plan/Compile inputs (slice 11)
* **core:** rename Rendered to Compiled
* **helper:** add tiered values validation helper (slice 05)
* **kernel:** accept single cue.Value for values input (slice 04)
* **kernel:** rewrite match around Platform; retire Provider (slice 09)

### Features

* **api:** retire ModuleDebug; expose Paths.DebugValues (slice 03) ([8e8a5ad](https://github.com/open-platform-model/library/commit/8e8a5adc9752a5ae20d5a0e3c24f416c39db33b3))
* **apis:** add core v1alpha1 and v1alpha2 cue schemas ([967853d](https://github.com/open-platform-model/library/commit/967853d0ec5e37813afc9ce33dede6e4e601b64e))
* **apis:** implement 014 platform construct schemas ([14fb134](https://github.com/open-platform-model/library/commit/14fb1346eb14efeff331c796c503b12cf7df4140))
* **catalog:** repackage onto core@v0 with #Catalog + identity ([159d0a5](https://github.com/open-platform-model/library/commit/159d0a59733e1ce95d2f98c5fe336cb302f99aeb))
* **compile:** rewrite matcher onto MaterializedPlatform with unify rung ([071fb0d](https://github.com/open-platform-model/library/commit/071fb0d6131d99cc004b0a3c35e42308d5dc763f))
* **enhancements:** add lifecycle gates, metadata fields, and check task ([8fb8270](https://github.com/open-platform-model/library/commit/8fb82709751c236dbf0f593b9728695aef9b3af0))
* **enhancements:** tighten implementation.date to status=complete only ([ae11f73](https://github.com/open-platform-model/library/commit/ae11f736af11aa7b043c9d015c82be5168e467fc))
* **helper:** add Platform composition helper (slice 10) ([71e0448](https://github.com/open-platform-model/library/commit/71e0448caa9984ab489e76c6267e1723cebb2a45))
* **helper:** add tiered values validation helper (slice 05) ([44cae25](https://github.com/open-platform-model/library/commit/44cae25b75493f87a03e56c90b018da2b19ceb0e))
* **helper:** move loader under pkg/helper/loader/file (slice 07) ([42be960](https://github.com/open-platform-model/library/commit/42be9601b8df6410b1296e299fde349569a3afc7))
* **kernel:** accept single cue.Value for values input (slice 04) ([56c6255](https://github.com/open-platform-model/library/commit/56c6255dc6f0085bbaea73406fcae0afcc7d8be6))
* **kernel:** add phase methods and rename pkg/render to pkg/compile ([b3e2023](https://github.com/open-platform-model/library/commit/b3e20235b8b672a83ed47ba54c8318dea8c638d0))
* **kernel:** drop api binding dispatch; centralise schema knowledge in opm/schema ([4276ec4](https://github.com/open-platform-model/library/commit/4276ec4c2d18b6ecc3583f88a9baf01ce256be01))
* **kernel:** fold deprecated free functions into Kernel ([c6394ab](https://github.com/open-platform-model/library/commit/c6394ab90d260b6ccfae6ac2fd1febfd49059ed4))
* **kernel:** redesign config validation around CUE-native errors ([56a5ab2](https://github.com/open-platform-model/library/commit/56a5ab2598efded294892bd52efeec803e11f373))
* **kernel:** rewrite match around Platform; retire Provider (slice 09) ([7eba2b9](https://github.com/open-platform-model/library/commit/7eba2b98c580b434ce297f2672215061d3ca2ef0))
* **kernel:** slim Match/Plan/Compile inputs (slice 11) ([e93f8be](https://github.com/open-platform-model/library/commit/e93f8be3bffe3cc238b4c620f404e4b1d8615f95))
* **loader:** add shape-gate validation to package loaders ([218f61f](https://github.com/open-platform-model/library/commit/218f61f390de15bfd959d05455c3690837f039bd))
* **materialize:** realize platform subscriptions into MaterializedPlatform ([cd0182d](https://github.com/open-platform-model/library/commit/cd0182d2aeeec0cdc41ab16e48cc5bf88af13d2a))
* **modules:** add opm catalog module ([613efa9](https://github.com/open-platform-model/library/commit/613efa9495d43633862deec4f080fd92536f2ce2))
* **modules:** add opm-platform module ([6da1d3d](https://github.com/open-platform-model/library/commit/6da1d3d1fefd41c9467f26268f16528b0da35af9))
* **module:** unify artifact shape and land kernel scaffolding ([faf0b54](https://github.com/open-platform-model/library/commit/faf0b5488a141419517f324786d19d3f58ed7654))
* **platform:** add Platform artifact type and loader (slice 08) ([4af9f56](https://github.com/open-platform-model/library/commit/4af9f56ddb0abe2dea59dde712776943220df76a))
* **schema:** replace embedded schema with OCI loader ([4e83168](https://github.com/open-platform-model/library/commit/4e83168540863794537e6848431e7f6b2dcbcef9))
* **synth:** add release synthesis helper and Binding.SchemaValue ([1c3607f](https://github.com/open-platform-model/library/commit/1c3607f5634c29e66feb3bdec41aa8e024c59343))
* **transformers:** add gateway api route transformers ([bb53bb9](https://github.com/open-platform-model/library/commit/bb53bb92d5804188398652e8349845f57c1b5ab3))


### Bug Fixes

* **apis:** pin v1alpha2 #ApiVersion to literal string ([da2cacc](https://github.com/open-platform-model/library/commit/da2cacc4a78834bc4cee31d8e592d2c93b3d3560))
* **loader:** accept #Subscription platforms; restore flow integration tests ([91ba273](https://github.com/open-platform-model/library/commit/91ba273cf8343420d0e002d7c2979c7176ac8b26))


### Documentation

* **001:** mark implemented; record amendments and follow-up slices ([9a3b758](https://github.com/open-platform-model/library/commit/9a3b758b4b439d00038dd756f71d8ec02013f519))
* **002,005:** drop readme metadata tables; shorten titles ([97284e6](https://github.com/open-platform-model/library/commit/97284e6d2b8324e3f7c03019671f8a473ce16151))
* **002:** flag lifecycle-phase driving as OQ8 with trajectory sketch ([fe9f665](https://github.com/open-platform-model/library/commit/fe9f66565c2d645e225d3e9d3ee13ffcd804f48c))
* **003:** mark implemented; answer OQ3 transformer migration ([a0bee5e](https://github.com/open-platform-model/library/commit/a0bee5e0e03d6fec80715d10418fccc82484a6db))
* **004:** add in-tree experiments and link from README ([55523de](https://github.com/open-platform-model/library/commit/55523dee2bcc966524659955051bd8e75c5bbe03))
* **006:** add capability experiments; revise D5 per F1 ([8edf9db](https://github.com/open-platform-model/library/commit/8edf9db7b6e9ecdcf1032edc7ff0ff113a5e1012))
* **006:** drop stale 005 cross-ref; gofmt fillpath comments ([d398df6](https://github.com/open-platform-model/library/commit/d398df62d902b8c114eadbe8c6608fb3265bf657))
* add adr and enhancements templates from catalog ([ab2dd3d](https://github.com/open-platform-model/library/commit/ab2dd3d302af340e50318317e25c2269de63a717))
* add constitution and openspec config ([36d0be9](https://github.com/open-platform-model/library/commit/36d0be9141e0351d1afdbe3bb642f853fa5c33ab))
* **adr:** mark adr-001 accepted ([2767106](https://github.com/open-platform-model/library/commit/2767106ca7db771b2f1b388c0e25536c867b248c))
* **adr:** propose 001 module default namespace as annotation ([e437f82](https://github.com/open-platform-model/library/commit/e437f8290ff91ffa1d5b94acf3a540026613109a))
* **catalog:** mark phase-3 flow-test tasks complete ([a69a8cb](https://github.com/open-platform-model/library/commit/a69a8cbe83c423d3c6320a64dce23bfba4f52a06))
* **catalog:** mark phase-9 enhancement bookkeeping complete ([8fc7a9f](https://github.com/open-platform-model/library/commit/8fc7a9fcc2458a45ab4ce78ffb8c4baf9836cf23))
* **constitution:** list pkg/apiversion and pkg/api packages ([ae67e5c](https://github.com/open-platform-model/library/commit/ae67e5ce16824a1de11e3b09feed2cbaf3aad6d8))
* **enhancements:** add 007 platform registry subscription; supersede 003 ([5bf5d2f](https://github.com/open-platform-model/library/commit/5bf5d2f84d8cd3b85f2d8ccbf87657ab1e9fd41b))
* **enhancements:** add config.yaml metadata for 001-006 and graph ([38043c0](https://github.com/open-platform-model/library/commit/38043c0f18d515b704b896aaa12572ffb06f5543))
* **enhancements:** add optional experiments convention to template ([6bbd40a](https://github.com/open-platform-model/library/commit/6bbd40ad29f4018f460e4eda86e3b9531aadcea7))
* **enhancements:** drop prose duplicating config.yaml metadata ([2c8a106](https://github.com/open-platform-model/library/commit/2c8a106b7f46e7166ada2dc752781ff6b5e6ff8a))
* **enhancements:** migrate platform/claims/module-context from catalog ([1f702e4](https://github.com/open-platform-model/library/commit/1f702e46c3ca965bf6c2ca56f3ae7c6b4594d1bc))
* **enhancements:** slim 004 ctx.runtime; introduce 006 capabilities ([fa3cd32](https://github.com/open-platform-model/library/commit/fa3cd3239650199755e729ea292012fb7bde157e))
* **library:** split quick start into docs/getting-started.md ([feb29fa](https://github.com/open-platform-model/library/commit/feb29fafe6a66862fb30885136106468843e0123))
* **openspec:** archive add-kernel-struct slice ([60364be](https://github.com/open-platform-model/library/commit/60364be19a57188c4a0c8b6b2ee98756c242a2db))
* **openspec:** archive add-multi-apiversion-support slice ([ae7970c](https://github.com/open-platform-model/library/commit/ae7970c71aad295af1618f89b77033a04464add8))
* **openspec:** archive repackage-opm-catalog and sync catalog specs ([30df636](https://github.com/open-platform-model/library/commit/30df636257f1f0e8ffa2783c72ddb3e507ce6ad1))
* **openspec:** draft kernel-redesign slice proposals ([4272e96](https://github.com/open-platform-model/library/commit/4272e96d030269f9e325784d83aa26b1177057f3))
* **openspec:** draft retire-module-debug change ([549e862](https://github.com/open-platform-model/library/commit/549e8620dc6ea77c794133722ca386c766f942a7))
* **openspec:** propose remove-api-binding-dispatch change ([5545011](https://github.com/open-platform-model/library/commit/55450116cf9e5d87b43b047f35202d30b2c8c782))
* **openspec:** propose replace-embedded-schema-with-oci-loader change ([5877354](https://github.com/open-platform-model/library/commit/58773543d934020293bb6e1b70ed9070c364fb79))
* **openspec:** scope remove-api-binding-dispatch around post-0001 core schema ([d349bca](https://github.com/open-platform-model/library/commit/d349bca12c922d0ef059fc8cd7532f7191444174))


### Code Refactoring

* **api:** rename defaultNamespace annotation to kebab-case ([8154678](https://github.com/open-platform-model/library/commit/81546785820b07bcf400056948f3582d13f12c68))
* **apis:** hoist core CUE module to apis/core/ root ([ec7ca3c](https://github.com/open-platform-model/library/commit/ec7ca3cdc882d88ed8edfe599298249ae5ff8109))
* **apis:** rename #Transformer to #ComponentTransformer ([eb40056](https://github.com/open-platform-model/library/commit/eb40056294de9be6b5be2c5433d817f79b7514fa))
* **compile:** pair all transformers; kind-based output dispatch ([9ae1030](https://github.com/open-platform-model/library/commit/9ae1030e798595e67f176d409edc4d5ea3a09af1))
* **core:** rename Rendered to Compiled ([feccd1a](https://github.com/open-platform-model/library/commit/feccd1a684e073104227516bb4656e7025ef969e))
* **kernel:** remove deprecated ParseModuleRelease alias ([b3804e6](https://github.com/open-platform-model/library/commit/b3804e657af3b1f7b69946e6f08a446e758bc6f9))
* **library:** rename pkg/ to opm/ ([a195eb0](https://github.com/open-platform-model/library/commit/a195eb06251f594ddce569461b9841ee141cb150))
* **loader:** replace LoadPlatformFile with LoadPlatformPackage ([0aa8be3](https://github.com/open-platform-model/library/commit/0aa8be35b33952c7dc974069e4a651030e94e37b))
* **loader:** unify module and release loading as packages ([7c435f2](https://github.com/open-platform-model/library/commit/7c435f25d61d2765dfb5ee2932f3229f44402bc8))
* **modules/opm:** collocate schemas, flatten layout, drop area subpath from FQNs ([9bc22b4](https://github.com/open-platform-model/library/commit/9bc22b4210db116d682da5cfd2218a9300c81918))
* **modules/opm:** retire #defines aggregator; key transformers by metadata.fqn ([906848a](https://github.com/open-platform-model/library/commit/906848a57d1c0cee37dc22a84e11a69f0250faa3))
* **test:** drop legacy @v1 from opm_platform fixture module id ([bf47e6e](https://github.com/open-platform-model/library/commit/bf47e6edbf08d260749626df76f101647391c0b5))


### Miscellaneous Chores

* **agent:** update agent file ([f571047](https://github.com/open-platform-model/library/commit/f571047cfa37f2d81211562b2e74a882df9276ee))
* **apis:** add index generator script ([97bec14](https://github.com/open-platform-model/library/commit/97bec14160f5c44371ffd3f551c8f88dcaefab18))
* **apis:** drop unused v1alpha1 policy and primitives ([dc7453a](https://github.com/open-platform-model/library/commit/dc7453ad32cb5d3df9ca6e4bc72823a33111aa73))
* **apis:** remove deprecated v1alpha1 schemas and pkg/loader ([3a9a9bd](https://github.com/open-platform-model/library/commit/3a9a9bdfed465912cec79b4bf41a7353705916fa))
* **claude:** add project skills and slash commands ([37d4f92](https://github.com/open-platform-model/library/commit/37d4f929ec578e2aec6ebf4437b7ab81b95be389))
* ignore claude code local settings ([4efb7d5](https://github.com/open-platform-model/library/commit/4efb7d5eac43b2b2d345d27d36550fa0d435a342))
* **openspec:** Add change ([2e79a9b](https://github.com/open-platform-model/library/commit/2e79a9b8cb39be736a84a006528f5a5c45c2dc65))
* **openspec:** archive fold-deprecated-functions-into-kernel ([8c8d594](https://github.com/open-platform-model/library/commit/8c8d5942ee222c116b521d63d3da1669eb346d2e))
* **openspec:** archive introduce-tiered-validation ([84fbcb6](https://github.com/open-platform-model/library/commit/84fbcb6214a493a07c0449daec011a9ea1dada77))
* **openspec:** archive reorganize-helpers-under-helper ([2d087b9](https://github.com/open-platform-model/library/commit/2d087b926e4fb531f588226ff19b66a5ebe21c18))
* **openspec:** archive schema-testing capability changes ([7072027](https://github.com/open-platform-model/library/commit/7072027b4d3606241f81929d00a82edb079c95f6))
* **openspec:** archive slim-kernel-inputs ([72ab16c](https://github.com/open-platform-model/library/commit/72ab16cbdb4bef6726f16f1cfdb6d7af3185ad27))

## Changelog

All notable changes to this project are documented in this file.

Entries are generated by [release-please](https://github.com/googleapis/release-please) from [Conventional Commits](https://www.conventionalcommits.org/). The library follows [SemVer 2.0.0](https://semver.org/spec/v2.0.0.html) and distinguishes Go-module SemVer from OPM-schema versioning per the README.

For the pre-release API evolution and detailed breaking-change migration recipes, see [MIGRATIONS.md](./MIGRATIONS.md).
