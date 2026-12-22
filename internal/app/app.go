// Package app starts DevBox and owns the main window.
package app

import (
	"devbox/internal/model"
	appui "devbox/internal/ui"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/plugins/updater/native"
)

// Run opens the main window and runs the application.
func Run() error {
	// The update window is native UI and speaks the app's language.
	mygo.Use(native.New(updater.Options{Language: "zh-Hans"}))
	prepareIdentity()
	// A second launch hands over to the running instance: two copies would
	// each add a tray icon and write the same clipboard history.
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	a := model.New()
	useConfig(a)
	mygo.Theme.SetSource(appui.ThemeSource(a))
	mygo.App.WhenReady(func() {
		w, editors := openWindow(a)
		addHotkey(a, w, editors, addTray(a, w))
		mygo.App.OnSecondInstance(func([]string, string) { showWindow(w) })
	})
	return mygo.App.Run()
}

// addHotkey registers the system-wide shortcut that shows the window with the
// search panel open, or puts the window away when it is already in front.
func addHotkey(a *model.App, w *mygo.Window, editors *appui.Editors, hasTray bool) {
	h := &hotkey{
		register:   mygo.GlobalShortcut.Register,
		unregister: mygo.GlobalShortcut.Unregister,
		press: func() {
			if toggle(w, hasTray) {
				w.Update(editors.OpenPalette)
			} else {
				w.Update(editors.ClosePalette)
			}
		},
	}
	editors.SetHotkey = h.set
	appui.ApplyHotkey(a, editors)
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { mygo.GlobalShortcut.UnregisterAll() })
}
