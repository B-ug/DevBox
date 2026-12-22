package app

import (
	_ "embed"
	"log"

	"devbox/internal/model"

	"github.com/egoist/mygo"
)

// trayIcon is resources/icon.png cropped to its artwork and scaled to 32x32.
//
//go:embed tray.png
var trayIcon []byte

// addTray puts DevBox in the notification area and, while the user asks for
// it, hides the main window instead of closing it. Without an icon the window
// closes as usual, so the app cannot become unreachable. It reports whether
// the icon exists.
func addTray(a *model.App, w *mygo.Window) bool {
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "main",
		Icon:    trayIcon,
		ToolTip: mygo.App.Name(),
		Menu: mygo.NewMenu([]*mygo.MenuItem{
			{Label: "打开主界面", Click: func(*mygo.MenuItem, *mygo.Window) { showWindow(w) }},
			mygo.Separator(),
			{Label: "退出", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
		}),
	})
	if err != nil {
		log.Printf("托盘图标: %v", err)
		return false
	}
	tray.OnClick(func() { showWindow(w) })

	// A quit, including the updater's relaunch and the end of the Windows
	// session, closes the window too and must not be turned into hiding it.
	quitting := false
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { quitting = true })
	mygo.App.OnQuitCanceled(func() { quitting = false })
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { tray.Destroy() })
	w.OnClose(func(e *mygo.CloseEvent) {
		if a.KeepInTray && !quitting {
			e.PreventDefault()
			w.Hide()
		}
	})
	return true
}

// showWindow brings the main window back from the tray or the taskbar.
func showWindow(w summonable) {
	w.Show()
	if w.IsMinimized() {
		w.Restore()
	}
	w.Focus()
}
