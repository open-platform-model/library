# How the two frontends use the render output and the other CUE values

A lookup, not a run. It was read on 2026-12-14 in opm-controller at commit `16968b93dfff7c7188c3a70f91b6a81d0362e785` and in cli at the head of its `main` on that day (release 1.0.0-beta.15). Each pins library 1.0.0-beta.11.

## The render output

Production code of both frontends reaches a rendered object in one way only: `object.Duplicates(out.Compiled)`, then `object.Resources(out.Compiled)`, then `object.Export(resources)`, then `inventory.RenderDigest(exported)`, and from there `Exported.Object`. Neither reads `Compiled.Value`, and neither calls an accessor of `object.Resource`.

| Repo | File | What it does |
| --- | --- | --- |
| opm-controller | `internal/render/kernel_module_renderer.go` | Calls `object.Duplicates` and `object.Resources` on the result of `Render` |
| opm-controller | `internal/render/module.go` | Its own `RenderResult` holds `Resources []*object.Resource` |
| opm-controller | `internal/reconcile/converted.go` | Calls `object.Export`. It maps a failure at the step `ExportDecode` to the condition reason for a failed apply ("converting resources") and any other export failure to the reason for a failed render ("computing render digest"). It drops the Resources after the export, because a CUE value pins the build |
| opm-controller | `hack/controller-module/manifest/manifest.go` | Renders the install manifest through `object.Resources` and `object.Export` |
| cli | `internal/workflow/render/render.go` | Calls `object.Duplicates`, `object.Resources`, `object.Export` and `inventory.RenderDigest` |
| cli | `tests/integration/render-parity/main.go` | Calls `object.Resources` and `object.Export` |

Tests do build the old types by hand. In opm-controller about 20 test files build `&object.Resource{Value: v, ...}` and about 6 call `ToUnstructured()` (under `internal/controller/`, `internal/reconcile/` and `test/integration/reconcile/`), and `internal/render/kernel_module_renderer_test.go` builds `&kernel.Compiled{Value: ...}`. In cli, `internal/workflow/render/digest_test.go` and `render_test.go` do the same.

## The other CUE values of the public API

| Symbol | Where a frontend uses it |
| --- | --- |
| `Module.Package`, `Instance.Package`, `Platform.Package` | cli: `internal/cmd/module/eval.go` (the expression of `mod eval`), `internal/instinit/values.go`, `tests/integration/platform-build/main.go`. opm-controller: `internal/render/version.go` reads the module version off `inst.Package` |
| `Module.ConfigSchema()`, `Module.DebugValues()`, `Instance.Values()` | cli: `internal/cmd/module/vet.go`, `internal/workflow/render/module.go`, `internal/workflow/render/values.go`, `internal/workflow/render/render.go`, `internal/instinit/values.go` |
| `module.NewModuleFromValue` | cli: `internal/publish/vet.go` |
| `Kernel.ValidateConfigDetailed` | cli: `internal/cmd/module/vet.go` and `internal/workflow/render/module.go`. Both call sites drop the returned value and read only the error |
| `Kernel.SchemaCache().Get()` | cli: `internal/cmd/module/vet.go` and `internal/cmdutil/publish.go` look up `#IdentityPackage` in the schema value. opm-controller: `cmd/main.go` calls it only to resolve the schema version |
| The paths of `opm/schema` (`schema.Module`, `schema.Metadata`) | opm-controller: `internal/render/version.go` |

No use of `Instance.Components()`, `Instance.ConfigSchema()`, `platform.NewPlatformFromValue` or `catalog.NewCatalogFromValue` was found in the production code of either frontend. The Go files that import the CUE SDK: 37 in opm-controller, 89 in cli.
