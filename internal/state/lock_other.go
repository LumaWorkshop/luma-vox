//go:build !unix

package state

import "errors"

// Acquire isn't built for this platform yet; Vox supports macOS first.
func Acquire(string) (*Lock, error) {
	return nil, errors.ErrUnsupported
}
