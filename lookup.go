package ophio

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/naja-go/codec"
	"github.com/naja-go/ophio/maps"
)

// ErrNotFound is wrapped by the error Lookup returns when the key path does
// not exist, or is set to nothing.
var ErrNotFound = errors.New("not found")

// LookupError is the error Lookup returns. It wraps what went wrong with the
// key path that it went wrong for.
type LookupError struct {
	Path string
	Err  error
}

func (e *LookupError) Error() string { return fmt.Sprintf("ophio: key %q: %v", e.Path, e.Err) }

// Unwrap returns the cause, so that errors.Is(err, ErrNotFound) works.
func (e *LookupError) Unwrap() error { return e.Err }

// Lookup returns the value of a given key path as a T.
//
// T may be:
//
//   - a bool, string, integer, float or complex number type, including named
//     types such as `type Port uint16`
//   - time.Duration, time.Time, net.IP, net.IPMask or net.IPNet
//   - a type that implements encoding.TextUnmarshaler
//   - any, the value as it is stored
//   - a slice of, or a map with string keys of, any of the above, nested to
//     any depth
//
// Values are converted by github.com/naja-go/codec, by the same rules that
// gpflag parses a flag with: a value converts exactly as its text would
// parse. So the string "8080", the integer 8080 and the float 8080.0 are all
// the int 8080, while 80.5 and "http" are errors. A slice or map is all or
// nothing.
//
// The error is a *LookupError. It wraps ErrNotFound if the path does not
// exist, codec.ErrUnsupported if T is a type Lookup cannot produce, such as a
// struct, and otherwise the reason the value is not a T. Use Unmarshal to
// read structs.
//
// The result is a copy: changing it does not change the configuration.
func (op *Ophio) Lookup[T any](path string) (T, error) {
	var zero T

	// The stored value is converted in place under the read lock rather than
	// deep copied first, as conversion builds a new value anyway.
	op.mu.RLock()
	defer op.mu.RUnlock()

	var v any = op.confMap
	if path != "" {
		p, ok := op.keyMap[path]
		if !ok {
			return zero, &LookupError{Path: path, Err: ErrNotFound}
		}
		v = maps.Search(op.confMap, p)
	}

	// Only values taken as any are handed out as they are stored. Those
	// have to be copied first.
	if t := reflect.TypeFor[T](); storesAny(t) {
		v = clone(v)
	}

	out, err := codec.Decode[T](v)
	if err != nil {
		if v == nil && errors.Is(err, codec.ErrNoValue) {
			err = ErrNotFound
		}
		return zero, &LookupError{Path: path, Err: err}
	}
	return out, nil
}

// storesAny reports whether a value decoded to t holds values of type any.
func storesAny(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Interface:
		return true
	case reflect.Slice, reflect.Map:
		// A type codec does not support fails to decode anyway. That
		// includes types that contain themselves, which would not end here.
		if !codec.Supports(t) {
			return false
		}
		for t.Kind() == reflect.Slice || t.Kind() == reflect.Map {
			t = t.Elem()
		}
		return t.Kind() == reflect.Interface
	}
	return false
}
