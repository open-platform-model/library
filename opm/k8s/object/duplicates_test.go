package object_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/k8s/object"
	"github.com/open-platform-model/library/opm/kernel"
)

// compiled builds one rendered object the way Render hands it over: the JSON
// of the object plus the component and transformer that produced it.
func compiled(t *testing.T, component, transformer, src string) *kernel.Compiled {
	t.Helper()
	return &kernel.Compiled{
		JSON:        []byte(src),
		Instance:    "app",
		Component:   component,
		Transformer: transformer,
	}
}

// duplicates calls object.Duplicates and turns a panic into a failed test, so
// one panic does not end the run of the other tests of the package.
func duplicates(t *testing.T, in []*kernel.Compiled) []object.Duplicate {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("object.Duplicates panicked: %v", r)
		}
	}()
	return object.Duplicates(in)
}

const registrationTransformer = "opmodel.dev/catalogs/opm/transformer-registration-transformer@4.4.0"

func registration(t *testing.T, component string) *kernel.Compiled {
	t.Helper()
	return compiled(t, component, registrationTransformer,
		`{"apiVersion":"opmodel.dev/v1alpha1","kind":"TransformerRegistration","metadata":{"name":"backup-system.k8up"}}`)
}

func deployment(t *testing.T, component, transformer, name string) *kernel.Compiled {
	t.Helper()
	return deploymentAt(t, component, transformer, "apps/v1", name)
}

func deploymentAt(t *testing.T, component, transformer, apiVersion, name string) *kernel.Compiled {
	t.Helper()
	return compiled(t, component, transformer,
		`{"apiVersion":"`+apiVersion+`","kind":"Deployment","metadata":{"name":"`+name+`","namespace":"web-system"}}`)
}

func TestDuplicates_TwoComponentsRenderOneClusterScopedObject(t *testing.T) {
	rows := duplicates(t, []*kernel.Compiled{
		registration(t, "registration"),
		registration(t, "registration-copy"),
	})

	require.Len(t, rows, 1)
	assert.Equal(t, object.Identity{
		APIVersion: "opmodel.dev/v1alpha1",
		Kind:       "TransformerRegistration",
		Name:       "backup-system.k8up",
	}, rows[0].Identity)
	assert.Empty(t, rows[0].Identity.Namespace)
	assert.Equal(t, []object.Producer{
		{Component: "registration", Transformer: registrationTransformer, APIVersion: "opmodel.dev/v1alpha1"},
		{Component: "registration-copy", Transformer: registrationTransformer, APIVersion: "opmodel.dev/v1alpha1"},
	}, rows[0].Producers)
}

func TestDuplicates_ThreeObjectsTwoIdentities(t *testing.T) {
	rows := duplicates(t, []*kernel.Compiled{
		deployment(t, "web", "…/deployment@1.2.0", "web"),
		compiled(t, "web", "…/service@1.2.0",
			`{"apiVersion":"v1","kind":"Service","metadata":{"name":"web","namespace":"web-system"}}`),
		deployment(t, "web", "…/legacy-deployment@1.0.0", "web"),
	})

	require.Len(t, rows, 1)
	assert.Equal(t, "Deployment", rows[0].Identity.Kind)
	assert.Equal(t, "apps/v1 Deployment web-system/web", rows[0].Identity.String())
	assert.Len(t, rows[0].Producers, 2)
}

func TestDuplicates_CleanRenderReturnsNothing(t *testing.T) {
	rows := duplicates(t, []*kernel.Compiled{
		deployment(t, "web", "…/deployment@1.2.0", "web"),
		deployment(t, "api", "…/deployment@1.2.0", "api"),
		registration(t, "registration"),
	})

	assert.Empty(t, rows)
}

func TestDuplicates_ValueWithoutNameIsSkipped(t *testing.T) {
	nameless := compiled(t, "platform", "…/platform@1.0.0",
		`{"apiVersion":"opmodel.dev/v1alpha2","kind":"Platform","metadata":{"labels":{"tier":"core"}}}`)

	// A second nameless value of the same apiVersion and kind: if nameless
	// values were keyed, these two would form a row with an empty name.
	namelessCopy := compiled(t, "platform-copy", "…/platform@1.0.0",
		`{"apiVersion":"opmodel.dev/v1alpha2","kind":"Platform","metadata":{"labels":{"tier":"edge"}}}`)

	rows := duplicates(t, []*kernel.Compiled{
		nameless,
		namelessCopy,
		registration(t, "registration"),
		registration(t, "registration-copy"),
	})

	require.Len(t, rows, 1)
	assert.Equal(t, "TransformerRegistration", rows[0].Identity.Kind)
	for _, p := range rows[0].Producers {
		assert.NotEqual(t, "platform", p.Component)
		assert.NotEqual(t, "platform-copy", p.Component)
	}
}

