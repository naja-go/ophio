package ophio_test

import "github.com/naja-go/ophio"

// val returns the value of a key path as a T, or the zero T if Lookup fails.
func val[T any](k *ophio.Ophio, path string) T {
	v, _ := k.Lookup[T](path)
	return v
}

// lookupErr returns the error of looking a key path up as a T.
func lookupErr[T any](k *ophio.Ophio, path string) error {
	_, err := k.Lookup[T](path)
	return err
}
