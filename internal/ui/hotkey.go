package ui

import (
	"log"
	"strconv"

	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

// hotkeyRecorder is the settings control that takes the next key combination
// as the system-wide shortcut.
type hotkeyRecorder struct {
	active bool
	// focus asks the next build to put the keyboard on the button, and
	// focused records that it got there, so that leaving cancels.
	focus, focused bool
	// notice says why the last combination was not taken.
	notice string
	button myui.Handle
}

// ApplyHotkey registers the chosen system-wide shortcut and records why the
// system refused it, which the settings page shows.
func ApplyHotkey(a *model.App, editors *Editors) {
	a.HotkeyError = ""
	if editors.SetHotkey == nil {
		return
	}
	if err := editors.SetHotkey(a.Hotkey); err != nil {
		log.Printf("快捷键 %s: %v", a.Hotkey, err)
		a.HotkeyError = a.Hotkey + " 注册失败，可能已被其他程序占用，请换一个"
	}
}

// changeHotkey switches to next and saves it. A refused shortcut leaves the
// previous one in place.
func changeHotkey(a *model.App, editors *Editors, next string) {
	previous := a.Hotkey
	a.Hotkey = next
	ApplyHotkey(a, editors)
	if refused := a.HotkeyError; refused != "" {
		a.Hotkey = previous
		ApplyHotkey(a, editors)
		a.HotkeyError = refused
		return
	}
	persist(a)
}

// startRecording releases the current shortcut while recording, so that
// pressing it again reaches the window instead of hiding it.
func (e *Editors) startRecording(a *model.App) {
	e.recorder.active, e.recorder.focus, e.recorder.focused = true, true, false
	e.recorder.notice = ""
	a.HotkeyError = ""
	if e.SetHotkey != nil {
		if err := e.SetHotkey(model.HotkeyOff); err != nil {
			log.Printf("暂停快捷键: %v", err)
		}
	}
}

// stopRecording gives up and restores the current shortcut.
func (e *Editors) stopRecording(a *model.App) {
	if !e.recorder.active {
		return
	}
	e.recorder.active, e.recorder.notice = false, ""
	ApplyHotkey(a, e)
}

// recordKey takes every key while recording. Escape alone cancels.
func (e *Editors) recordKey(a *model.App, ev myui.InputEvent) bool {
	if !e.recorder.active {
		return false
	}
	if ev.Kind != myui.InputKeyDown {
		return ev.Kind == myui.InputKeyUp
	}
	key := ev.Key
	if key == myui.KeyUnknown {
		key = ev.PhysicalKey
	}
	if ev.Repeat {
		return true
	}
	if key == myui.KeyEscape && ev.Mods == 0 {
		e.stopRecording(a)
		return true
	}
	name := hotkeyKeyName(key)
	if name == "" {
		return true // a modifier on its own, or a key that cannot be used
	}
	held := func(m myui.Modifiers) bool { return ev.Mods&m != 0 }
	next, ok := model.ComposeHotkey(held(myui.Ctrl), held(myui.Alt), held(myui.Shift), held(myui.Super), name)
	if !ok {
		e.recorder.notice = "请同时按住 Ctrl、Alt 或 Win，或者使用 F1–F12"
		return true
	}
	e.recorder.active, e.recorder.notice = false, ""
	changeHotkey(a, e, next)
	return true
}

// hotkeyKeyName spells key as an accelerator does, or returns "".
func hotkeyKeyName(key myui.Key) string {
	switch {
	case key >= myui.KeyA && key <= myui.KeyZ:
		return string(rune('A' + key - myui.KeyA))
	case key >= myui.Key0 && key <= myui.Key9:
		return string(rune('0' + key - myui.Key0))
	case key >= myui.KeyF1 && key <= myui.KeyF12:
		return "F" + strconv.Itoa(int(key-myui.KeyF1)+1)
	}
	return map[myui.Key]string{
		myui.KeySpace: "Space", myui.KeyEnter: "Enter", myui.KeyTab: "Tab",
		myui.KeyBackspace: "Backspace", myui.KeyDelete: "Delete", myui.KeyInsert: "Insert",
		myui.KeyHome: "Home", myui.KeyEnd: "End", myui.KeyPageUp: "PageUp", myui.KeyPageDown: "PageDown",
		myui.KeyUp: "Up", myui.KeyDown: "Down", myui.KeyLeft: "Left", myui.KeyRight: "Right",
		myui.KeyMinus: "-", myui.KeyEqual: "=", myui.KeyComma: ",", myui.KeyPeriod: ".",
		myui.KeySlash: "/", myui.KeySemicolon: ";", myui.KeyQuote: "'", myui.KeyBackquote: "`",
		myui.KeyBracketLeft: "[", myui.KeyBracketRight: "]", myui.KeyBackslash: `\`,
	}[key]
}

// hotkeySetting shows the shortcut as a button that records a new one.
func hotkeySetting(a *model.App, editors *Editors, c *myui.Context, t *myui.Theme) {
	r := &editors.recorder
	myui.Row(c).Gap(8).AlignItems(myui.Center).Children(func() {
		label := a.Hotkey
		switch {
		case r.active:
			label = "请按下新的组合键…"
		case a.Hotkey == model.HotkeyOff:
			label = "未设置"
		}
		record := myui.Button(c.Key("hotkey-record"), label).Bind(&r.button).MinWidth(200).
			HandleInput(func(ev myui.InputEvent) bool { return editors.recordKey(a, ev) })
		if record.Clicked() {
			if r.active {
				editors.stopRecording(a)
			} else {
				editors.startRecording(a)
			}
		}
		if myui.Button(c.Key("hotkey-default"), "恢复默认").Clicked() {
			r.active = false
			changeHotkey(a, editors, model.HotkeyDefault)
		}
		if myui.Button(c.Key("hotkey-clear"), "停用").Clicked() {
			r.active = false
			changeHotkey(a, editors, model.HotkeyOff)
		}
	})
	if r.active {
		switch {
		case r.focus:
			r.button.Focus(c)
			r.focus = false
		case r.button.Focused(c):
			r.focused = true
		case r.focused:
			editors.stopRecording(a)
		}
		// Away from the window the shortcut has to work again.
		if !c.WindowActive() {
			editors.stopRecording(a)
		}
	}
	hint := "点击后按下新的组合键。它在任何程序里呼出 DevBox 并搜索工具，窗口在最前面时再按一次隐藏。"
	if r.active {
		hint = "按 Esc 取消。按下后没有反应，说明这组键已被其他程序占用。"
	}
	myui.Text(c, hint).FontSize(12).TextColor(t.TextMuted).MinWidth(0)
	for _, problem := range []string{r.notice, a.HotkeyError} {
		if problem != "" {
			myui.Text(c, problem).FontSize(12).TextColor(t.Danger).MinWidth(0)
		}
	}
}
