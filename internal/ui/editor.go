package ui

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	myui "github.com/egoist/mygo/ui"
)

// Editors holds one text editor per tool, plus the timestamp, PDF,
// translation, quick-tunnel, gold, clipboard, and weather state. JSON and Base64
// each keep a single buffer, and operations replace that text. Translation
// keeps plain text boxes. The tunnel keeps its process for the life of the
// window.
type Editors struct {
	JSON        *editor.State
	Base64      *editor.State
	Clock       *ClockState
	PDF         *PDFState
	Translate   *TranslateState
	Tunnel      *TunnelState
	Gold        *GoldState
	Clipboard   *ClipboardState
	Weather     *WeatherState
	window      *mygo.Window
	palette     paletteState
	recorder    hotkeyRecorder
	nav         myui.ListState
	navSelected int
	// SetHotkey registers a system-wide shortcut in place of the previous
	// one of the slot. It is nil without an application, as in tests.
	SetHotkey func(slot int, hotkey string) error
}

// NewEditors prepares the editors the main window keeps for its lifetime.
func NewEditors() *Editors {
	return &Editors{
		JSON:      newCodeEditor("JSON", "JSON 内容", "JSON 原始内容..."),
		Base64:    newCodeEditor("", "Base64 内容", "要编码或解码的文本..."),
		Clock:     &ClockState{},
		PDF:       newPDFState(),
		Translate: newTranslateState(),
		Tunnel:    newTunnelState(),
		Gold:      newGoldState(),
		Clipboard: newClipboardState(),
		Weather:   newWeatherState(),
	}
}

// Close stops the quick tunnel. The window calls it after it has closed,
// so the public address does not keep serving the local process.
func (e *Editors) Close() {
	if e == nil {
		return
	}
	e.Tunnel.Stop(nil)
	e.Gold.Leave()
	e.Weather.Leave()
	e.Clipboard.Close()
}

// UseWindow is the window background work publishes into.
// A nil window runs the work on the caller, which tests do.
func (e *Editors) UseWindow(w *mygo.Window) {
	if e == nil {
		return
	}
	e.window = w
	if e.Clipboard != nil {
		e.Clipboard.win = w
	}
}

func newCodeEditor(language, label, placeholder string) *editor.State {
	st := &editor.State{
		Buffer:      editor.NewBuffer(""),
		Placeholder: placeholder,
		Label:       label,
		SoftWrap:    true,
	}
	st.Buffer.SetLanguage(editor.LanguageNamed(language))
	return st
}

// codeEditor fills the remaining workspace with one editable buffer.
func codeEditor(c *myui.Context, id string, st *editor.State) {
	t := c.Theme()
	lines := 0
	if st != nil && st.Buffer != nil {
		lines = st.Buffer.LineCount()
	}
	myui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Children(func() {
		myui.Text(c, fmt.Sprintf("内容：%d 行", lines)).FontSize(12).TextColor(t.TextMuted).Padding(6, 16, 4).Shrink(0)
		editor.View(c.Key(id), st).Grow(1).MinWidth(0).MinHeight(0)
	})
}
