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
	// SummonSlot is the slot of the shortcut that summons the window. Tool
	// shortcuts have the slots above it.
	SummonSlot = 0
)

// ToolHotkey is a system-wide shortcut that opens one tool.
type ToolHotkey struct {
	// Slot tells the rows apart while the application runs. It is not saved.
	Slot int
	Tool string
	// Hotkey is HotkeyOff until a combination is recorded.
	Hotkey string
	// AutoCopy brings the text selected in the program in front into the
	// tool. Only tools that AcceptsText have it.
	AutoCopy bool
	// Error is why the system refused the last combination tried.
	Error string
}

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
	if composed, ok := parseHotkey(hotkey); ok {
		return composed
	}
	return HotkeyDefault
}

// parseHotkey respells a shortcut as ComposeHotkey does.
func parseHotkey(hotkey string) (string, bool) {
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
			return "", false
		}
	}
	return ComposeHotkey(ctrl, alt, shift, win, parts[len(parts)-1])
}

// Binding returns the shortcut of slot and its last refusal, for reading and
// changing. Both are nil for a removed row. The pointers hold until a row is
// added or removed.
func (a *App) Binding(slot int) (hotkey, problem *string) {
	if slot == SummonSlot {
		return &a.Hotkey, &a.HotkeyError
	}
	for i := range a.ToolHotkeys {
		if row := &a.ToolHotkeys[i]; row.Slot == slot {
			return &row.Hotkey, &row.Error
		}
	}
	return nil, nil
}

// HotkeySlots lists the summon slot and then every tool shortcut's slot.
func (a *App) HotkeySlots() []int {
	slots := []int{SummonSlot}
	for _, row := range a.ToolHotkeys {
		slots = append(slots, row.Slot)
	}
	return slots
}

// ToolHotkey returns the tool shortcut in slot.
func (a *App) ToolHotkey(slot int) (ToolHotkey, bool) {
	for _, row := range a.ToolHotkeys {
		if row.Slot == slot {
			return row, true
		}
	}
	return ToolHotkey{}, false
}

// AcceptsText reports whether tool has an input that selected text can fill.
func AcceptsText(tool string) bool {
	switch tool {
	case ToolJSON, ToolBase64, ToolTimestamp, ToolTranslate:
		return true
	}
	return false
}

// HotkeyOwner names what already uses hotkey in a slot other than except.
func (a *App) HotkeyOwner(hotkey string, except int) (string, bool) {
	if hotkey == HotkeyOff {
		return "", false
	}
	// Auto copy presses it, and a shortcut of that name would take the press.
	if hotkey == "Ctrl+Insert" {
		return "复制键", true
	}
	if except != SummonSlot && a.Hotkey == hotkey {
		return "呼出快捷键", true
	}
	for _, row := range a.ToolHotkeys {
		if row.Slot != except && row.Hotkey == hotkey {
			tool, _ := Lookup(row.Tool)
			return "「" + tool.Name + "」的快捷键", true
		}
	}
	return "", false
}

// AddToolHotkey appends a row without a combination, for the first tool that
// has no row yet.
func (a *App) AddToolHotkey() {
	tools := Tools()
	tool := tools[0].ID
	for _, candidate := range tools {
		if !slices.ContainsFunc(a.ToolHotkeys, func(row ToolHotkey) bool { return row.Tool == candidate.ID }) {
			tool = candidate.ID
			break
		}
	}
	a.appendToolHotkey(ToolHotkey{Tool: tool, Hotkey: HotkeyOff})
}

// RemoveToolHotkey drops the row in slot.
func (a *App) RemoveToolHotkey(slot int) {
	a.ToolHotkeys = slices.DeleteFunc(a.ToolHotkeys, func(row ToolHotkey) bool { return row.Slot == slot })
}

// UseToolHotkeys replaces the rows with saved ones. A row for an unknown tool
// is dropped, and an unreadable combination becomes HotkeyOff.
func (a *App) UseToolHotkeys(saved []ToolHotkey) {
	a.ToolHotkeys = nil
	for _, row := range saved {
		if _, ok := Lookup(row.Tool); !ok {
			continue
		}
		hotkey, ok := parseHotkey(row.Hotkey)
		if !ok {
			hotkey = HotkeyOff
		}
		a.appendToolHotkey(ToolHotkey{Tool: row.Tool, Hotkey: hotkey, AutoCopy: row.AutoCopy && AcceptsText(row.Tool)})
	}
}

func (a *App) appendToolHotkey(row ToolHotkey) {
	a.lastSlot++
	row.Slot = a.lastSlot
	a.ToolHotkeys = append(a.ToolHotkeys, row)
}
