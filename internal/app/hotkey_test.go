package app

import (
	"errors"
	"slices"
	"testing"

	"devbox/internal/model"
)

func TestHotkeySet(t *testing.T) {
	var calls []string
	refuse := errors.New("taken")
	h := &hotkey{
		register: func(acc string, _ func()) error {
			calls = append(calls, "+"+acc)
			if acc == model.HotkeyAltSpace {
				return refuse
			}
			return nil
		},
		unregister: func(acc string) { calls = append(calls, "-"+acc) },
	}
	for _, step := range []struct {
		acc  string
		err  error
		want []string
	}{
		{model.HotkeyAltShiftSpace, nil, []string{"+Alt+Shift+Space"}},
		{model.HotkeyAltShiftSpace, nil, nil},
		{model.HotkeyAltSpace, refuse, []string{"-Alt+Shift+Space", "+Alt+Space"}},
		{model.HotkeyCtrlAltSpace, nil, []string{"+Ctrl+Alt+Space"}},
		{model.HotkeyOff, nil, []string{"-Ctrl+Alt+Space"}},
	} {
		calls = nil
		if err := h.set(step.acc); !errors.Is(err, step.err) || !slices.Equal(calls, step.want) {
			t.Fatalf("set %s: err %v calls %q", step.acc, err, calls)
		}
	}
}

type fakeWindow struct{ visible, minimized, focused bool }

func (w *fakeWindow) IsVisible() bool   { return w.visible }
func (w *fakeWindow) IsMinimized() bool { return w.minimized }
func (w *fakeWindow) IsFocused() bool   { return w.focused }
func (w *fakeWindow) Show()             { w.visible = true }
func (w *fakeWindow) Hide()             { w.visible, w.focused = false, false }
func (w *fakeWindow) Minimize()         { w.minimized, w.focused = true, false }
func (w *fakeWindow) Restore()          { w.minimized = false }
func (w *fakeWindow) Focus()            { w.focused = true }

func TestToggle(t *testing.T) {
	front := fakeWindow{visible: true, focused: true}
	for _, test := range []struct {
		name    string
		window  fakeWindow
		hasTray bool
		shown   bool
		want    fakeWindow
	}{
		{"front hides", front, true, false, fakeWindow{}},
		{"front without tray minimizes", front, false, false, fakeWindow{visible: true, minimized: true}},
		{"hidden comes forward", fakeWindow{}, true, true, front},
		{"behind comes forward", fakeWindow{visible: true}, true, true, front},
		{"minimized comes forward", fakeWindow{visible: true, minimized: true}, true, true, front},
	} {
		w := test.window
		if shown := toggle(&w, test.hasTray); shown != test.shown || w != test.want {
			t.Fatalf("%s: shown %v window %+v", test.name, shown, w)
		}
	}
}
