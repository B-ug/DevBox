package model

import (
	"slices"
	"strings"
)

const (
	// HotkeyDefault summons the window until the user records another. It is
	// not Alt+Space, which launchers such as uTools and PowerToys Run take.
	HotkeyDefault = "Alt+Shift+Space"
	// HotkeyOff registers nothing.
	HotkeyOff = "off"
)

// hotkeyKeys are the keys a shortcut can end in, spelled as accelerators.
// Escape is left out: it cancels recording.
var hotkeyKeys = strings.Fields(`A B C D E F G H I J K L M N O P Q R S T U V W X Y Z
	0 1 2 3 4 5 6 7 8 9 F1 F2 F3 F4 F5 F6 F7 F8 F9 F10 F11 F12
	Space Enter Tab Backspace Delete Insert Home End PageUp PageDown Up Down Left Right
	- = , . / ; ' [ ] \ ` + "`")

// ComposeHotkey spells a system-wide shortcut. It needs Ctrl, Alt or Win,
// unless the key is a function key, so that it does not take over typing.
func ComposeHotkey(ctrl, alt, shift, win bool, key string) (string, bool) {
	function := len(key) > 1 && key[0] == 'F'
	if !slices.Contains(hotkeyKeys, key) || !(ctrl || alt || win || function) {
		return "", false
	}
	var parts []string
	for _, modifier := range []struct {
		held bool
		name string
	}{{ctrl, "Ctrl"}, {alt, "Alt"}, {shift, "Shift"}, {win, "Win"}} {
		if modifier.held {
			parts = append(parts, modifier.name)
		}
	}
	return strings.Join(append(parts, key), "+"), true
}

// NormalizeHotkey returns a saved shortcut in the spelling of ComposeHotkey,
// HotkeyOff unchanged, and the default for anything else.
func NormalizeHotkey(hotkey string) string {
	if hotkey == HotkeyOff {
		return hotkey
	}
	parts := strings.Split(hotkey, "+")
	var ctrl, alt, shift, win bool
	for _, modifier := range parts[:len(parts)-1] {
		switch modifier {
		case "Ctrl":
			ctrl = true
		case "Alt":
			alt = true
		case "Shift":
			shift = true
		case "Win":
			win = true
		default:
			return HotkeyDefault
		}
	}
	if composed, ok := ComposeHotkey(ctrl, alt, shift, win, parts[len(parts)-1]); ok {
		return composed
	}
	return HotkeyDefault
}
