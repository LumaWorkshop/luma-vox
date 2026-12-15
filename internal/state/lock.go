package state

import "errors"

// ErrBusy means another switch holds the lock.
var ErrBusy = errors.New("another switch is in progress")

// lockFile is the lock's name in the state directory.
const lockFile = "vox.lock"

// Lock is held while a switch runs. Release it when the switch ends. If Vox
// crashes instead, the operating system releases it when the process exits,
// so a crash never leaves Vox locked.
type Lock struct {
	release func() error
}

// Release lets the next switch run. Releasing twice does nothing.
func (l *Lock) Release() error {
	if l.release == nil {
		return nil
	}
	err := l.release()
	l.release = nil
	return err
}
