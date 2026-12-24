package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"devbox/internal/config"
	"devbox/internal/model"
)

func TestUseConfigDir(t *testing.T) {
	dir := t.TempDir()
	a := model.New()
	if err := useConfigDir(a, dir); err != nil {
		t.Fatal(err)
	}
	if a.ConfigDir != dir || a.Theme != model.ThemeDark {
		t.Fatalf("%+v", a)
	}

	if err := config.Save(dir, config.File{Theme: model.ThemeSystem}); err != nil {
		t.Fatal(err)
	}
	a = model.New()
	if err := useConfigDir(a, dir); err != nil {
		t.Fatal(err)
	}
	if a.Theme != model.ThemeSystem || a.ConfigDir != dir {
		t.Fatalf("%+v", a)
	}

	if err := config.Save(dir, config.File{Theme: "blue"}); err != nil {
		t.Fatal(err)
	}
	a = model.New()
	if err := useConfigDir(a, dir); err != nil || a.Theme != model.ThemeDark {
		t.Fatalf("err %v theme %s", err, a.Theme)
	}

	if err := os.WriteFile(filepath.Join(dir, config.FileName), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	a = model.New()
	if err := useConfigDir(a, dir); err == nil || a.ConfigDir != dir || a.Theme != model.ThemeDark {
		t.Fatalf("err %v app %+v", err, a)
	}
}

func TestUseConfigTranslate(t *testing.T) {
	dir := t.TempDir()
	err := config.Save(dir, config.File{
		Translate: config.Translate{APIKey: "sk-test", Prompt: "custom {{target}}", Target: "nope"},
	})
	if err != nil {
		t.Fatal(err)
	}
	a := model.New()
	if err := useConfigDir(a, dir); err != nil {
		t.Fatal(err)
	}
	if a.Translate.APIKey != "sk-test" || a.Translate.Prompt != "custom {{target}}" || a.Translate.Target != model.TranslateTarget {
		t.Fatalf("%+v", a.Translate)
	}
	if a.Translate.BaseURL != model.TranslateBaseURL || a.Translate.Model != model.TranslateModel {
		t.Fatalf("defaults %+v", a.Translate)
	}

	if err := config.Save(dir, config.File{Theme: model.ThemeLight}); err != nil {
		t.Fatal(err)
	}
	a = model.New()
	if err := useConfigDir(a, dir); err != nil {
		t.Fatal(err)
	}
	if a.Translate.APIKey != "" || a.Translate.Prompt != model.TranslatePrompt || a.Translate.Model != model.TranslateModel {
		t.Fatalf("old file %+v", a.Translate)
	}
}

func TestUseConfigTunnel(t *testing.T) {
	dir := t.TempDir()
	err := config.Save(dir, config.File{
		Tunnel: config.Tunnel{Origin: "http://127.0.0.1:3000", Emails: "*@example.com", Cloudflared: "cloudflared.exe"},
	})
	if err != nil {
		t.Fatal(err)
	}
	a := model.New()
	if err := useConfigDir(a, dir); err != nil {
		t.Fatal(err)
	}
	if a.Tunnel.Origin != "http://127.0.0.1:3000" || a.Tunnel.Emails != "*@example.com" || a.Tunnel.Cloudflared != "cloudflared.exe" {
		t.Fatalf("%+v", a.Tunnel)
	}

	if err := config.Save(dir, config.File{Theme: model.ThemeLight}); err != nil {
		t.Fatal(err)
	}
	a = model.New()
	if err := useConfigDir(a, dir); err != nil {
		t.Fatal(err)
	}
	if a.Tunnel.Origin != model.TunnelOrigin || a.Tunnel.Emails != "" || a.Tunnel.Cloudflared != "" {
		t.Fatalf("old file %+v", a.Tunnel)
	}
}

func TestUseConfigGold(t *testing.T) {
	dir := t.TempDir()
	err := config.Save(dir, config.File{
		Gold: config.Gold{Weight: "kg", Currency: "JPY", Window: "6mo"},
	})
	if err != nil {
		t.Fatal(err)
	}
	a := model.New()
	if err := useConfigDir(a, dir); err != nil {
		t.Fatal(err)
	}
	if a.Gold.Weight != model.GoldKilogram || a.Gold.Currency != "日元" || a.Gold.Window != model.GoldWindowHalf {
		t.Fatalf("%+v", a.Gold)
	}

	if err := config.Save(dir, config.File{Theme: model.ThemeLight}); err != nil {
		t.Fatal(err)
	}
	a = model.New()
	if err := useConfigDir(a, dir); err != nil {
		t.Fatal(err)
	}
	if a.Gold.Weight != model.GoldGram || a.Gold.Currency != model.GoldCurrencyCNY || a.Gold.Window != model.GoldWindowYear {
		t.Fatalf("old file %+v", a.Gold)
	}
}

func TestUseConfigWeather(t *testing.T) {
	dir := t.TempDir()
	saved := config.Weather{APIKey: "qc-test", City: "101071201", Name: "辽宁省 · 朝阳市"}
	if err := config.Save(dir, config.File{Weather: saved}); err != nil {
		t.Fatal(err)
	}
	a := model.New()
	if err := useConfigDir(a, dir); err != nil {
		t.Fatal(err)
	}
	if a.Weather != (model.Weather{APIKey: "qc-test", City: "101071201", Name: "辽宁省 · 朝阳市"}) {
		t.Fatalf("%+v", a.Weather)
	}

	if err := config.Save(dir, config.File{Theme: model.ThemeLight}); err != nil {
		t.Fatal(err)
	}
	a = model.New()
	if err := useConfigDir(a, dir); err != nil {
		t.Fatal(err)
	}
	if a.Weather != (model.Weather{City: model.WeatherCity, Name: model.WeatherCityName}) {
		t.Fatalf("old file %+v", a.Weather)
	}
}

func TestUseConfigKeepInTray(t *testing.T) {
	dir := t.TempDir()
	a := model.New()
	if err := useConfigDir(a, dir); err != nil || !a.KeepInTray {
		t.Fatalf("missing file: err %v keep %v", err, a.KeepInTray)
	}

	if err := config.Save(dir, config.File{QuitOnClose: true}); err != nil {
		t.Fatal(err)
	}
	a = model.New()
	if err := useConfigDir(a, dir); err != nil || a.KeepInTray {
		t.Fatalf("quit on close: err %v keep %v", err, a.KeepInTray)
	}

	if err := config.Save(dir, config.File{Theme: model.ThemeLight}); err != nil {
		t.Fatal(err)
	}
	a = model.New()
	if err := useConfigDir(a, dir); err != nil || !a.KeepInTray {
		t.Fatalf("old file: err %v keep %v", err, a.KeepInTray)
	}
}

func TestUseConfigToolHotkeys(t *testing.T) {
	dir := t.TempDir()
	saved := []config.ToolHotkey{
		{Tool: model.ToolTranslate, Hotkey: "Ctrl+T"},
		{Tool: "gone", Hotkey: "Ctrl+G"},
		{Tool: model.ToolClipboard, Hotkey: "Q"},
	}
	if err := config.Save(dir, config.File{ToolHotkeys: saved}); err != nil {
		t.Fatal(err)
	}
	a := model.New()
	if err := useConfigDir(a, dir); err != nil {
		t.Fatal(err)
	}
	want := []model.ToolHotkey{
		{Slot: 1, Tool: model.ToolTranslate, Hotkey: "Ctrl+T"},
		{Slot: 2, Tool: model.ToolClipboard, Hotkey: model.HotkeyOff},
	}
	if !slices.Equal(a.ToolHotkeys, want) {
		t.Fatalf("rows %+v", a.ToolHotkeys)
	}
}

func TestUseConfigHotkey(t *testing.T) {
	dir := t.TempDir()
	for _, test := range []struct{ saved, want string }{
		{"", model.HotkeyDefault},
		{model.HotkeyOff, model.HotkeyOff},
		{"Ctrl+Shift+D", "Ctrl+Shift+D"},
	} {
		if err := config.Save(dir, config.File{Hotkey: test.saved}); err != nil {
			t.Fatal(err)
		}
		a := model.New()
		if err := useConfigDir(a, dir); err != nil || a.Hotkey != test.want {
			t.Fatalf("saved %q: err %v hotkey %q", test.saved, err, a.Hotkey)
		}
	}
}

func TestUseConfigToolLayout(t *testing.T) {
	dir := t.TempDir()
	err := config.Save(dir, config.File{
		Theme:       model.ThemeLight,
		ToolOrder:   []string{model.ToolWeather, "nope", model.ToolWeather, model.ToolJSON},
		HiddenTools: []string{model.ToolJSON, model.ToolJSON, "gone"},
	})
	if err != nil {
		t.Fatal(err)
	}
	a := model.New()
	if err := useConfigDir(a, dir); err != nil {
		t.Fatal(err)
	}
	if a.Theme != model.ThemeLight {
		t.Fatalf("theme %s", a.Theme)
	}
	if got := a.ToolIDs(); got[0] != model.ToolWeather || got[1] != model.ToolJSON {
		t.Fatalf("order %v", got)
	}
	if got := a.HiddenToolIDs(); !slices.Equal(got, []string{model.ToolJSON}) {
		t.Fatalf("hidden %v", got)
	}

	if err := config.Save(dir, config.File{Theme: model.ThemeLight}); err != nil {
		t.Fatal(err)
	}
	a = model.New()
	if err := useConfigDir(a, dir); err != nil {
		t.Fatal(err)
	}
	if got, want := a.ToolIDs(), toolIDs(); !slices.Equal(got, want) || len(a.HiddenToolIDs()) != 0 {
		t.Fatalf("old file order %v hidden %v", got, a.HiddenToolIDs())
	}
}

func toolIDs() []string {
	var ids []string
	for _, tool := range model.Tools() {
		ids = append(ids, tool.ID)
	}
	return ids
}
