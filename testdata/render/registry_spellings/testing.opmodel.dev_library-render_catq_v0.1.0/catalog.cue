// Fixture catalog for the spelling tests of opm/internal/coregraph. It imports
// core with the package qualifier and the major ("opmodel.dev/core@v1:core"),
// where the platform module and the render fixture catalog write the bare
// "opmodel.dev/core@v1". Served by the in-process registry; never published.
package catq

import (
	c "opmodel.dev/core@v1:core"
)

c.#Catalog

metadata: {
	modulePath:  "testing.opmodel.dev/library-render/catq@v0"
	version:     "0.1.0"
	description: "core spelling fixture catalog: qualifier and major"
}
