package ui

import (
	"errors"
	"testing"

	"devbox/internal/config"
	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

func TestPaletteKeyboard(t *testing.T) {
	a := model.New()
	editors, tt := layoutTester(a, 1200, 800)
	if tt.HasText("没有匹配的工具") || editors.palette.open {
		t.Fatal("palette open at start")
	}

	editors.OpenPalette()
	tt.Frame()
	tt.Type("zzz")
	tt.Frame()
	if !tt.HasText("没有匹配的工具") {
		t.Fatalf("query %q texts %q", editors.palette.query, tt.Texts())
	}
	tt.Key(0, myui.KeyEnter)
	tt.Frame()
	if !editors.palette.open || a.CurrentTool != model.ToolJSON {
		t.Fatalf("enter without a match: open %v tool %s", editors.palette.open, a.CurrentTool)
	}

	editors.OpenPalette()
	tt.Frame()
	tt.Type("base")
	tt.Key(0, myui.KeyEnter)
	tt.Frame()
	if editors.palette.open || a.CurrentTool != model.ToolBase64 || !tt.HasText("Base64 内容") {
		t.Fatalf("open %v query %q tool %s", editors.palette.open, editors.palette.query, a.CurrentTool)
	}

	// Reopening starts over; Down and Up move the choice.
	editors.OpenPalette()
	tt.Frame()
	if editors.palette.query != "" || editors.palette.chosen != 0 {
		t.Fatalf("query %q chosen %d", editors.palette.query, editors.palette.chosen)
	}
	tt.Key(0, myui.KeyDown)
	tt.Key(0, myui.KeyDown)
	tt.Key(0, myui.KeyUp)
	tt.Key(0, myui.KeyEnter)
	tt.Frame()
	if editors.palette.open || a.CurrentTool != model.Tools()[1].ID {
		t.Fatalf("open %v tool %s", editors.palette.open, a.CurrentTool)
	}
}

func TestPaletteClickAndEscape(t *testing.T) {
	a := model.New()
	a.Selection = model.NavSettings
	editors, tt := layoutTester(a, 1200, 800)

	editors.OpenPalette()
	tt.Frame()
	tt.Key(0, myui.KeyEscape)
	tt.Frame()
	if editors.palette.open || a.Selection != model.NavSettings {
		t.Fatalf("open %v selection %s", editors.palette.open, a.Selection)
	}

	editors.OpenPalette()
	tt.Frame()
	// The sidebar also shows tool names, so narrow to a summary only the panel
	// repeats and click that.
	tt.Type("现货")
	tt.Frame()
	if err := tt.Click("查看现货金价和历史走势"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if editors.palette.open || a.CurrentTool != model.ToolGold || a.Selection != model.ToolGold {
		t.Fatalf("open %v selection %s tool %s", editors.palette.open, a.Selection, a.CurrentTool)
	}
}

func TestHotkeySetting(t *testing.T) {
	a := model.New()
	a.ConfigDir = t.TempDir()
	editors, tt := layoutTester(a, 1200, 800)
	var applied []string
	editors.SetHotkey = func(hotkey string) error {
		applied = append(applied, hotkey)
		if hotkey == model.HotkeyAltSpace {
			return errors.New("taken")
		}
		return nil
	}
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	for _, test := range []struct {
		label, hotkey string
		failed        bool
	}{
		{"Alt+Space", model.HotkeyAltSpace, true},
		{"不使用", model.HotkeyOff, false},
	} {
		if err := tt.Click(test.label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		file, err := config.Load(a.ConfigDir)
		if err != nil {
			t.Fatal(err)
		}
		if a.Hotkey != test.hotkey || file.Hotkey != test.hotkey || (a.HotkeyError != "") != test.failed {
			t.Fatalf("%s: hotkey %s file %s error %q", test.label, a.Hotkey, file.Hotkey, a.HotkeyError)
		}
		if test.failed && !tt.HasText(a.HotkeyError) {
			t.Fatalf("error not shown: %q", tt.Texts())
		}
	}
	if len(applied) != 2 {
		t.Fatalf("applied %q", applied)
	}
}
