module: "opmodel.dev/modules/opm-platform@v0"
language: {
	version: "v0.17.0"
}
source: {
	kind: "self"
}
deps: {
	"cue.dev/x/k8s.io@v0": {
		v: "v0.12.0"
	}
	"opmodel.dev/catalogs/opm@v4": {
		v: "v4.10.1"
	}
	"opmodel.dev/core@v1": {
		v: "v1.2.0"
	}
}
