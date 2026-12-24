package ui

import (
	"devbox/internal/config"
	"devbox/internal/model"
)

func persist(a *model.App) {
	var toolHotkeys []config.ToolHotkey
	for _, row := range a.ToolHotkeys {
		toolHotkeys = append(toolHotkeys, config.ToolHotkey{Tool: row.Tool, Hotkey: row.Hotkey, AutoCopy: row.AutoCopy})
	}
	if err := config.Save(a.ConfigDir, config.File{
		Theme: a.Theme,
		Translate: config.Translate{
			BaseURL: a.Translate.BaseURL,
			APIKey:  a.Translate.APIKey,
			Model:   a.Translate.Model,
			Prompt:  a.Translate.Prompt,
			Target:  a.Translate.Target,
		},
		Tunnel: config.Tunnel{
			Origin:      a.Tunnel.Origin,
			Emails:      a.Tunnel.Emails,
			Cloudflared: a.Tunnel.Cloudflared,
		},
		Gold: config.Gold{
			Weight:   model.GoldWeightCode(a.Gold.Weight),
			Currency: model.GoldCurrencyCode(a.Gold.Currency),
			Window:   model.GoldWindowCode(a.Gold.Window),
		},
		Weather: config.Weather{
			APIKey: a.Weather.APIKey,
			City:   a.Weather.City,
			Name:   a.Weather.Name,
		},
		QuitOnClose: !a.KeepInTray,
		Hotkey:      a.Hotkey,
		ToolHotkeys: toolHotkeys,
		ToolOrder:   a.ToolIDs(),
		HiddenTools: a.HiddenToolIDs(),
	}); err != nil {
		a.Status = "失败"
		a.Error = "设置未能保存"
	}
}
