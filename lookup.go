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

// Error implements golang Errors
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
//   - any, i.e. the value as it is stored
//   - a slice of, or a map with string keys of, any of the above, nested to
//     any depth
//
// Values are converted by the standard naja-go/codec lib.
//
// The error is a *LookupError. It wraps ErrNotFound if the path does not
// exist, codec.ErrUnsupported if T is a type Lookup cannot produce, such as a
// struct, and otherwise the reason the value is not a T. Use Unmarshal to
// read structs.
//
// Lookup produces a copy: changing it does not change the configuration.
//
// The "path" parameter may be the empty string `""` denoting the entire config.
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

	// Values taken as any are handed out as they are stored. Those have to
	// be copied first.
	if codec.SharesStorage(reflect.TypeFor[T]()) {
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
