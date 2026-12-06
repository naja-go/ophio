package ophio_test

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/naja-go/gpflag"
	"github.com/naja-go/gpflag/pkg/types"
	"github.com/naja-go/ophio"
	"github.com/naja-go/ophio/providers/confmap"
	"github.com/naja-go/ophio/providers/posflag"
	"github.com/stretchr/testify/require"
)

func posflagCallback(key string, value string) (string, any) {
	return strings.ReplaceAll(key, "-", "_"), value
}

func TestLoad(t *testing.T) {
	assert := func(t *testing.T, op *ophio.Ophio) {
		require.Equal(t, val[string](op, "key.one-example"), "val1")
		require.Equal(t, val[string](op, "key.two_example"), "val2")
		require.Equal(t, val[[]string](op, "key.strings"), []string{"1", "2", "3"})
		require.Equal(t, val[int](op, "key.int"), 123)
		require.Equal(t, val[[]int](op, "key.ints"), []int{1, 2, 3})
		require.Equal(t, val[float64](op, "key.float"), 123.123)
	}

	fs := gpflag.NewFlagSet("test", gpflag.ContinueOnError)
	fs.New("key.one-example", "val1", "")
	fs.New("key.two_example", "val2", "")
	fs.New("key.strings", []string{"1", "2", "3"}, "")
	fs.New("key.int", 123, "")
	fs.New("key.ints", []int{1, 2, 3}, "")
	fs.New("key.float", 123.123, "")

	k := ophio.New(".")
	require.Nil(t, k.Load(posflag.Provider(fs, ".", k), nil))
	assert(t, k)

	// Test load with a custom flag callback.
	k = ophio.New(".")
	p := posflag.ProviderWithFlag(fs, ".", k, func(f *gpflag.Flag) (string, any) {
		return f.Name, posflag.FlagVal(f)
	})
	require.Nil(t, k.Load(p, nil), nil)
	assert(t, k)

	// Test load with a custom key, val callback.
	k = ophio.New(".")
	p = posflag.ProviderWithValue(fs, ".", k, func(key, val string) (string, any) {
		if key == "key.float" {
			return "", val
		}
		return key, val
	})
	require.Nil(t, k.Load(p, nil), nil)
	require.Equal(t, val[string](k, "key.one-example"), "val1")
	require.Equal(t, val[string](k, "key.two_example"), "val2")
	require.Equal(t, val[string](k, "key.int"), "123")
	require.Equal(t, val[string](k, "key.ints"), "[1,2,3]")
	require.Equal(t, val[string](k, "key.float"), "")
}

func TestIssue90(t *testing.T) {
	exampleKeys := map[string]any{
		"key.one_example": "a struct value",
		"key.two_example": "b struct value",
	}

	fs := gpflag.NewFlagSet("test", gpflag.ContinueOnError)
	fs.New("key.one-example", "a posflag value", "")
	fs.New("key.two_example", "a posflag value", "")

	k := ophio.New(".")

	err := k.Load(confmap.Provider(exampleKeys, "."), nil)
	require.Nil(t, err)

	err = k.Load(posflag.ProviderWithValue(fs, ".", k, posflagCallback), nil)
	require.Nil(t, err)

	require.Equal(t, exampleKeys, k.All())
}

func TestIssue100(t *testing.T) {
	var err error
	f := gpflag.NewFlagSet("test", gpflag.ContinueOnError)
	f.New("string", map[string]string{"k": "v"}, "")
	f.New("int", map[string]int{"k": 1}, "")
	f.New("int64", map[string]int64{"k": 2}, "")

	k := ophio.New(".")

	err = k.Load(posflag.Provider(f, ".", k), nil)
	require.Nil(t, err)

	type Maps struct {
		String map[string]string
		Int    map[string]int
		Int64  map[string]int64
	}
	maps := new(Maps)

	err = k.Unmarshal("", maps)
	require.Nil(t, err)

	require.Equal(t, map[string]string{"k": "v"}, maps.String)
	require.Equal(t, map[string]int{"k": 1}, maps.Int)
	require.Equal(t, map[string]int64{"k": 2}, maps.Int64)
}

func TestFlagVal(t *testing.T) {
	type level string

	fs := gpflag.NewFlagSet("test", gpflag.ContinueOnError)
	fs.New("int", 8080, "")
	fs.New("uint16", uint16(80), "")
	fs.New("bool", true, "")
	fs.New("duration", 90*time.Second, "")
	fs.New("ip", net.ParseIP("10.0.0.1"), "")
	fs.New("strings", []string{"a", "b"}, "")
	fs.New("map", map[string]int{"a": 1}, "")
	fs.New("level", level("debug"), "")

	var (
		count types.Count
		hex   types.Hex
		array types.StringArray
		at    = types.Time{Formats: []string{time.DateOnly}}
	)
	fs.NewVar(&count, "count", types.Count(0), "")
	fs.NewVar(&hex, "hex", types.Hex{}, "")
	fs.NewVar(&array, "array", types.StringArray{}, "")
	fs.NewVar(&at, "at", at, "")

	require.NoError(t, fs.Parse([]string{
		"--count", "--count", "--hex", "0aff", "--array", "x,y", "--array", "z", "--at", "2026-01-02",
	}))

	for name, want := range map[string]any{
		// Flags of a native type keep that type.
		"int":      8080,
		"uint16":   uint16(80),
		"bool":     true,
		"duration": 90 * time.Second,
		"ip":       net.ParseIP("10.0.0.1"),
		"strings":  []string{"a", "b"},
		"map":      map[string]int{"a": 1},
		"level":    level("debug"),

		// Custom Values are the builtin type they are made of.
		"count": 2,
		"hex":   []byte{0x0a, 0xff},
		"array": []string{"x,y", "z"},

		// Any other custom Value is its text.
		"at": "2026-01-02T00:00:00Z",
	} {
		require.Equal(t, want, posflag.FlagVal(fs.Lookup(name)), name)
	}

	// The values are read back by Lookup as their flag's type.
	k := ophio.New(".")
	require.NoError(t, k.Load(posflag.Provider(fs, ".", k), nil))
	require.Equal(t, 2, val[int](k, "count"))
	require.Equal(t, 90*time.Second, val[time.Duration](k, "duration"))
	require.Equal(t, net.ParseIP("10.0.0.1"), val[net.IP](k, "ip"))
	require.Equal(t, []string{"x,y", "z"}, val[[]string](k, "array"))
	require.Equal(t, map[string]int{"a": 1}, val[map[string]int](k, "map"))
	require.Equal(t, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), val[time.Time](k, "at"))

	// What FlagVal returns does not share storage with the flag.
	posflag.FlagVal(fs.Lookup("hex")).([]byte)[0] = 0
	posflag.FlagVal(fs.Lookup("array")).([]string)[0] = "changed"
	require.Equal(t, types.Hex{0x0a, 0xff}, hex)
	require.Equal(t, types.StringArray{"x,y", "z"}, array)
}
