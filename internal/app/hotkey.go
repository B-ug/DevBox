package app

import "devbox/internal/model"

// hotkey holds the one system-wide shortcut that summons the window.
type hotkey struct {
	press      func()
	register   func(string, func()) error
	unregister func(string)
	current    string
}

// set replaces the registered shortcut. model.HotkeyOff registers nothing,
// and a refused shortcut leaves none registered.
func (h *hotkey) set(acc string) error {
	if acc == h.current {
		return nil
	}
	if h.current != "" {
		h.unregister(h.current)
		h.current = ""
	}
	if acc == model.HotkeyOff {
		return nil
	}
	if err := h.register(acc, h.press); err != nil {
		return err
	}
	h.current = acc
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
