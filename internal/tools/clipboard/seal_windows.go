//go:build windows

package clipboard

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// DefaultCodec seals history with the current Windows user's key.
func DefaultCodec() Codec {
	return Codec{Protect: protect, Open: open}
}

func protect(plain []byte) ([]byte, error) {
	in, err := blob(plain)
	if err != nil {
		return nil, err
	}
	var out windows.DataBlob
	if err := windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return nil, err
	}
	return takeBlob(out)
}

func open(sealed []byte) ([]byte, error) {
	in, err := blob(sealed)
	if err != nil {
		return nil, err
	}
	var out windows.DataBlob
	if err := windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return nil, err
	}
	return takeBlob(out)
}

func blob(b []byte) (windows.DataBlob, error) {
	if len(b) == 0 {
		return windows.DataBlob{}, ErrLocked
	}
	return windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}, nil
}

func takeBlob(b windows.DataBlob) ([]byte, error) {
	if b.Data == nil {
		return nil, ErrLocked
	}
	defer windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(b.Data))))
	return append([]byte(nil), unsafe.Slice(b.Data, b.Size)...), nil
}
