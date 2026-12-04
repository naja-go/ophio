package ophio_test

import (
	"errors"
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/naja-go/codec"
	"github.com/naja-go/ophio"
)

type (
	port uint16
	conf struct{ Port int }
	tree []tree
)

// mapProvider is a Provider of a nested config map.
type mapProvider map[string]any

func (p mapProvider) Read() (map[string]any, error) { return p, nil }
func (p mapProvider) ReadBytes() ([]byte, error)    { return nil, errors.New("not supported") }

func load(t *testing.T, config map[string]any) *ophio.Ophio {
	t.Helper()
	k := ophio.New(".")
	if err := k.Load(mapProvider(config), nil); err != nil {
		t.Fatal(err)
	}
	return k
}

func fixture(t *testing.T) *ophio.Ophio {
	t.Helper()
	return load(t, map[string]any{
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
		"stamp":   time.Date(2026, 11, 18, 10, 0, 0, 0, time.UTC),
		"ip":      "10.0.0.1",
		"list":    []any{1, "2", 3.0},
		"badlist": []any{1, "x"},
		"strs":    []string{"a", "b"},
		"empty":   []any{},
		"nested":  map[string]any{"a": 1, "b": "2", "sub": map[string]any{"x": []any{"y"}}},
		"limits":  map[string]any{"cpu": 2, "memory": "512"},
	})
}

// lookup checks that a key path is read as want, as the type of want.
func lookup[T any](t *testing.T, k *ophio.Ophio, path string, want T) {
	t.Helper()
	got, err := k.Lookup[T](path)
	if err != nil {
		t.Errorf("Lookup[%s](%q): %v", reflect.TypeFor[T](), path, err)
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Lookup[%s](%q) = %#v, want %#v", reflect.TypeFor[T](), path, got, want)
	}
}

// lookupErr returns the error of looking a key path up as a T, which has to
// be a *LookupError for that path that comes with the zero T.
func lookupErr[T any](t *testing.T, k *ophio.Ophio, path string) error {
	t.Helper()
	got, err := k.Lookup[T](path)
	if err == nil {
		t.Errorf("Lookup[%s](%q) = %#v, want an error", reflect.TypeFor[T](), path, got)
		return errors.New("no error")
	}
	if !reflect.ValueOf(&got).Elem().IsZero() {
		t.Errorf("Lookup[%s](%q) = %#v with an error, want the zero value", reflect.TypeFor[T](), path, got)
	}
	if e, ok := errors.AsType[*ophio.LookupError](err); !ok || e.Path != path {
		t.Errorf("Lookup[%s](%q) error is %#v, want a *LookupError for the path", reflect.TypeFor[T](), path, err)
	}
	return err
}

func TestLookupScalars(t *testing.T) {
	k := fixture(t)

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
	lookup(t, k, "str", []byte("hello"))
	lookup(t, k, "bool", true)
	lookup(t, k, "bool", "true")

	// A value set to its zero value is a value like any other.
	lookup(t, k, "zero", 0)
	lookup(t, k, "false", false)

	at := time.Date(2026, 11, 18, 10, 0, 0, 0, time.UTC)
	lookup(t, k, "dur", 90*time.Second)
	lookup(t, k, "at", at)
	lookup(t, k, "stamp", at)
	lookup(t, k, "ip", net.ParseIP("10.0.0.1"))
}

func TestLookupCollections(t *testing.T) {
	k := fixture(t)

	lookup(t, k, "list", []int{1, 2, 3})
	lookup(t, k, "list", []string{"1", "2", "3"})
	lookup(t, k, "list", []any{1, "2", 3.0})
	lookup(t, k, "strs", []string{"a", "b"})
	lookup(t, k, "empty", []int{})
	lookup(t, k, "limits", map[string]int{"cpu": 2, "memory": 512})
	lookup(t, k, "nested.sub", map[string][]string{"x": {"y"}})
	lookup(t, k, "nested.sub.x", []string{"y"})
	lookup(t, k, "nested", map[string]any{"a": 1, "b": "2", "sub": map[string]any{"x": []any{"y"}}})
}

// The empty path is the whole configuration.
func TestLookupEmptyPath(t *testing.T) {
	k := load(t, map[string]any{"a": 1, "b": map[string]any{"c": "2"}})

	lookup(t, k, "", map[string]any{"a": 1, "b": map[string]any{"c": "2"}})
	lookup(t, k, "", k.Raw())
	lookup[any](t, k, "", map[string]any{"a": 1, "b": map[string]any{"c": "2"}})

	err := lookupErr[map[string]int](t, k, "")
	if want := `ophio: key "": key "b": cannot convert a value of type map[string]interface {} to int`; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
	if errors.Is(lookupErr[int](t, k, ""), ophio.ErrNotFound) {
		t.Error("the empty path is reported as not found")
	}

	// It is there even when nothing is loaded.
	lookup(t, ophio.New("."), "", map[string]any{})
}

