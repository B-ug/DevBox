package selection

import (
	"testing"
	"unsafe"
)

// SendInput refuses a size other than that of INPUT.
func TestKeyInputSize(t *testing.T) {
	want := uintptr(28)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		want = 40
	}
	if got := unsafe.Sizeof(keyInput{}); got != want {
		t.Fatalf("size %d, want %d", got, want)
	}
}