// A value with a kind and no name, and one with a name and no kind, beside two
// objects that share an identity: the shared identity is returned and neither
// partial value contributes a row.
func TestDuplicates_ValueWithKindOnlyOrNameOnlyIsSkipped(t *testing.T) {
	rows := duplicates(t, []*kernel.Compiled{
		compiled(t, "kind-only", "…/a@1.0.0", `{"apiVersion":"v1","kind":"ConfigMap"}`),
		compiled(t, "kind-only-copy", "…/a@1.0.0", `{"apiVersion":"v1","kind":"ConfigMap"}`),
		compiled(t, "name-only", "…/b@1.0.0", `{"apiVersion":"v1","metadata":{"name":"x"}}`),
		compiled(t, "name-only-copy", "…/b@1.0.0", `{"apiVersion":"v1","metadata":{"name":"x"}}`),
		registration(t, "registration"),
		registration(t, "registration-copy"),
	})

	require.Len(t, rows, 1)
	assert.Equal(t, "TransformerRegistration", rows[0].Identity.Kind)
	assert.Len(t, rows[0].Producers, 2)
}

// TestDuplicates_JSONThatIsNotAnObjectIsSkipped covers the duplicate-object
// scenario "JSON that is not an object is ignored": a list, a string, null,
// bytes that do not parse and no bytes at all contribute nothing and raise no
// error and no panic.
func TestDuplicates_JSONThatIsNotAnObjectIsSkipped(t *testing.T) {
	for name, src := range map[string]string{
		"list":      `[{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"x"}}]`,
		"string":    `"ConfigMap"`,
		"null":      `null`,
		"truncated": `{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":`,
		"text":      `not json`,
		"empty":     ``,
	} {
		t.Run(name, func(t *testing.T) {
			rows := duplicates(t, []*kernel.Compiled{
				compiled(t, "odd", "…/odd@1.0.0", src),
				compiled(t, "odd-copy", "…/odd@1.0.0", src),
				registration(t, "registration"),
				nil,
				registration(t, "registration-copy"),
			})

			require.Len(t, rows, 1)
			assert.Equal(t, "TransformerRegistration", rows[0].Identity.Kind)
			assert.Equal(t, []object.Producer{
				{Component: "registration", Transformer: registrationTransformer, APIVersion: "opmodel.dev/v1alpha1"},
				{Component: "registration-copy", Transformer: registrationTransformer, APIVersion: "opmodel.dev/v1alpha1"},
			}, rows[0].Producers)
		})
	}
}

// A field of another type than a string reads as empty, as before: a numeric
// kind leaves no identity.
func TestDuplicates_FieldOfAnotherTypeReadsAsEmpty(t *testing.T) {
	rows := duplicates(t, []*kernel.Compiled{
		compiled(t, "a", "…/a@1.0.0", `{"apiVersion":"v1","kind":7,"metadata":{"name":"x"}}`),
		compiled(t, "b", "…/a@1.0.0", `{"apiVersion":"v1","kind":7,"metadata":{"name":"x"}}`),
		compiled(t, "c", "…/a@1.0.0", `{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":{"x":1}}}`),
		compiled(t, "d", "…/a@1.0.0", `{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":{"x":1}}}`),
	})

	assert.Empty(t, rows)
}

func TestDuplicates_OneNameInTwoNamespacesStaysDistinct(t *testing.T) {
	configMapIn := func(component, namespace string) *kernel.Compiled {
		return compiled(t, component, "…/configmap@1.0.0",
			`{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"x","namespace":"`+namespace+`"}}`)
	}

	rows := duplicates(t, []*kernel.Compiled{
		configMapIn("a", "a"),
		configMapIn("b", "b"),
	})

	assert.Empty(t, rows)
}

func TestDuplicateIdentitiesError_NamesTheIdentityOnceAndBothComponents(t *testing.T) {
	rows := duplicates(t, []*kernel.Compiled{
		registration(t, "registration"),
		registration(t, "registration-copy"),
	})
	err := &object.DuplicateIdentitiesError{Duplicates: rows}

	msg := err.Error()
	assert.Equal(t, 1, strings.Count(msg, "opmodel.dev/v1alpha1 TransformerRegistration backup-system.k8up"))
	assert.Contains(t, msg, "2 rendered objects share one identity")
	assert.Contains(t, msg, `component "registration" (`+registrationTransformer+`)`)
	assert.Contains(t, msg, `component "registration-copy" (`+registrationTransformer+`)`)
	assert.Contains(t, msg, " and ")
	assert.Len(t, strings.Split(msg, "\n"), 2)
}

func TestDuplicates_RowsFollowEachRendersOwnFirstSeenOrder(t *testing.T) {
	dupA := func() []*kernel.Compiled {
		return []*kernel.Compiled{
			deployment(t, "web", "…/deployment@1.2.0", "web"),
			deployment(t, "web", "…/legacy-deployment@1.0.0", "web"),
		}
	}
	dupB := func() []*kernel.Compiled {
		return []*kernel.Compiled{
			registration(t, "registration"),
			registration(t, "registration-copy"),
		}
	}

	first := duplicates(t, append(dupA(), dupB()...))
	second := duplicates(t, append(dupB(), dupA()...))

	require.Len(t, first, 2)
	require.Len(t, second, 2)
	assert.Equal(t, "Deployment", first[0].Identity.Kind)
	assert.Equal(t, "TransformerRegistration", first[1].Identity.Kind)
	assert.Equal(t, "TransformerRegistration", second[0].Identity.Kind)
	assert.Equal(t, "Deployment", second[1].Identity.Kind)
}

