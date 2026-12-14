//go:build !windows

package clipboard

import "errors"

// DefaultCodec reports that sealing needs Windows.
func DefaultCodec() Codec {
	fail := func([]byte) ([]byte, error) {
		return nil, errors.New("clipboard: encryption is only available on Windows")
	}
	return Codec{Protect: fail, Open: fail}
}
