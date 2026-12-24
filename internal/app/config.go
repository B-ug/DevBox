package app

import (
	"errors"
	"log"
	"os"

	"devbox/internal/config"
	"devbox/internal/model"

	"github.com/egoist/mygo"
)

// prepareIdentity gives an unpackaged run, such as go run, the same name
// the packaged app uses, so its data directory stays DevBox. mygo dev
// ships as its own package, "DevBox Dev", and keeps a separate directory.
func prepareIdentity() {
	if mygo.App.IsPackaged() {
		return
	}
	mygo.App.SetName("DevBox")
	mygo.App.SetVersion("0.1.0")
}

// useConfig loads saved settings from MyGo's user data directory.
func useConfig(a *model.App) {
	dir, err := config.UserDir()
	if err != nil {
		log.Printf("配置目录: %v", err)
		return
	}
	if err := useConfigDir(a, dir); err != nil {
		log.Printf("读取配置: %v", err)
	}
}

// useConfigDir loads settings from dir and remembers it for later saves.
// A missing file keeps the defaults. A corrupt file is reported after the
// directory is remembered, so a later change can replace it.
func useConfigDir(a *model.App, dir string) error {
	a.ConfigDir = dir
	file, err := config.Load(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	switch file.Theme {
	case model.ThemeDark, model.ThemeLight, model.ThemeSystem:
		a.SetTheme(file.Theme)
	}
	a.UseToolLayout(file.ToolOrder, file.HiddenTools)
	a.UseTranslate(model.Translate{
		BaseURL: file.Translate.BaseURL,
		APIKey:  file.Translate.APIKey,
		Model:   file.Translate.Model,
		Prompt:  file.Translate.Prompt,
		Target:  file.Translate.Target,
	})
	a.UseTunnel(model.Tunnel{
		Origin:      file.Tunnel.Origin,
		Emails:      file.Tunnel.Emails,
		Cloudflared: file.Tunnel.Cloudflared,
	})
	a.UseGold(file.Gold.Weight, file.Gold.Currency, file.Gold.Window)
	a.UseWeather(model.Weather{
		APIKey: file.Weather.APIKey,
		City:   file.Weather.City,
		Name:   file.Weather.Name,
	})
	a.KeepInTray = !file.QuitOnClose
	a.Hotkey = model.NormalizeHotkey(file.Hotkey)
	var toolHotkeys []model.ToolHotkey
	for _, row := range file.ToolHotkeys {
		toolHotkeys = append(toolHotkeys, model.ToolHotkey{Tool: row.Tool, Hotkey: row.Hotkey, AutoCopy: row.AutoCopy})
	}
	a.UseToolHotkeys(toolHotkeys)
	return nil
}
