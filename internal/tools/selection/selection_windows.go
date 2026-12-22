//go:build windows

package selection

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                = windows.NewLazySystemDLL("user32.dll")
	procGetAsyncKeyState  = user32.NewProc("GetAsyncKeyState")
	procMapVirtualKey     = user32.NewProc("MapVirtualKeyW")
	procSendInput         = user32.NewProc("SendInput")
	procClipboardSequence = user32.NewProc("GetClipboardSequenceNumber")
)

const (
	inputKeyboard = 1
	keyExtended   = 0x1
	keyUp         = 0x2

	vkShift   = 0x10
	vkControl = 0x11
	vkMenu    = 0x12
	vkInsert  = 0x2D
	vkLWin    = 0x5B
	vkRWin    = 0x5C
)

// keyInput is INPUT holding a KEYBDINPUT, padded to the size of its largest
// member.
type keyInput struct {
	kind uint32
	key  struct {
		vk, scan    uint16
		flags, time uint32
		extra       uintptr
	}
	_ [8]byte
}

type desktop struct{}

func (desktop) modifiersHeld() bool {
	for _, vk := range []uintptr{vkShift, vkControl, vkMenu, vkLWin, vkRWin} {
		if state, _, _ := procGetAsyncKeyState.Call(vk); state&0x8000 != 0 {
			return true
		}
	}
	return false
}

// sendCopy presses Ctrl+Insert rather than Ctrl+C: a terminal with nothing
// selected takes Ctrl+C as an interrupt and stops what is running.
func (desktop) sendCopy() error {
	inputs := []keyInput{
		press(vkControl, 0),
		press(vkInsert, keyExtended),
		press(vkInsert, keyExtended|keyUp),
		press(vkControl, keyUp),
	}
	sent, _, err := procSendInput.Call(uintptr(len(inputs)), uintptr(unsafe.Pointer(&inputs[0])), unsafe.Sizeof(inputs[0]))
	if int(sent) != len(inputs) {
		return fmt.Errorf("发送复制按键: %w", err)
	}
	return nil
}

func (desktop) sequence() uint32 {
	n, _, _ := procClipboardSequence.Call()
	return uint32(n)
}

func press(vk uint16, flags uint32) keyInput {
	in := keyInput{kind: inputKeyboard}
	scan, _, _ := procMapVirtualKey.Call(uintptr(vk), 0)
	in.key.vk, in.key.scan, in.key.flags = vk, uint16(scan), flags
	return in
}
