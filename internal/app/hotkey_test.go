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
	var pressed []int
	handlers := map[string]func(){}
	h := &hotkeys{
		press: func(slot int) { pressed = append(pressed, slot) },
		register: func(acc string, fn func()) error {
			calls = append(calls, "+"+acc)
			if acc == "Alt+Space" {
				return refuse
			}
			handlers[acc] = fn
			return nil
		},
		unregister: func(acc string) { calls = append(calls, "-"+acc) },
	}
	for _, step := range []struct {
		acc  string
		err  error
		want []string
	}{
		{model.HotkeyDefault, nil, []string{"+Alt+Shift+Space"}},
		{model.HotkeyDefault, nil, nil},
		{"Alt+Space", refuse, []string{"-Alt+Shift+Space", "+Alt+Space"}},
		{"Ctrl+Alt+Space", nil, []string{"+Ctrl+Alt+Space"}},
		{model.HotkeyOff, nil, []string{"-Ctrl+Alt+Space"}},
	} {
		calls = nil
		if err := h.set(model.SummonSlot, step.acc); !errors.Is(err, step.err) || !slices.Equal(calls, step.want) {
			t.Fatalf("set %s: err %v calls %q", step.acc, err, calls)
		}
	}

	// Slots are independent, and each press names its own.
	calls = nil
	if err := errors.Join(h.set(model.SummonSlot, "Ctrl+A"), h.set(2, "Ctrl+B"), h.set(2, model.HotkeyOff), h.set(3, "Ctrl+C")); err != nil {
		t.Fatal(err)
	}
	handlers["Ctrl+C"]()
	handlers["Ctrl+A"]()
	if !slices.Equal(calls, []string{"+Ctrl+A", "+Ctrl+B", "-Ctrl+B", "+Ctrl+C"}) || !slices.Equal(pressed, []int{3, model.SummonSlot}) {
		t.Fatalf("calls %q pressed %v", calls, pressed)
	}
}

func TestOpenTool(t *testing.T) {
	front := fakeWindow{visible: true, focused: true}
	for _, test := range []struct {
		name    string
		window  fakeWindow
		showing bool
		open    bool
		want    fakeWindow
	}{
		{"hidden comes forward", fakeWindow{}, false, true, front},
		{"front switches tool", front, false, true, front},
		{"front with the tool hides", front, true, false, fakeWindow{}},
		{"behind with the tool comes forward", fakeWindow{visible: true}, true, false, front},
	} {
		w := test.window
		if open := openTool(&w, true, test.showing); open != test.open || w != test.want {
			t.Fatalf("%s: open %v window %+v", test.name, open, w)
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
