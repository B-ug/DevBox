package ui

import (
	"log"
	"strconv"

	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

// hotkeyRecorder is the state of the settings controls that take the next key
// combination as a system-wide shortcut. Only one slot records at a time.
type hotkeyRecorder struct {
	active bool
	slot   int
	// focus asks the next build to put the keyboard on the button, and
	// focused records that it got there, so that leaving cancels.
	focus, focused bool
	// notice says why the last combination was not taken.
	notice  string
	buttons map[int]*myui.Handle
}

func (r *hotkeyRecorder) recording(slot int) bool { return r.active && r.slot == slot }

func (r *hotkeyRecorder) button(slot int) *myui.Handle {
	if r.buttons == nil {
		r.buttons = map[int]*myui.Handle{}
	}
	if r.buttons[slot] == nil {
		r.buttons[slot] = new(myui.Handle)
	}
	return r.buttons[slot]
}

// ApplyHotkeys registers every chosen system-wide shortcut and records why the
// system refused any of them, which the settings page shows.
func ApplyHotkeys(a *model.App, editors *Editors) {
	for _, slot := range a.HotkeySlots() {
		hotkey, problem := a.Binding(slot)
		*problem = ""
		if editors.SetHotkey == nil {
			continue
		}
		if err := editors.SetHotkey(slot, *hotkey); err != nil {
			log.Printf("快捷键 %s: %v", *hotkey, err)
			*problem = *hotkey + " 注册失败，可能已被其他程序占用，请换一个"
		}
	}
}

// releaseHotkey unregisters the shortcut of slot without changing the setting.
func releaseHotkey(editors *Editors, slot int) {
	if editors.SetHotkey == nil {
		return
	}
	if err := editors.SetHotkey(slot, model.HotkeyOff); err != nil {
		log.Printf("暂停快捷键: %v", err)
	}
}

// changeHotkey switches slot to next and saves it. A combination that DevBox
// already uses, or the system refuses, leaves the previous one in place.
func changeHotkey(a *model.App, editors *Editors, slot int, next string) {
	refused := ""
	if owner, taken := a.HotkeyOwner(next, slot); taken {
		refused = next + " 已用作" + owner + "，请换一个"
	} else {
		hotkey, problem := a.Binding(slot)
		previous := *hotkey
		*hotkey = next
		ApplyHotkeys(a, editors)
		if refused = *problem; refused == "" {
			persist(a)
			return
		}
		*hotkey = previous
	}
	ApplyHotkeys(a, editors)
	_, problem := a.Binding(slot)
	*problem = refused
}

// startRecording releases every shortcut while recording, so that pressing one
// reaches the window instead of acting.
func (e *Editors) startRecording(a *model.App, slot int) {
	r := &e.recorder
	r.active, r.slot, r.focus, r.focused, r.notice = true, slot, true, false, ""
	_, problem := a.Binding(slot)
	*problem = ""
	for _, each := range a.HotkeySlots() {
		releaseHotkey(e, each)
	}
}

// stopRecording gives up and restores the current shortcuts.
func (e *Editors) stopRecording(a *model.App) {
	if !e.recorder.active {
		return
	}
	e.recorder.active, e.recorder.notice = false, ""
	ApplyHotkeys(a, e)
}

// trackRecording focuses the recording button, and cancels once the keyboard
// leaves it. It runs after the buttons are built.
func (e *Editors) trackRecording(a *model.App, c *myui.Context) {
	r := &e.recorder
	if !r.active {
		return
	}
	button := r.button(r.slot)
	switch {
	case r.focus:
		button.Focus(c)
		r.focus = false
	case button.Focused(c):
		r.focused = true
	case r.focused:
		e.stopRecording(a)
	}
	// Away from the window the shortcuts have to work again.
	if !c.WindowActive() {
		e.stopRecording(a)
	}
}

// recordKey takes every key while slot is recording. Escape alone cancels.
func (e *Editors) recordKey(a *model.App, slot int, ev myui.InputEvent) bool {
	if !e.recorder.recording(slot) {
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
	changeHotkey(a, e, slot, next)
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

// hotkeyButton shows the shortcut of slot as a button that records a new one.
func hotkeyButton(a *model.App, editors *Editors, c *myui.Context, slot int) {
	r := &editors.recorder
	hotkey, _ := a.Binding(slot)
	label := *hotkey
	switch {
	case r.recording(slot):
		label = "请按下新的组合键…"
	case label == model.HotkeyOff:
		label = "未设置"
	}
	record := myui.Button(c.Key("hotkey-record-"+strconv.Itoa(slot)), "").Bind(r.button(slot)).Width(200).Shrink(0).
		HandleInput(func(ev myui.InputEvent) bool { return editors.recordKey(a, slot, ev) })
	record.Children(func() {
		myui.Icon(c, lucide("keyboard")).Size(iconSize, iconSize)
		myui.Text(c, label).SingleLine()
	})
	if record.Clicked() {
		if r.recording(slot) {
			editors.stopRecording(a)
		} else {
			editors.startRecording(a, slot)
		}
	}
}

// hotkeyProblems explains why the shortcut of slot was not taken.
func hotkeyProblems(a *model.App, editors *Editors, c *myui.Context, t *myui.Theme, slot int) {
	notice := ""
	if editors.recorder.recording(slot) {
		notice = editors.recorder.notice
	}
	_, refused := a.Binding(slot)
	for _, problem := range []string{notice, *refused} {
		if problem != "" {
			myui.Text(c, problem).FontSize(12).TextColor(t.Danger).MinWidth(0)
		}
	}
}

const recordingHint = "按 Esc 取消。按下后没有反应，说明这组键已被其他程序占用。"

// hotkeySetting edits the shortcut that summons the window.
func hotkeySetting(a *model.App, editors *Editors, c *myui.Context, t *myui.Theme) {
	r := &editors.recorder
	myui.Row(c).Gap(8).AlignItems(myui.Center).Children(func() {
		hotkeyButton(a, editors, c, model.SummonSlot)
		if actionButton(c.Key("hotkey-default"), lucide("rotate-ccw"), "恢复默认").Clicked() {
			r.active = false
			changeHotkey(a, editors, model.SummonSlot, model.HotkeyDefault)
		}
		if actionButton(c.Key("hotkey-clear"), lucide("x"), "停用").Clicked() {
			r.active = false
			changeHotkey(a, editors, model.SummonSlot, model.HotkeyOff)
		}
		helpHint(c, editors, "hotkey-summon", "呼出快捷键说明", "点击后按下新的组合键。它在任何程序里呼出 DevBox 并搜索工具，窗口在最前面时再按一次隐藏。")
	})
	if r.recording(model.SummonSlot) {
		myui.Text(c, recordingHint).FontSize(12).TextColor(t.TextMuted).MinWidth(0)
	}
	hotkeyProblems(a, editors, c, t, model.SummonSlot)
}

// toolHotkeySettings edits the shortcuts that each open one tool.
func toolHotkeySettings(a *model.App, editors *Editors, c *myui.Context, t *myui.Theme) {
	r := &editors.recorder
	for i := range a.ToolHotkeys {
		slot := a.ToolHotkeys[i].Slot
		id := strconv.Itoa(slot)
		myui.Row(c.Key("hotkey-row-" + id)).Gap(8).AlignItems(myui.Center).Children(func() {
			hotkeyButton(a, editors, c, slot)
			row := &a.ToolHotkeys[i]
			toolSelect(c, t, "hotkey-tool-"+id, &row.Tool, func() {
				row.AutoCopy = row.AutoCopy && model.AcceptsText(row.Tool)
				persist(a)
			})
			if myui.Checkbox(c.Key("hotkey-copy-"+id), &row.AutoCopy, "自动复制").Disabled(!model.AcceptsText(row.Tool)).Changed() {
				persist(a)
			}
			actionButton(c.Key("hotkey-remove-"+id), lucide("trash-2"), "删除").OnClick(func() {
				r.active = false
				releaseHotkey(editors, slot)
				delete(r.buttons, slot)
				a.RemoveToolHotkey(slot)
				ApplyHotkeys(a, editors)
				persist(a)
			})
		})
		hotkeyProblems(a, editors, c, t, slot)
	}
	myui.Row(c).Children(func() {
		actionButton(c.Key("hotkey-add"), lucide("plus"), "新增").OnClick(func() {
			a.AddToolHotkey()
			persist(a)
		})
	})
	if r.active && r.slot != model.SummonSlot {
		myui.Text(c, recordingHint).FontSize(12).TextColor(t.TextMuted).MinWidth(0)
	}
}

// toolSelect is a drop-down of the tools, holding the chosen tool's id.
func toolSelect(c *myui.Context, t *myui.Theme, key string, tool *string, changed func()) {
	sel := myui.SelectBase(c.Key(key), tool)
	trigger := sel.Trigger.Label("目标工具").Width(200).Padding(6, 10).Radius(6).Border(1, t.Border).Background(t.Surface)
	trigger.Children(func() {
		chosen, _ := model.Lookup(*tool)
		myui.Icon(c, toolIcon(*tool)).Size(14, 14).Shrink(0)
		myui.Text(c, chosen.Name).SingleLine().Grow(1).MinWidth(0)
		myui.Icon(c, lucide("chevron-down")).Size(14, 14).TextColor(t.TextMuted)
	})
	sel.Popup(func(panel myui.Element) {
		panel.Width(200).Padding(4).Radius(8).Background(t.Background).Border(1, t.Border)
		for _, option := range model.Tools() {
			item := sel.Item(option.ID).Padding(6, 10).Radius(6)
			color := t.Text
			switch {
			case item.Highlighted():
				item.Background(t.Accent)
				color = t.AccentText
			case option.ID == *tool:
				item.Background(t.Surface)
			}
			item.Children(func() { myui.Text(c, option.Name).TextColor(color).SingleLine() })
		}
	})
	if trigger.Changed() {
		changed()
	}
}
