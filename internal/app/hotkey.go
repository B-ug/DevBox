package app

import "devbox/internal/model"

// hotkeys holds the system-wide shortcuts, one per slot.
type hotkeys struct {
	press      func(slot int)
	register   func(string, func()) error
	unregister func(string)
	current    map[int]string
}

// set replaces the shortcut registered in slot. model.HotkeyOff registers
// nothing, and a refused shortcut leaves the slot empty.
func (h *hotkeys) set(slot int, acc string) error {
	current := h.current[slot]
	if acc == current {
		return nil
	}
	if current != "" {
		h.unregister(current)
		delete(h.current, slot)
	}
	if acc == model.HotkeyOff {
		return nil
	}
	if err := h.register(acc, func() { h.press(slot) }); err != nil {
		return err
	}
	if h.current == nil {
		h.current = map[int]string{}
	}
	h.current[slot] = acc
	return nil
}

// summonable is what toggle needs of a window.
type summonable interface {
	IsVisible() bool
	IsMinimized() bool
	IsFocused() bool
	Show()
	Hide()
	Minimize()
	Restore()
	Focus()
}

// toggle puts away a window that is in front, and otherwise brings it forward
// and reports true. Without a tray icon the window is minimized instead of
// hidden, so it stays reachable when the shortcut is later turned off.
func toggle(w summonable, hasTray bool) (shown bool) {
	if w.IsVisible() && !w.IsMinimized() && w.IsFocused() {
		if hasTray {
			w.Hide()
		} else {
			w.Minimize()
		}
		return false
	}
	showWindow(w)
	return true
}

// openTool handles a tool's shortcut and reports whether to switch to that
// tool. A window already showing it is treated as by toggle.
func openTool(w summonable, hasTray, showing bool) (open bool) {
	if showing {
		toggle(w, hasTray)
		return false
	}
	showWindow(w)
	return true
}
