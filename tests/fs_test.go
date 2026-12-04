package ophio_test

import (
	"fmt"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/naja-go/ophio"
	"github.com/naja-go/ophio/parsers/json"
	"github.com/naja-go/ophio/providers/fs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFSProvider(t *testing.T) {
	var (
		assert = assert.New(t)
	)

	cases := []Case{
		{ophio: ophio.New("."), file: "mock.json", parser: json.Parser(), typeName: "json"},
	}

	// load file system
	testFS := os.DirFS("../mock")

	for _, c := range cases {
		// Test fs.FS before setting up ophio
		err := fstest.TestFS(testFS, c.file)
		require.NoError(t, err, "failed asserting file existence in fs.FS")

		// ophio setup
		p := fs.Provider(testFS, c.file)
		err = c.ophio.Load(p, c.parser)
		require.NoError(t, err, fmt.Sprintf("error loading: %v", c.file))

		// Type.
		require.Equal(t, c.typeName, c.ophio.Get("type"))

		assert.Equal(nil, c.ophio.Get("xxx"))
		assert.Equal(make(map[string]any), c.ophio.Get("empty"))

		assert.Equal(1234, val[int](c.ophio, "parent1.id"))
		assert.Equal("parent1", val[string](c.ophio, "parent1.name"))
		assert.Equal([]string{"red", "blue", "orange"}, val[[]string](c.ophio, "orphan"))
		assert.Equal(map[string]string{"key1": "val1", "key2": "val2", "key3": "val3"}, val[map[string]string](c.ophio, "parent1.strmap"))
		assert.Equal(3*time.Second, val[time.Duration](c.ophio, "duration"))
		assert.ErrorIs(lookupErr[int](c.ophio, "xxxx"), ophio.ErrNotFound)

		assert.Equal([]string{"key1", "key2", "key3"}, c.ophio.MapKeys("parent1.strmap"), "map keys mismatch")
	}
}
