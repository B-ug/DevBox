// Package app starts DevBox and owns the main window.
package app

import (
	"log"

	"devbox/internal/model"
	"devbox/internal/tools/selection"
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
		addHotkeys(a, w, editors, addTray(a, w))
		mygo.App.OnSecondInstance(func([]string, string) { showWindow(w) })
	})
	return mygo.App.Run()
}

// addHotkeys registers the system-wide shortcuts. The summon shortcut shows
// the window with the search panel open, and a tool shortcut shows its tool.
// Either puts the window away when what it shows is already in front.
func addHotkeys(a *model.App, w *mygo.Window, editors *appui.Editors, hasTray bool) {
	// copying drops presses while a selection is still being copied.
	copying := false
	h := &hotkeys{
		register:   mygo.GlobalShortcut.Register,
		unregister: mygo.GlobalShortcut.Unregister,
		// MyGo calls this on the main thread, where reading a is safe.
		press: func(slot int) {
			if slot == model.SummonSlot {
				if toggle(w, hasTray) {
					w.Update(editors.OpenPalette)
				} else {
					w.Update(editors.ClosePalette)
				}
				return
			}
			row, ok := a.ToolHotkey(slot)
			if !ok || copying {
				return
			}
			// With DevBox in front there is no other program to copy from.
			if row.AutoCopy && !w.IsFocused() {
				copying = true
				// The window stays away until the other program has copied.
				go func() {
					text := copySelected()
					w.Update(func() {
						copying = false
						showWindow(w)
						editors.Receive(a, row.Tool, text)
					})
				}()
				return
			}
			if openTool(w, hasTray, editors.Showing(a, row.Tool)) {
				w.Update(func() { editors.ShowTool(a, row.Tool) })
			}
		},
	}
	editors.SetHotkey = h.set
	appui.ApplyHotkeys(a, editors)
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { mygo.GlobalShortcut.UnregisterAll() })
}

// copySelected returns the text selected in the program in front, or "" when
// there is none. The selection stays on the system clipboard.
func copySelected() string {
	if err := selection.Copy(); err != nil {
		log.Printf("自动复制: %v", err)
		return ""
	}
	return mygo.Clipboard.ReadText()
}
