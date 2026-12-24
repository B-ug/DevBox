package ui

import (
	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

func settingsWorkspace(a *model.App, editors *Editors, c *myui.Context, t *myui.Theme) {
	myui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Background(t.Background).Children(func() {
		myui.Column(c).Shrink(0).Padding(18, 24, 12).Gap(4).Children(func() {
			pageTitle(c, lucide("settings"), "设置")
			myui.Text(c, "外观、窗口、工具、翻译与天气").TextColor(t.TextMuted)
		})
		myui.Divider(c)
		myui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
			myui.Column(c).Padding(pagePadY, pagePadX).Gap(12).MinWidth(0).Children(func() {
				panel(c, func() {
					sectionTitle(c, lucide("palette"), "外观")
					if themeChoice(a, c) {
						a.SetTheme(a.Theme)
						ApplyTheme(a)
						persist(a)
					}
				})
				panel(c, func() {
					sectionTitle(c, lucide("app-window"), "窗口")
					if myui.Checkbox(c.Key("keep-in-tray"), &a.KeepInTray, "关闭窗口后保留右下角图标").Changed() {
						persist(a)
					}
				})
				panel(c, func() {
					myui.Row(c).Gap(6).AlignItems(myui.Center).MinWidth(0).Children(func() {
						sectionTitle(c, lucide("app-window"), "工具")
						helpHint(c, editors, "tools-shown", "工具显示说明", "勾选后出现在侧边栏。拖动侧边栏中的工具可以调整顺序。未显示的工具仍可用搜索面板和工具快捷键打开。")
					})
					toolVisibilitySettings(a, c)
				})
				panel(c, func() {
					sectionTitle(c, lucide("keyboard"), "呼出快捷键")
					hotkeySetting(a, editors, c, t)
				})
				panel(c, func() {
					myui.Row(c).Gap(6).AlignItems(myui.Center).MinWidth(0).Children(func() {
						sectionTitle(c, lucide("keyboard"), "工具快捷键")
						helpHint(c, editors, "hotkey-tools", "工具快捷键说明", "在任何程序里按下即打开对应的工具，该工具已在最前面时再按一次隐藏。勾选「自动复制」后，先复制当前程序里选中的文字，再填入工具；系统剪贴板会换成这段文字。仅 JSON、Base64、时间戳和翻译可用。")
					})
					toolHotkeySettings(a, editors, c, t)
					editors.trackRecording(a, c)
				})
				panel(c, func() {
					sectionTitle(c, lucide("languages"), "翻译")
					translateModelSettings(a, editors, c, t)
				})
				panel(c, func() {
					sectionTitle(c, lucide("cloud-sun"), "天气")
					weatherKeySetting(a, editors, c, t)
				})
			})
		})
	})
}

// translateModelSettings edits the model and prompt used by the translation tool.
func translateModelSettings(a *model.App, editors *Editors, c *myui.Context, t *myui.Theme) {
	base := myui.TextInput(c.Key("translate-base"), &a.Translate.BaseURL).Placeholder(model.TranslateBaseURL).Label("Base URL").Grow(1).MinWidth(0)
	if base.Changed() {
		persist(a)
	}
	key := myui.TextInput(c.Key("translate-key"), &a.Translate.APIKey).Password().Placeholder("API Key").Label("API Key").Grow(1).MinWidth(0)
	if key.Changed() {
		persist(a)
	}
	name := myui.TextInput(c.Key("translate-model"), &a.Translate.Model).Placeholder(model.TranslateModel).Label("模型").Grow(1).MinWidth(0)
	if name.Changed() {
		persist(a)
	}
	prompt := myui.TextArea(c.Key("translate-prompt"), &a.Translate.Prompt).Placeholder("系统提示，可使用 {{target}}").Label("Prompt").MinHeight(120).MinWidth(0)
	if prompt.Changed() {
		persist(a)
	}
	myui.Row(c).Gap(6).AlignItems(myui.Center).Children(func() {
		myui.Text(c, "Prompt 用法").FontSize(12).TextColor(t.TextMuted)
		helpHint(c, editors, "translate-prompt", "Prompt 说明", "{{target}} 会替换成目标语言。原文作为用户消息发送。")
	})
	if actionButton(c, lucide("rotate-ccw"), "恢复默认 Prompt").Clicked() {
		a.Translate.Prompt = model.TranslatePrompt
		persist(a)
		if a.Error != "设置未能保存" {
			a.Status = "已恢复默认 Prompt"
			a.Error = ""
			a.Elapsed = ""
		}
	}
}

// weatherKeySetting edits the key the weather tool sends to its API.
func weatherKeySetting(a *model.App, editors *Editors, c *myui.Context, t *myui.Theme) {
	key := myui.TextInput(c.Key("weather-key"), &a.Weather.APIKey).Password().Placeholder("qc_live_...").Label("天气 API Key").Grow(1).MinWidth(0)
	if key.Changed() {
		persist(a)
	}
	myui.Row(c).Gap(6).AlignItems(myui.Center).Children(func() {
		myui.Text(c, "密钥来源").FontSize(12).TextColor(t.TextMuted)
		helpHint(c, editors, "weather-key", "天气密钥说明", "在 meteo.weishenai.cn 用邮箱注册后取得，只保存在本机。")
	})
}

// toolVisibilitySettings chooses which tools the sidebar lists.
func toolVisibilitySettings(a *model.App, c *myui.Context) {
	if len(a.ToolPrefs) == 0 {
		a.UseToolLayout(nil, nil)
	}
	myui.Grid(c).Columns(3).Gap(8).MinWidth(0).Children(func() {
		for i := range a.ToolPrefs {
			pref := &a.ToolPrefs[i]
			tool, ok := model.Lookup(pref.ID)
			if !ok {
				continue
			}
			if myui.Checkbox(c.Key("show-"+pref.ID), &pref.Shown, tool.Name).Label("显示" + tool.Name).Changed() {
				persist(a)
			}
		}
	})
}

func themeChoice(a *model.App, c *myui.Context) bool {
	changed := false
	myui.RadioGroup(c.Key("theme"), func() {
		if myui.Radio(c, &a.Theme, model.ThemeDark, "深色").Changed() {
			changed = true
		}
		if myui.Radio(c, &a.Theme, model.ThemeLight, "浅色").Changed() {
			changed = true
		}
		if myui.Radio(c, &a.Theme, model.ThemeSystem, "跟随系统").Changed() {
			changed = true
		}
	}).Label("主题")
	return changed
}
