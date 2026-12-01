package ophio_test

import (
	"errors"
	"net"
	"testing"
	"time"

	"github.com/naja-go/codec"
	"github.com/naja-go/ophio"
	"github.com/naja-go/ophio/parsers/toml"
	"github.com/naja-go/ophio/parsers/yaml"
	"github.com/naja-go/ophio/providers/confmap"
	"github.com/naja-go/ophio/providers/rawbytes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	port uint16
	conf struct{ Port int }
)

func lookupFixture(t *testing.T) *ophio.Ophio {
	t.Helper()
	k := ophio.New(".")
	require.NoError(t, k.Load(confmap.Provider(map[string]any{
		"int":     42,
		"float":   8080.0,
		"frac":    80.5,
		"numstr":  "8080",
		"str":     "hello",
		"bool":    true,
		"zero":    0,
		"false":   false,
		"null":    nil,
		"dur":     "1m30s",
		"at":      "2026-11-18T10:00:00Z",
		"ip":      "10.0.0.1",
		"list":    []any{1, "2", 3.0},
		"badlist": []any{1, "x"},
		"strs":    []string{"a", "b"},
		"empty":   []any{},
		"nested":  map[string]any{"a": 1, "b": "2", "sub": map[string]any{"x": []any{"y"}}},
		"limits":  map[string]any{"cpu": 2, "memory": "512"},
	}, "."), nil))
	return k
}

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

func TestLookupScalars(t *testing.T) {
	k := lookupFixture(t)

	lookup(t, k, "int", 42)
	lookup(t, k, "int", int8(42))
	lookup(t, k, "int", uint64(42))
	lookup(t, k, "int", 42.0)
	lookup(t, k, "int", "42")
	lookup(t, k, "float", 8080)
	lookup(t, k, "numstr", 8080)
	lookup(t, k, "numstr", port(8080))
	lookup(t, k, "frac", 80.5)
	lookup(t, k, "str", "hello")
	lookup(t, k, "bool", true)
	lookup(t, k, "bool", "true")

	// A value set to its zero value is a value like any other.
	lookup(t, k, "zero", 0)
	lookup(t, k, "false", false)

	lookup(t, k, "dur", 90*time.Second)
	lookup(t, k, "at", time.Date(2026, 11, 18, 10, 0, 0, 0, time.UTC))
	lookup(t, k, "ip", net.ParseIP("10.0.0.1"))
}

func TestLookupCollections(t *testing.T) {
	k := lookupFixture(t)

	lookup(t, k, "list", []int{1, 2, 3})
	lookup(t, k, "list", []string{"1", "2", "3"})
	lookup(t, k, "list", []any{1, "2", 3.0})
	lookup(t, k, "strs", []string{"a", "b"})
	lookup(t, k, "empty", []int{})
	lookup(t, k, "limits", map[string]int{"cpu": 2, "memory": 512})
	lookup(t, k, "nested.sub", map[string][]string{"x": {"y"}})
	lookup(t, k, "nested", map[string]any{"a": 1, "b": "2", "sub": map[string]any{"x": []any{"y"}}})

	// The empty path is the whole configuration.
	all, err := k.Lookup[map[string]any]("")
	require.NoError(t, err)
	assert.Equal(t, k.Raw(), all)
}

func TestLookupErrors(t *testing.T) {
	k := lookupFixture(t)

	for _, tt := range []struct {
		err  error
		want string
	}{
		{lookupErr[int](k, "str"), `ophio: key "str": must be an integer`},
		{lookupErr[int](k, "frac"), `ophio: key "frac": must be an integer`},
		{lookupErr[int8](k, "numstr"), `ophio: key "numstr": out of range for int8`},
		{lookupErr[uint](k, "list"), `ophio: key "list": cannot convert a value of type []interface {} to uint`},
		{lookupErr[bool](k, "str"), `ophio: key "str": must be true or false`},
		{lookupErr[time.Duration](k, "int"), `ophio: key "int": must be a duration like "30s" or "5m"`},
		{lookupErr[[]int](k, "badlist"), `ophio: key "badlist": index 1: must be an integer`},
		{lookupErr[[]int](k, "int"), `ophio: key "int": cannot convert a value of type int to []int`},
		{lookupErr[map[string]int](k, "nested"), `ophio: key "nested": key "sub": cannot convert a value of type map[string]interface {} to int`},
		{lookupErr[int](k, "missing"), `ophio: key "missing": not found`},
		{lookupErr[int](k, "null"), `ophio: key "null": not found`},
	} {
		require.Error(t, tt.err)
		assert.Equal(t, tt.want, tt.err.Error())

		var lookupError *ophio.LookupError
		assert.ErrorAs(t, tt.err, &lookupError)
	}

	// A failed lookup gives the zero value.
	got, err := k.Lookup[[]int]("badlist")
	assert.Error(t, err)
	assert.Nil(t, got)
}

func TestLookupNotFound(t *testing.T) {
	k := lookupFixture(t)

	for _, err := range []error{
		lookupErr[int](k, "missing"),
		lookupErr[any](k, "missing"),
		lookupErr[[]string](k, "missing"),
		lookupErr[map[string]any](k, "nested.missing"),
		lookupErr[string](k, "null"),
	} {
		assert.ErrorIs(t, err, ophio.ErrNotFound)

		var lookupError *ophio.LookupError
		if assert.ErrorAs(t, err, &lookupError) {
			assert.NotEmpty(t, lookupError.Path)
		}
	}

	// A key set to nothing is there when it is asked for as it is stored.
	lookup[any](t, k, "null", nil)

	// Other failures are not "not found".
	assert.NotErrorIs(t, lookupErr[int](k, "str"), ophio.ErrNotFound)
	assert.NotErrorIs(t, lookupErr[[]int](k, "badlist"), ophio.ErrNotFound)
}

func TestLookupUnsupportedType(t *testing.T) {
	k := lookupFixture(t)

	for _, err := range []error{
		lookupErr[conf](k, "nested"),
		lookupErr[*int](k, "int"),
		lookupErr[[]conf](k, "list"),
		lookupErr[map[int]string](k, "nested"),
	} {
		assert.ErrorIs(t, err, codec.ErrUnsupported)
	}
	assert.True(t, errors.Is(lookupErr[conf](k, "missing"), ophio.ErrNotFound))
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

// Lookup converts stored values in place rather than from a deep copy, so
// what it returns must not share storage with the configuration.
func TestLookupDoesNotAlias(t *testing.T) {
	k := ophio.New(".")
	require.NoError(t, k.Load(confmap.Provider(map[string]any{
		"list":   []any{"a", []any{"b"}},
		"strs":   []string{"a", "b"},
		"nested": map[string]any{"inner": map[string]any{"x": 1}},
		"lists":  map[string]any{"l": []any{[]any{"b"}}},
	}, "."), nil))

	val[[]any](k, "list")[1].([]any)[0] = "changed"
	val[any](k, "list").([]any)[0] = "changed"
	val[[]string](k, "strs")[0] = "changed"
	val[map[string]any](k, "nested")["inner"].(map[string]any)["x"] = 2
	val[map[string]any](k, "")["nested"].(map[string]any)["inner"] = "changed"
	val[map[string][]any](k, "lists")["l"][0].([]any)[0] = "changed"

	assert.Equal(t, []any{"a", []any{"b"}}, k.Get("list"))
	assert.Equal(t, []string{"a", "b"}, k.Get("strs"))
	assert.Equal(t, 1, k.Get("nested.inner.x"))
	assert.Equal(t, []any{[]any{"b"}}, k.Get("lists.l"))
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