func TestLookupErrors(t *testing.T) {
	k := fixture(t)

	for _, tt := range []struct {
		err  error
		want string
	}{
		{lookupErr[int](t, k, "str"), `ophio: key "str": must be an integer`},
		{lookupErr[int](t, k, "frac"), `ophio: key "frac": must be an integer`},
		{lookupErr[int8](t, k, "numstr"), `ophio: key "numstr": out of range for int8`},
		{lookupErr[uint](t, k, "list"), `ophio: key "list": cannot convert a value of type []interface {} to uint`},
		{lookupErr[bool](t, k, "str"), `ophio: key "str": must be true or false`},
		{lookupErr[time.Duration](t, k, "int"), `ophio: key "int": must be a duration like "30s" or "5m"`},
		{lookupErr[[]int](t, k, "badlist"), `ophio: key "badlist": index 1: must be an integer`},
		{lookupErr[[]int](t, k, "int"), `ophio: key "int": cannot convert a value of type int to []int`},
		{lookupErr[map[string]int](t, k, "nested"), `ophio: key "nested": key "sub": cannot convert a value of type map[string]interface {} to int`},
		{lookupErr[int](t, k, "missing"), `ophio: key "missing": not found`},
		{lookupErr[int](t, k, "null"), `ophio: key "null": not found`},
	} {
		if tt.err.Error() != tt.want {
			t.Errorf("error = %q, want %q", tt.err, tt.want)
		}
	}
}

func TestLookupNotFound(t *testing.T) {
	k := fixture(t)

	for _, err := range []error{
		lookupErr[int](t, k, "missing"),
		lookupErr[any](t, k, "missing"),
		lookupErr[[]string](t, k, "missing"),
		lookupErr[map[string]any](t, k, "nested.missing"),
		lookupErr[conf](t, k, "missing"),
		lookupErr[string](t, k, "null"),
	} {
		if !errors.Is(err, ophio.ErrNotFound) {
			t.Errorf("error = %v, want it to wrap ErrNotFound", err)
		}
	}

	// A key set to nothing is there when it is asked for as it is stored.
	lookup[any](t, k, "null", nil)

	// Other failures are not "not found".
	for _, err := range []error{
		lookupErr[int](t, k, "str"),
		lookupErr[[]int](t, k, "badlist"),
		lookupErr[conf](t, k, "nested"),
	} {
		if errors.Is(err, ophio.ErrNotFound) {
			t.Errorf("error = %v, want it not to wrap ErrNotFound", err)
		}
	}
}

func TestLookupUnsupportedType(t *testing.T) {
	k := fixture(t)

	for _, err := range []error{
		lookupErr[conf](t, k, "nested"),
		lookupErr[*int](t, k, "int"),
		lookupErr[[]conf](t, k, "list"),
		lookupErr[map[int]string](t, k, "nested"),
		lookupErr[tree](t, k, "list"),
	} {
		if !errors.Is(err, codec.ErrUnsupported) {
			t.Errorf("error = %v, want it to wrap codec.ErrUnsupported", err)
		}
	}
}

// Lookup converts stored values in place rather than from a deep copy, so
// what it returns must not share storage with the configuration.
func TestLookupDoesNotAlias(t *testing.T) {
	config := func() map[string]any {
		return map[string]any{
			"list":   []any{"a", []any{"b"}},
			"strs":   []string{"a", "b"},
			"bytes":  []byte("ab"),
			"nested": map[string]any{"inner": map[string]any{"x": 1}},
			"lists":  map[string]any{"l": []any{[]any{"b"}}},
		}
	}
	k := load(t, config())

	list, _ := k.Lookup[[]any]("list")
	list[1].([]any)[0] = "changed"

	stored, _ := k.Lookup[any]("list")
	stored.([]any)[0] = "changed"

	strs, _ := k.Lookup[[]string]("strs")
	strs[0] = "changed"

	raw, _ := k.Lookup[[]byte]("bytes")
	raw[0] = 'x'

	nested, _ := k.Lookup[map[string]any]("nested")
	nested["inner"].(map[string]any)["x"] = 2

	all, _ := k.Lookup[map[string]any]("")
	all["nested"].(map[string]any)["inner"] = "changed"

	lists, _ := k.Lookup[map[string][]any]("lists")
	lists["l"][0].([]any)[0] = "changed"

	if got, want := k.Raw(), config(); !reflect.DeepEqual(got, want) {
		t.Errorf("a Lookup result shares storage with the configuration:\n got %#v\nwant %#v", got, want)
	}
}

func TestLookupErrorUnwraps(t *testing.T) {
	cause := errors.New("cause")
	err := &ophio.LookupError{Path: "a.b", Err: cause}

	if got, want := err.Error(), `ophio: key "a.b": cause`; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	if !errors.Is(err, cause) {
		t.Error("the error does not unwrap to its cause")
	}
}
