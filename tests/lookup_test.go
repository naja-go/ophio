package ophio_test

import (
	"testing"
	"time"

	"github.com/naja-go/ophio"
	"github.com/naja-go/ophio/parsers/toml"
	"github.com/naja-go/ophio/parsers/yaml"
	"github.com/naja-go/ophio/providers/rawbytes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type port uint16

// lookup checks that a key path is read as want, as the type of want.
func lookup[T any](t *testing.T, k *ophio.Ophio, path string, want T) {
	t.Helper()
	got, err := k.Lookup[T](path)
	if assert.NoError(t, err, path) {
		assert.Equal(t, want, got, path)
	}
}

// The files of every parser read the same through Lookup, whatever types the
// parser gives its values.
func TestLookupParsers(t *testing.T) {
	for _, c := range cases {
		t.Run(c.typeName, func(t *testing.T) {
			lookup(t, c.ophio, "type", c.typeName)
			lookup(t, c.ophio, "parent1.id", 1234)
			lookup(t, c.ophio, "parent1.id", int64(1234))
			lookup(t, c.ophio, "parent1.id", 1234.0)
			lookup(t, c.ophio, "parent1.id", port(1234))
			lookup(t, c.ophio, "parent1.id", "1234")
			lookup(t, c.ophio, "negative_int", -1234)
			lookup(t, c.ophio, "parent1.name", "parent1")
			lookup(t, c.ophio, "parent1.name", []byte("parent1"))
			lookup(t, c.ophio, "parent1.child1.grandchild1.on", true)
			lookup(t, c.ophio, "strbool", true)
			lookup(t, c.ophio, "duration", 3*time.Second)

			lookup(t, c.ophio, "orphan", []string{"red", "blue", "orange"})
			lookup(t, c.ophio, "parent1.child1.grandchild1.ids", []int{1, 2, 3})
			lookup(t, c.ophio, "parent1.child1.grandchild1.ids", []float64{1, 2, 3})
			lookup(t, c.ophio, "bools", []bool{true, false, true})
			lookup(t, c.ophio, "intbools", []bool{true, false, true})
			lookup(t, c.ophio, "strbools", []bool{true, true, false})

			lookup(t, c.ophio, "parent1.strmap", map[string]string{"key1": "val1", "key2": "val2", "key3": "val3"})
			lookup(t, c.ophio, "parent1.strsmap", map[string][]string{"key1": {"val1", "val2", "val3"}, "key2": {"val4", "val5"}})
			lookup(t, c.ophio, "parent1.intmap", map[string]int{"key1": 1, "key2": 1, "key3": 1})
			lookup(t, c.ophio, "parent1.floatmap", map[string]float64{"key1": 1.1, "key2": 1.2, "key3": 1.3})
			lookup(t, c.ophio, "parent1.boolmap", map[string]bool{"ok1": true, "ok2": true, "notok3": false})

			assert.ErrorIs(t, lookupErr[string](c.ophio, "xxxx"), ophio.ErrNotFound)
			assert.Error(t, lookupErr[int](c.ophio, "parent1.name"))
			assert.Error(t, lookupErr[map[string]int](c.ophio, "parent1.strmap"))
			assert.Error(t, lookupErr[map[string]bool](c.ophio, "parent1.floatmap"))
		})
	}
}

// Parsers that have a timestamp type give a time.Time, which is read as it is.
func TestLookupNativeTime(t *testing.T) {
	want := time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)

	k := ophio.New(".")
	require.NoError(t, k.Load(rawbytes.Provider([]byte("at = 2026-01-02T15:04:05Z\n")), toml.Parser()))
	got, err := k.Lookup[time.Time]("at")
	require.NoError(t, err)
	assert.True(t, want.Equal(got), got)

	k = ophio.New(".")
	require.NoError(t, k.Load(rawbytes.Provider([]byte("at: 2026-01-02T15:04:05Z\n")), yaml.Parser()))
	got, err = k.Lookup[time.Time]("at")
	require.NoError(t, err)
	assert.True(t, want.Equal(got), got)
}

func TestGetAndMapKeys(t *testing.T) {
	for _, c := range cases {
		assert.Equal(t, nil, c.ophio.Get("xxx"))
		assert.Equal(t, make(map[string]any), c.ophio.Get("empty"))

		assert.Equal(t, []string{}, c.ophio.MapKeys("xxxx"), "map keys mismatch")
		assert.Equal(t, []string{"bools", "duration", "empty", "intbools", "negative_int", "orphan", "parent1", "parent2", "strbool", "strbools", "time", "type"},
			c.ophio.MapKeys(""), "map keys mismatch")
		assert.Equal(t, []string{"key1", "key2", "key3"}, c.ophio.MapKeys("parent1.strmap"), "map keys mismatch")
	}
}
