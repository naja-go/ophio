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

		// Int.
		assert.Equal(int64(0), c.ophio.Int64("xxxx"))
		assert.Equal(int64(1234), c.ophio.Int64("parent1.id"))

		assert.Equal(int(0), c.ophio.Int("xxxx"))
		assert.Equal(int(1234), c.ophio.Int("parent1.id"))

		assert.Equal([]int64{}, c.ophio.Int64s("xxxx"))
		assert.Equal([]int64{1, 2, 3}, c.ophio.Int64s("parent1.child1.grandchild1.ids"))

		assert.Equal(map[string]int64{"key1": 1, "key2": 1, "key3": 1}, c.ophio.Int64Map("parent1.intmap"))
		assert.Equal(map[string]int64{}, c.ophio.Int64Map("parent1.boolmap"))
		assert.Equal(map[string]int64{}, c.ophio.Int64Map("xxxx"))
		assert.Equal(map[string]int64{"key1": 1, "key2": 1, "key3": 1}, c.ophio.Int64Map("parent1.floatmap"))

		assert.Equal([]int{1, 2, 3}, c.ophio.Ints("parent1.child1.grandchild1.ids"))
		assert.Equal([]int{}, c.ophio.Ints("xxxx"))

		assert.Equal(map[string]int{"key1": 1, "key2": 1, "key3": 1}, c.ophio.IntMap("parent1.intmap"))
		assert.Equal(map[string]int{}, c.ophio.IntMap("parent1.boolmap"))
		assert.Equal(map[string]int{}, c.ophio.IntMap("xxxx"))

		// Float.
		assert.Equal(float64(0), c.ophio.Float64("xxx"))
		assert.Equal(float64(1234), c.ophio.Float64("parent1.id"))

		assert.Equal([]float64{}, c.ophio.Float64s("xxxx"))
		assert.Equal([]float64{1, 2, 3}, c.ophio.Float64s("parent1.child1.grandchild1.ids"))

		assert.Equal(map[string]float64{"key1": 1, "key2": 1, "key3": 1}, c.ophio.Float64Map("parent1.intmap"))
		assert.Equal(map[string]float64{"key1": 1.1, "key2": 1.2, "key3": 1.3}, c.ophio.Float64Map("parent1.floatmap"))
		assert.Equal(map[string]float64{}, c.ophio.Float64Map("parent1.boolmap"))
		assert.Equal(map[string]float64{}, c.ophio.Float64Map("xxxx"))

		// String and bytes.
		assert.Equal([]byte{}, c.ophio.Bytes("xxxx"))
		assert.Equal([]byte("parent1"), c.ophio.Bytes("parent1.name"))

		assert.Equal("", c.ophio.String("xxxx"))
		assert.Equal("parent1", c.ophio.String("parent1.name"))

		assert.Equal([]string{}, c.ophio.Strings("xxxx"))
		assert.Equal([]string{"red", "blue", "orange"}, c.ophio.Strings("orphan"))

		assert.Equal(map[string]string{"key1": "val1", "key2": "val2", "key3": "val3"}, c.ophio.StringMap("parent1.strmap"))
		assert.Equal(map[string][]string{"key1": {"val1", "val2", "val3"}, "key2": {"val4", "val5"}}, c.ophio.StringsMap("parent1.strsmap"))
		assert.Equal(map[string]string{}, c.ophio.StringMap("xxxx"))
		assert.Equal(map[string]string{}, c.ophio.StringMap("parent1.intmap"))

		// Bools.
		assert.Equal(false, c.ophio.Bool("xxxx"))
		assert.Equal(false, c.ophio.Bool("type"))
		assert.Equal(true, c.ophio.Bool("parent1.child1.grandchild1.on"))
		assert.Equal(true, c.ophio.Bool("strbool"))

		assert.Equal([]bool{}, c.ophio.Bools("xxxx"))
		assert.Equal([]bool{true, false, true}, c.ophio.Bools("bools"))
		assert.Equal([]bool{true, false, true}, c.ophio.Bools("intbools"))
		assert.Equal([]bool{true, true, false}, c.ophio.Bools("strbools"))

		assert.Equal(map[string]bool{"ok1": true, "ok2": true, "notok3": false}, c.ophio.BoolMap("parent1.boolmap"))
		assert.Equal(map[string]bool{"key1": true, "key2": true, "key3": true}, c.ophio.BoolMap("parent1.intmap"))
		assert.Equal(map[string]bool{}, c.ophio.BoolMap("xxxx"))

		// Others.
		assert.Equal(time.Duration(1234), c.ophio.Duration("parent1.id"))
		assert.Equal(time.Duration(0), c.ophio.Duration("xxxx"))
		assert.Equal(time.Second*3, c.ophio.Duration("duration"))

		assert.Equal(time.Time{}, c.ophio.Time("xxxx", "2006-01-02"))
		assert.Equal(time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC), c.ophio.Time("time", "2006-01-02"))

		assert.Equal([]string{}, c.ophio.MapKeys("xxxx"), "map keys mismatch")
		assert.Equal([]string{"bools", "duration", "empty", "intbools", "negative_int", "orphan", "parent1", "parent2", "strbool", "strbools", "time", "type"},
			c.ophio.MapKeys(""), "map keys mismatch")
		assert.Equal([]string{"key1", "key2", "key3"}, c.ophio.MapKeys("parent1.strmap"), "map keys mismatch")

		// Attempt to parse int=1234 as a Unix timestamp.
		assert.Equal(time.Date(1970, 1, 1, 0, 20, 34, 0, time.UTC), c.ophio.Time("parent1.id", "").UTC())
	}
}
