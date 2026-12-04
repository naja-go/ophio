// Package posflag implements a ophio.Provider that reads commandline
// parameters as conf maps using naja-go/gpflag, a POSIX compliant
// alternative to Go's stdlib flag package.
package posflag

import (
	"bytes"
	"errors"
	"reflect"
	"slices"

	"github.com/naja-go/gpflag"
	"github.com/naja-go/ophio/maps"
)

// OphioIntf is an interface that represents a small subset of methods
// used by this package from Ophio{}. When using this package, a live
// instance of Ophio{} should be passed.
type OphioIntf interface {
	Exists(string) bool
}

// Posflag implements a gpflag command line provider.
type Posflag struct {
	delim   string
	flagset *gpflag.FlagSet
	op      OphioIntf
	cb      func(key string, value string) (string, any)
	flagCB  func(f *gpflag.Flag) (string, any)
}

// Provider returns a commandline flags provider that returns
// a nested map[string]any of environment variable where the
// nesting hierarchy of keys are defined by delim. For instance, the
// delim "." will convert the key `parent.child.key: 1`
// to `{parent: {child: {key: 1}}}`.
//
// It takes an optional (but recommended) Ophio instance to see if
// the flags defined have been set from other providers, for instance,
// a config file. If they are not, then the default values of the flags
// are merged. If they do exist, the flag values are not merged but only
// the values that have been explicitly set in the command line are merged.
func Provider(f *gpflag.FlagSet, delim string, op OphioIntf) *Posflag {
	return &Posflag{
		flagset: f,
		delim:   delim,
		op:      op,
	}
}

// ProviderWithValue works exactly the same as Provider except the callback
// takes a (key, value) with the variable name and value and allows their modification.
// This is useful for cases where complex types like slices separated by
// custom separators.
// Returning "" for the key causes the particular flag to be disregarded.
func ProviderWithValue(f *gpflag.FlagSet, delim string, op OphioIntf, cb func(key string, value string) (string, any)) *Posflag {
	return &Posflag{
		flagset: f,
		delim:   delim,
		op:      op,
		cb:      cb,
	}
}

// ProviderWithFlag takes a gpflag.FlagSet and a callback that takes *gpflag.Flag
// and applies the callback to all items in the flagset. It does not parse
// flag values and expects the callback to process the keys and values
// from *gpflag.Flag however. FlagVal() can be used in the callback to get the
// flag's typed value.
// Returning "" for the key causes the particular flag to be disregarded.
//
// Example:
//
//	p := posflag.ProviderWithFlag(flagset, ".", op, func(f *gpflag.Flag) (string, any) {
//	   // Transform the key in whatever manner.
//	   key := f.Name
//
//	   // Use FlagVal() and then transform the value, or don't use it at all
//	   // and add custom logic to parse the value.
//	   val := posflag.FlagVal(f)
//
//	   return key, val
//	})
func ProviderWithFlag(f *gpflag.FlagSet, delim string, op OphioIntf, cb func(f *gpflag.Flag) (string, any)) *Posflag {
	return &Posflag{
		flagset: f,
		delim:   delim,
		op:      op,
		flagCB:  cb,
	}
}

// Read reads the flag variables and returns a nested conf map.
func (p *Posflag) Read() (map[string]any, error) {
	mp := make(map[string]any)
	p.flagset.VisitAll(func(f *gpflag.Flag) {
		var (
			key = f.Name
			val any
		)

		// If there is a (key, value) callback set, pass the key and string
		// value from the flagset to it and use the results.
		if p.cb != nil {
			key, val = p.cb(key, f.Value.String())
		} else if p.flagCB != nil {
			// If there is a gpflag.Flag callback set, pass the flag as-is
			// to it and use the results from the callback.
			key, val = p.flagCB(f)
		} else {
			// There are no callbacks set. Use the in-built flag value parser.
			val = FlagVal(f)
		}

		if key == "" {
			return
		}

		// A flag whose value came from the command line or from a gpflag
		// binding takes precedence over the conf map. A flag that still holds
		// its default value does not override the value in the conf map (if it
		// exists in the first place).
		if !f.Changed && f.Source() == gpflag.SourceDefault {
			if p.op != nil {
				if p.op.Exists(key) {
					return
				}
			} else {
				return
			}
		}

		// No callback. Use the key and value as-is.
		mp[key] = val
	})

	return maps.Unflatten(mp, p.delim), nil
}

// ReadBytes is not supported by the posflag provider.
func (p *Posflag) ReadBytes() ([]byte, error) {
	return nil, errors.New("posflag provider does not support this method")
}

// Watch is not supported.
func (p *Posflag) Watch(cb func(event any, err error)) error {
	return errors.New("posflag provider does not support this method")
}

// FlagVal returns the value of a flag as the Go type it was defined with:
// the T of the gpflag.New[T] family, such as an int, a []string, a
// time.Duration or a map[string]int.
//
// A flag whose Value is a custom type is returned as the builtin type it is
// made of where that is a bool, a number, a string, a []byte or a []string,
// such as an int for a types.Count. Any other custom Value is returned as the
// string it formats itself to.
func FlagVal(f *gpflag.Flag) any {
	if getter, ok := f.Value.(gpflag.Getter); ok {
		return getter.Get()
	}

	// A custom Value is a pointer to the type that holds the value.
	v := reflect.ValueOf(f.Value)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return f.Value.String()
	}
	v = v.Elem()

	if t, ok := builtins[v.Kind()]; ok {
		return v.Convert(t).Interface()
	}
	if v.Kind() == reflect.Slice {
		switch v.Type().Elem().Kind() {
		case reflect.Uint8:
			return bytes.Clone(v.Bytes())
		case reflect.String:
			return slices.Clone(v.Convert(reflect.TypeFor[[]string]()).Interface().([]string))
		}
	}
	return f.Value.String()
}

// builtins holds the builtin type of every kind that FlagVal returns a custom
// Value as.
var builtins = map[reflect.Kind]reflect.Type{
	reflect.Bool:    reflect.TypeFor[bool](),
	reflect.String:  reflect.TypeFor[string](),
	reflect.Int:     reflect.TypeFor[int](),
	reflect.Int8:    reflect.TypeFor[int8](),
	reflect.Int16:   reflect.TypeFor[int16](),
	reflect.Int32:   reflect.TypeFor[int32](),
	reflect.Int64:   reflect.TypeFor[int64](),
	reflect.Uint:    reflect.TypeFor[uint](),
	reflect.Uint8:   reflect.TypeFor[uint8](),
	reflect.Uint16:  reflect.TypeFor[uint16](),
	reflect.Uint32:  reflect.TypeFor[uint32](),
	reflect.Uint64:  reflect.TypeFor[uint64](),
	reflect.Float32: reflect.TypeFor[float32](),
	reflect.Float64: reflect.TypeFor[float64](),
}
