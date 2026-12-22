package model

import "slices"

// The system-wide shortcuts the settings page offers to summon the window.
const (
	// HotkeyAltShiftSpace is the default. Alt+Space is often taken by
	// launchers such as uTools and PowerToys Run.
	HotkeyAltShiftSpace = "Alt+Shift+Space"
	HotkeyAltSpace      = "Alt+Space"
	HotkeyCtrlAltSpace  = "Ctrl+Alt+Space"
	// HotkeyOff registers nothing.
	HotkeyOff = "off"
)

// Hotkeys lists the choices in the order the settings page shows them.
func Hotkeys() []string {
	return []string{HotkeyAltShiftSpace, HotkeyAltSpace, HotkeyCtrlAltSpace, HotkeyOff}
}

// NormalizeHotkey returns hotkey if it is one of the choices, and the
// default otherwise.
func NormalizeHotkey(hotkey string) string {
	if slices.Contains(Hotkeys(), hotkey) {
		return hotkey
	}
	return HotkeyAltShiftSpace
}
