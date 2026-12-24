package kernel_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/mod/module"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/helper/platformmodule"
	"github.com/open-platform-model/library/opm/kernel"
	"github.com/open-platform-model/library/opm/schema"
)

// silentRegistry accepts connections and never answers one. It returns its
// host, and shortens the response header wait of http.DefaultTransport, which
// the library's registry clients take over, for the length of the test.
func silentRegistry(t *testing.T) string {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	done := make(chan struct{})
	go func() {
		defer close(done)
		var held []net.Conn
		for {
			c, err := ln.Accept()
			if err != nil {
				break
			}
			held = append(held, c)
		}
		for _, c := range held {
			_ = c.Close()
		}
	}()

	prev := http.DefaultTransport
	short := prev.(*http.Transport).Clone()
	short.ResponseHeaderTimeout = 300 * time.Millisecond
	http.DefaultTransport = short
	t.Cleanup(func() {
		http.DefaultTransport = prev
		_ = ln.Close()
		<-done
	})
	return ln.Addr().String()
}

// Every registry client the library builds gives up on a registry that does
// not answer, names it, and classifies the failure as unreachable.
func TestRegistryThatNeverAnswers(t *testing.T) {
	host := silentRegistry(t)
	mapping := host + "+insecure"
	ctx := context.Background()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"cue.mod/module.cue": `module: "example.com/inst@v0"
language: version: "v0.17.0"
deps: "example.com/dep@v0": v: "v0.1.0"
`,
		"instance.cue": "package instance\n\nimport dep \"example.com/dep@v0\"\n\nx: dep.x\n",
		"values.cue":   "package instance\n\nimport dep \"example.com/dep@v0\"\n\nvalues: dep.x\n",
	})

	calls := map[string]func(t *testing.T) error{
		"kernel module fetch": func(*testing.T) error {
			_, err := kernel.New(kernel.WithRegistry(mapping)).AcquireModuleFromRegistry(ctx, "example.com/dep@v0", "v0.1.0")
			return err
		},
		"kernel without a shared client": func(t *testing.T) error {
			t.Setenv("CUE_REGISTRY", mapping)
			_, err := (&kernel.Kernel{}).AcquireModuleFromRegistry(ctx, "example.com/dep@v0", "v0.1.0")
			return err
		},
		"directory load": func(*testing.T) error {
			_, err := kernel.New(kernel.WithRegistry(mapping)).AcquireModuleFromDir(ctx, dir)
			return err
		},
		"directory load without a shared client": func(t *testing.T) error {
			t.Setenv("CUE_REGISTRY", mapping)
			_, err := (&kernel.Kernel{}).AcquireModuleFromDir(ctx, dir)
			return err
		},
		"values file import without a shared client": func(t *testing.T) error {
			t.Setenv("CUE_REGISTRY", mapping)
			k := &kernel.Kernel{}
			src, err := k.LoadSourceFromFile(dir + "/values.cue")
			require.NoError(t, err)
			return k.ValidateConfigDetailed(cuecontext.New().CompileString("{...}"), []kernel.Source{src})
		},
		"schema load": func(*testing.T) error {
			_, err := schema.OCILoader{Registry: mapping}.Load(cuecontext.New())
			return err
		},
		"platform module helper": func(t *testing.T) error {
			src, err := platformmodule.NewRegistry(platformmodule.RegistryConfig{Registry: mapping})
			require.NoError(t, err)
			mv, err := module.NewVersion("example.com/dep@v0", "v0.1.0")
			require.NoError(t, err)
			_, err = src.ModFile(ctx, mv)
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			t.Setenv("CUE_CACHE_DIR", t.TempDir())
			result := make(chan error, 1)
			go func() { result <- call(t) }()
			var err error
			select {
			case err = <-result:
			case <-time.After(20 * time.Second):
				t.Fatal("the call still waits for the registry")
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), "registry "+host+" timed out")
			if name == "platform module helper" {
				err = oerrors.Classify(err) // the helper returns the raw error
			}
			assert.ErrorIs(t, err, oerrors.ErrTransient)
			var fe *oerrors.FetchError
			require.ErrorAs(t, err, &fe)
			assert.Equal(t, oerrors.FetchUnreachable, fe.Kind)
		})
	}
}
