package ui

import (
	"errors"
	"testing"

	"devbox/internal/config"
	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

// recorderTester opens the settings page with a registrar that refuses
// Alt+Q and remembers what is registered.
func recorderTester(t *testing.T) (a *model.App, editors *Editors, tt *myui.Tester, registered *string) {
	t.Helper()
	a = model.New()
	a.ConfigDir = t.TempDir()
	editors, tt = layoutTester(a, 1200, 800)
	registered = new(string)
	*registered = a.Hotkey
	editors.SetHotkey = func(slot int, hotkey string) error {
		if slot != model.SummonSlot {
			return nil
		}
		if hotkey == "Alt+Q" {
			*registered = model.HotkeyOff
			return errors.New("taken")
		}
		*registered = hotkey
		return nil
	}
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	return a, editors, tt, registered
}

func savedHotkey(t *testing.T, a *model.App) string {
	t.Helper()
	file, err := config.Load(a.ConfigDir)
	if err != nil {
		t.Fatal(err)
	}
	return file.Hotkey
}

func record(t *testing.T, tt *myui.Tester, button string) {
	t.Helper()
	if err := tt.Click(button); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
}

func TestRecordHotkey(t *testing.T) {
	a, editors, tt, registered := recorderTester(t)

	record(t, tt, model.HotkeyDefault)
	if !editors.recorder.active || *registered != model.HotkeyOff || !tt.HasText("请按下新的组合键…") {
		t.Fatalf("active %v registered %s texts %q", editors.recorder.active, *registered, tt.Texts())
	}

	// A key that would take over typing is explained and not taken.
	tt.Key(myui.Shift, myui.KeyD)
	tt.Frame()
	if !editors.recorder.active || a.Hotkey != model.HotkeyDefault || !tt.HasText(editors.recorder.notice) || editors.recorder.notice == "" {
		t.Fatalf("active %v hotkey %s notice %q", editors.recorder.active, a.Hotkey, editors.recorder.notice)
	}

	tt.Key(myui.Ctrl|myui.Shift, myui.KeyD)
	tt.Frame()
	if editors.recorder.active || a.Hotkey != "Ctrl+Shift+D" || *registered != "Ctrl+Shift+D" || savedHotkey(t, a) != "Ctrl+Shift+D" || !tt.HasText("Ctrl+Shift+D") {
		t.Fatalf("active %v hotkey %s registered %s", editors.recorder.active, a.Hotkey, *registered)
	}

	// Releasing Space must not press the button again.
	record(t, tt, "Ctrl+Shift+D")
	tt.KeyDown(myui.KeySpace)
	tt.KeyUp(myui.KeySpace)
	tt.Frame()
	if !editors.recorder.active {
		t.Fatal("plain Space ended recording")
	}
	tt.Key(myui.Alt, myui.KeySpace)
	tt.KeyUp(myui.KeySpace)
	tt.Frame()
	if editors.recorder.active || a.Hotkey != "Alt+Space" || *registered != "Alt+Space" {
		t.Fatalf("active %v hotkey %s registered %s", editors.recorder.active, a.Hotkey, *registered)
	}
}

func TestRecordHotkeyRefused(t *testing.T) {
	a, editors, tt, registered := recorderTester(t)

	record(t, tt, model.HotkeyDefault)
	tt.Key(myui.Alt, myui.KeyQ)
	tt.Frame()
	if editors.recorder.active || a.Hotkey != model.HotkeyDefault || *registered != model.HotkeyDefault || !tt.HasText("Alt+Q 注册失败，可能已被其他程序占用，请换一个") {
		t.Fatalf("hotkey %s registered %s texts %q", a.Hotkey, *registered, tt.Texts())
	}
}

func TestRecordHotkeyCancel(t *testing.T) {
	for name, leave := range map[string]func(*myui.Tester){
		"escape":      func(tt *myui.Tester) { tt.Key(0, myui.KeyEscape) },
		"other page":  func(tt *myui.Tester) { _ = tt.Click("JSON") },
		"focus moves": func(tt *myui.Tester) { _ = tt.Click("深色") },
		"window blur": func(tt *myui.Tester) { tt.SetWindowActive(false) },
	} {
		a, editors, tt, registered := recorderTester(t)
		record(t, tt, model.HotkeyDefault)
		if !editors.recorder.active || !editors.recorder.focused {
			t.Fatalf("%s: not recording", name)
		}
		leave(tt)
		tt.Frame()
		tt.Frame()
		if editors.recorder.active || a.Hotkey != model.HotkeyDefault || *registered != model.HotkeyDefault {
			t.Fatalf("%s: active %v hotkey %s registered %s", name, editors.recorder.active, a.Hotkey, *registered)
		}
	}
}

func TestToolHotkeys(t *testing.T) {
	a := model.New()
	a.ConfigDir = t.TempDir()
	editors, tt := layoutTester(a, 1200, 800)
	registered := map[int]string{}
	editors.SetHotkey = func(slot int, hotkey string) error {
		if hotkey == model.HotkeyOff {
			delete(registered, slot)
		} else {
			registered[slot] = hotkey
		}
		return nil
	}
	ApplyHotkeys(a, editors)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()
	}
	saved := func() []config.ToolHotkey {
		t.Helper()
		file, err := config.Load(a.ConfigDir)
		if err != nil {
			t.Fatal(err)
		}
		return file.ToolHotkeys
	}
	click("设置")

	click("新增")
	if len(a.ToolHotkeys) != 1 || a.ToolHotkeys[0].Tool != model.ToolJSON || !tt.HasText("未设置") {
		t.Fatalf("rows %+v texts %q", a.ToolHotkeys, tt.Texts())
	}
	slot := a.ToolHotkeys[0].Slot

	// The summon shortcut is released while recording, and cannot be taken.
	click("未设置")
	if len(registered) != 0 {
		t.Fatalf("registered while recording %v", registered)
	}
	tt.Key(myui.Alt|myui.Shift, myui.KeySpace)
	tt.Frame()
	if a.ToolHotkeys[0].Hotkey != model.HotkeyOff || registered[model.SummonSlot] != model.HotkeyDefault || !tt.HasText("Alt+Shift+Space 已用作呼出快捷键，请换一个") {
		t.Fatalf("rows %+v registered %v", a.ToolHotkeys, registered)
	}

	click("未设置")
	tt.Key(myui.Ctrl, myui.KeyT)
	tt.Frame()
	if registered[slot] != "Ctrl+T" || registered[model.SummonSlot] != model.HotkeyDefault || a.ToolHotkeys[0].Error != "" {
		t.Fatalf("rows %+v registered %v", a.ToolHotkeys, registered)
	}

	click("自动复制")
	if rows := saved(); len(rows) != 1 || !rows[0].AutoCopy {
		t.Fatalf("saved %+v", rows)
	}

	click("目标工具")
	tt.Key(0, myui.KeyDown)
	tt.Key(0, myui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if rows := saved(); len(rows) != 1 || rows[0] != (config.ToolHotkey{Tool: model.ToolBase64, Hotkey: "Ctrl+T", AutoCopy: true}) {
		t.Fatalf("saved %+v", rows)
	}

	// A tool with nothing to fill cannot have auto copy.
	click("目标工具")
	tt.Key(0, myui.KeyDown)
	tt.Key(0, myui.KeyDown)
	tt.Key(0, myui.KeyEnter)
	tt.Frame()
	tt.Frame()
	click("自动复制")
	if rows := saved(); len(rows) != 1 || rows[0].Tool != model.ToolPDF || rows[0].AutoCopy {
		t.Fatalf("saved %+v", rows)
	}

	click("删除")
	if len(a.ToolHotkeys) != 0 || len(saved()) != 0 || len(registered) != 1 {
		t.Fatalf("rows %+v saved %+v registered %v", a.ToolHotkeys, saved(), registered)
	}
}

func TestShowTool(t *testing.T) {
	a := model.New()
	editors, tt := layoutTester(a, 1200, 800)
	editors.OpenPalette()
	tt.Frame()
	if editors.Showing(a, model.ToolJSON) {
		t.Fatal("a tool under the search panel counts as showing")
	}
	editors.ShowTool(a, model.ToolTranslate)
	tt.Frame()
	if a.CurrentTool != model.ToolTranslate || !editors.Showing(a, model.ToolTranslate) {
		t.Fatalf("tool %s selection %s", a.CurrentTool, a.Selection)
	}
}

func TestClearAndRestoreHotkey(t *testing.T) {
	a, _, tt, registered := recorderTester(t)

	if err := tt.Click("停用"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.Hotkey != model.HotkeyOff || *registered != model.HotkeyOff || savedHotkey(t, a) != model.HotkeyOff || !tt.HasText("未设置") {
		t.Fatalf("hotkey %s registered %s texts %q", a.Hotkey, *registered, tt.Texts())
	}
	if err := tt.Click("恢复默认"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.Hotkey != model.HotkeyDefault || *registered != model.HotkeyDefault || savedHotkey(t, a) != model.HotkeyDefault {
		t.Fatalf("hotkey %s registered %s", a.Hotkey, *registered)
	}
}
