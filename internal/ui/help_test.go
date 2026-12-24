package ui

import (
	"testing"

	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

func TestHelpHintShowsOnHover(t *testing.T) {
	a := model.New()
	_, tt := layoutTester(a, 1200, 800)
	if err := tt.Click("时间戳"); err != nil {
		t.Fatal(err)
	}
	hint := "时间戳按所选单位解释，不根据位数判断。"
	if tt.HasText(hint) {
		t.Fatalf("hint still inline: %q", tt.Texts())
	}
	hoverLabel(t, tt, "时间戳单位说明")
	if !tt.HasText(hint) {
		t.Fatalf("hint did not show on hover: %q", tt.Texts())
	}
	tt.Move(8, 8)
	tt.Frame()
	if tt.HasText(hint) {
		t.Fatalf("hint stayed after the pointer left: %q", tt.Texts())
	}
}

func TestHotkeyHelpHintIncludesAutoCopy(t *testing.T) {
	a := model.New()
	_, tt := layoutTester(a, 1200, 800)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("工具快捷键说明"); !ok {
		t.Fatalf("missing tool hotkey help: %q", tt.Texts())
	}
	if _, ok := tt.Find("自动复制说明"); ok {
		t.Fatalf("auto-copy help still separate: %q", tt.Texts())
	}
	if err := tt.Click("新增"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("自动复制说明"); ok {
		t.Fatalf("auto-copy help still separate: %q", tt.Texts())
	}
	hoverLabel(t, tt, "工具快捷键说明")
	if !tt.HasText("在任何程序里按下即打开对应的工具") || !tt.HasText("勾选「自动复制」后") {
		t.Fatalf("combined hint did not show: %q", tt.Texts())
	}
}

func hoverLabel(t *testing.T, tt *myui.Tester, label string) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing %q in %q", label, tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
}
