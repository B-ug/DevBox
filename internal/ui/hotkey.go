package ui

import (
	"log"

	"devbox/internal/model"
)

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
