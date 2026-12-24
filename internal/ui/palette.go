package ui

import (
	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

const paletteWidth = 420

// paletteState is the search panel that opens when the window is summoned.
type paletteState struct {
	open   bool
	query  string
	chosen int
	input  myui.Handle
	// focus asks the next build to put the keyboard in the search box.
	focus bool
}

// OpenPalette shows the search panel with an empty query.
func (e *Editors) OpenPalette() {
	e.palette.open = true
	e.palette.focus = true
	e.palette.query = ""
	e.palette.chosen = 0
}

// ClosePalette dismisses the search panel.
func (e *Editors) ClosePalette() {
	e.palette.open = false
}

// Showing reports whether tool is on screen with nothing over it.
func (e *Editors) Showing(a *model.App, tool string) bool {
	return !e.palette.open && !isAppPage(a.Selection) && model.ToolOf(a.Selection) == tool
}

// ShowTool switches to tool, closing the search panel.
func (e *Editors) ShowTool(a *model.App, tool string) {
	e.ClosePalette()
	a.Selection = tool
}

// palette draws the search panel over the window. Up and Down choose, Enter
// or a click opens the tool, and Escape or a click outside closes it.
func palette(a *model.App, s *paletteState, c *myui.Context) {
	if !s.open {
		return
	}
	t := c.Theme()
	myui.Modal(c, &s.open, func() {
		if c.Shortcut(0, myui.KeyDown) {
			s.chosen++
		}
		if c.Shortcut(0, myui.KeyUp) {
			s.chosen--
		}
		myui.Column(c).Width(paletteWidth).Gap(4).Children(func() {
			input := myui.TextInput(c.Key("palette-query"), &s.query).Bind(&s.input).Label("搜索工具").Placeholder("搜索工具，回车打开")
			if s.focus {
				s.input.Focus(c)
				s.focus = false
			}
			if input.Changed() {
				s.chosen = 0
			}
			tools := model.SearchTools(s.query)
			s.chosen = max(0, min(s.chosen, len(tools)-1))
			if input.Submitted() && len(tools) > 0 {
				s.pick(a, tools[s.chosen])
			}
			if len(tools) == 0 {
				myui.Text(c, "没有匹配的工具").TextColor(t.TextMuted).Padding(8, 10)
			}
			for i, tool := range tools {
				background, text, muted := myui.Transparent, t.Text, t.TextMuted
				if i == s.chosen {
					background, text, muted = t.Accent, t.AccentText, t.AccentText
				}
				row := myui.ButtonBase(c.Key("palette-"+tool.ID)).Padding(8, 10).Gap(12).Radius(6).Background(background).AlignItems(myui.Center)
				row.Children(func() {
					myui.Icon(c, toolIcon(tool.ID)).Size(iconSize, iconSize).TextColor(text).Shrink(0)
					myui.Text(c, tool.Name).TextColor(text).Shrink(0)
					myui.Text(c, tool.Summary).FontSize(12).TextColor(muted).SingleLine().Grow(1).MinWidth(0)
				})
				if row.Clicked() {
					s.pick(a, tool)
				}
			}
		})
	})
}

// pick opens tool. syncNavigation records it on the next build.
func (s *paletteState) pick(a *model.App, tool model.Tool) {
	a.Selection = tool.ID
	s.open = false
}