// configMap builds a ConfigMap whose apiVersion member is apiVersionMember, a
// JSON member such as `"apiVersion":"v1"`, or "" for an object with none.
func configMap(t *testing.T, component, apiVersionMember string) *kernel.Compiled {
	t.Helper()
	if apiVersionMember != "" {
		apiVersionMember += ","
	}
	return compiled(t, component, "…/configmap@1.0.0",
		`{`+apiVersionMember+`"kind":"ConfigMap","metadata":{"name":"x","namespace":"web-system"}}`)
}

func TestDuplicates_OneObjectUnderTwoVersionsOfItsGroup(t *testing.T) {
	rows := duplicates(t, []*kernel.Compiled{
		deploymentAt(t, "a", "…/deployment@1.0.0", "apps/v1", "web"),
		deploymentAt(t, "b", "…/legacy@1.0.0", "apps/v1beta2", "web"),
	})

	require.Len(t, rows, 1)
	assert.Equal(t, object.Identity{
		APIVersion: "apps/v1",
		Kind:       "Deployment",
		Namespace:  "web-system",
		Name:       "web",
	}, rows[0].Identity)
	assert.Equal(t, []object.Producer{
		{Component: "a", Transformer: "…/deployment@1.0.0", APIVersion: "apps/v1"},
		{Component: "b", Transformer: "…/legacy@1.0.0", APIVersion: "apps/v1beta2"},
	}, rows[0].Producers)
}

func TestDuplicates_OneKindAndNameInTwoGroupsStaysDistinct(t *testing.T) {
	widget := func(component, apiVersion string) *kernel.Compiled {
		return compiled(t, component, "…/widget@1.0.0",
			`{"apiVersion":"`+apiVersion+`","kind":"Widget","metadata":{"name":"web"}}`)
	}

	rows := duplicates(t, []*kernel.Compiled{
		widget("a", "a.example.com/v1"),
		widget("b", "b.example.com/v1"),
	})

	assert.Empty(t, rows)
}

func TestDuplicates_CoreGroupPairIsOneRow(t *testing.T) {
	rows := duplicates(t, []*kernel.Compiled{
		configMap(t, "a", `"apiVersion":"v1"`),
		configMap(t, "b", `"apiVersion":"v1"`),
	})

	require.Len(t, rows, 1)
	assert.Equal(t, "v1 ConfigMap web-system/x", rows[0].Identity.String())
	assert.Len(t, rows[0].Producers, 2)
}

func TestDuplicates_MissingAPIVersionFallsInTheCoreGroup(t *testing.T) {
	rows := duplicates(t, []*kernel.Compiled{
		configMap(t, "a", `"apiVersion":"v1"`),
		configMap(t, "b", ""),
	})

	require.Len(t, rows, 1)
	assert.Equal(t, "v1", rows[0].Identity.APIVersion)
	assert.Equal(t, "v1", rows[0].Producers[0].APIVersion)
	assert.Empty(t, rows[0].Producers[1].APIVersion)

	msg := (&object.DuplicateIdentitiesError{Duplicates: rows}).Error()
	assert.Contains(t, msg, `component "a" (…/configmap@1.0.0) as v1 and component "b" (…/configmap@1.0.0) as <no apiVersion>`)
}

func TestDuplicateIdentitiesError_NamesAVersionMismatch(t *testing.T) {
	rows := duplicates(t, []*kernel.Compiled{
		deploymentAt(t, "a", "…/deployment@1.0.0", "apps/v1", "web"),
		deploymentAt(t, "b", "…/legacy@1.0.0", "apps/v1beta2", "web"),
	})

	msg := (&object.DuplicateIdentitiesError{Duplicates: rows}).Error()
	assert.Equal(t, "2 rendered objects share one identity, so the last apply would silently overwrite the first:\n"+
		`  apps/v1 Deployment web-system/web rendered by component "a" (…/deployment@1.0.0) as apps/v1 and component "b" (…/legacy@1.0.0) as apps/v1beta2`,
		msg)
}

func TestDuplicateIdentitiesError_SameVersionRowCarriesNoVersions(t *testing.T) {
	rows := duplicates(t, []*kernel.Compiled{
		registration(t, "registration"),
		registration(t, "registration-copy"),
	})

	msg := (&object.DuplicateIdentitiesError{Duplicates: rows}).Error()
	assert.Equal(t, "2 rendered objects share one identity, so the last apply would silently overwrite the first:\n"+
		`  opmodel.dev/v1alpha1 TransformerRegistration backup-system.k8up rendered by `+
		`component "registration" (`+registrationTransformer+`) and `+
		`component "registration-copy" (`+registrationTransformer+`)`,
		msg)
	assert.NotContains(t, msg, " as ")
}
