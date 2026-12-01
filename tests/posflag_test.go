package ophio_test

import (
	"strings"
	"testing"

	"github.com/naja-go/ophio"
	"github.com/naja-go/ophio/providers/confmap"
	"github.com/naja-go/ophio/providers/posflag"
	"github.com/spf13/pflag"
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

	fs := &pflag.FlagSet{}
	fs.String("key.one-example", "val1", "")
	fs.String("key.two_example", "val2", "")
	fs.StringSlice("key.strings", []string{"1", "2", "3"}, "")
	fs.Int("key.int", 123, "")
	fs.IntSlice("key.ints", []int{1, 2, 3}, "")
	fs.Float64("key.float", 123.123, "")

	k := ophio.New(".")
	require.Nil(t, k.Load(posflag.Provider(fs, ".", k), nil))
	assert(t, k)

	// Test load with a custom flag callback.
	k = ophio.New(".")
	p := posflag.ProviderWithFlag(fs, ".", k, func(f *pflag.Flag) (string, any) {
		return f.Name, posflag.FlagVal(fs, f)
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

	fs := &pflag.FlagSet{}
	fs.String("key.one-example", "a posflag value", "")
	fs.String("key.two_example", "a posflag value", "")

	k := ophio.New(".")

	err := k.Load(confmap.Provider(exampleKeys, "."), nil)
	require.Nil(t, err)

	err = k.Load(posflag.ProviderWithValue(fs, ".", k, posflagCallback), nil)
	require.Nil(t, err)

	require.Equal(t, exampleKeys, k.All())
}

func TestIssue100(t *testing.T) {
	var err error
	f := &pflag.FlagSet{}
	f.StringToString("string", map[string]string{"k": "v"}, "")
	f.StringToInt("int", map[string]int{"k": 1}, "")
	f.StringToInt64("int64", map[string]int64{"k": 2}, "")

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
