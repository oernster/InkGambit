//go:build !linux

package engine

import "errors"

// free is not known here, where the app is only tested.
func free(string) (uint64, error) { return 0, errors.ErrUnsupported }
