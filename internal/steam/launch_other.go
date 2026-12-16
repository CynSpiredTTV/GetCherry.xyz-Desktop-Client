//go:build !windows

package steam

import "errors"

// Open is only possible on Windows.
func Open(string) error { return errors.New("opening Steam links needs Windows") }
