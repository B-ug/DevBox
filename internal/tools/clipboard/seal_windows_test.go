//go:build windows

package clipboard

import (
	"bytes"
	"testing"
)

func TestDPAPIRoundTrip(t *testing.T) {
	codec := DefaultCodec()
	sealed, err := codec.Protect([]byte("devbox-clipboard"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, []byte("devbox-clipboard")) {
		t.Fatal("sealed bytes still contain the plain text")
	}
	plain, err := codec.Open(sealed)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != "devbox-clipboard" {
		t.Fatalf("plain %q", plain)
	}
	if _, err := codec.Open([]byte("not-sealed")); err == nil {
		t.Fatal("garbage opened")
	}
}
