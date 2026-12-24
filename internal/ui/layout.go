package ui

import (
	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

// Layout builds the main window: sidebar, workspace, and status bar.
func Layout(a *model.App, editors *Editors, c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Fill().Children(func() {
		myui.Row(c).Grow(1).MinHeight(0).AlignItems(myui.Stretch).Children(func() {
			sidebar(a, editors, c)
			myui.Divider(c)
			workspace(a, editors, c, t)
		})
		myui.Divider(c)
		statusbar(a, c)
	})
	palette(a, &editors.palette, c)
}

// syncNavigation applies the sidebar choice. Settings and About keep the
// last tool so returning restores it. A new page clears the previous
// tool's status.
func syncNavigation(a *model.App) {
	if a.Selection == "" {
		a.Selection = a.CurrentTool
	}
	if isAppPage(a.Selection) {
		if a.ShownTool != a.Selection {
			a.ShownTool = a.Selection
			clearStatus(a)
		}
		return
	}
	if _, ok := model.Lookup(a.Selection); !ok {
		a.Selection = a.CurrentTool
	}
	id := a.Selection
	if a.CurrentTool == id && a.ShownTool == id {
		return
	}
	a.CurrentTool = id
	a.ShownTool = id
	clearStatus(a)
}

func clearStatus(a *model.App) {
	a.Status = model.StatusReady
	a.Error = ""
	a.Elapsed = ""
}

// isAppPage reports a sidebar choice that is not a tool. Those pages leave
// CurrentTool alone.
func isAppPage(selection string) bool {
	return selection == model.NavSettings || selection == model.NavAbout
}

func workspace(a *model.App, editors *Editors, c *myui.Context, t *myui.Theme) {
	syncNavigation(a)
	viewing := ""
	if !isAppPage(a.Selection) {
		viewing = a.CurrentTool
	}
	if editors != nil && editors.Gold != nil && viewing != model.ToolGold {
		editors.Gold.Leave()
	}
	if editors != nil && editors.Clipboard != nil && viewing != model.ToolClipboard {
		editors.Clipboard.Leave()
	}
	if editors != nil && editors.Weather != nil && viewing != model.ToolWeather {
		editors.Weather.Leave()
	}
	if editors != nil && a.Selection != model.NavSettings {
		editors.stopRecording(a)
	}
	switch a.Selection {
	case model.NavSettings:
		settingsWorkspace(a, editors, c, t)
		return
	case model.NavAbout:
		aboutWorkspace(c, t)
		return
	}
	title := "未选择工具"
	summary := "从左侧选择一个工具"
	if tool, ok := model.Lookup(a.CurrentTool); ok {
		title = tool.Name
		summary = tool.Summary
	}
	myui.Column(c).Grow(1).MinWidth(0).Background(t.Background).Children(func() {
		myui.Column(c).Shrink(0).Padding(18, 24, 12).Gap(4).MinWidth(0).Children(func() {
			pageTitle(c, toolIcon(a.CurrentTool), title)
			myui.Text(c, summary).TextColor(t.TextMuted).MinWidth(0)
		})
		myui.Divider(c)
		switch a.CurrentTool {
		case model.ToolJSON:
			jsonWorkspace(a, editors.JSON, c)
		case model.ToolBase64:
			base64Workspace(a, editors.Base64, c)
		case model.ToolTimestamp:
			datetimeWorkspace(a, editors, c)
		case model.ToolPDF:
			pdfWorkspace(a, editors, c)
		case model.ToolTranslate:
			translateWorkspace(a, editors, c)
		case model.ToolTunnel:
			tunnelWorkspace(a, editors, c)
		case model.ToolGold:
			goldWorkspace(a, editors, c)
		case model.ToolClipboard:
			clipboardWorkspace(a, editors, c)
		case model.ToolWeather:
			weatherWorkspace(a, editors, c)
		default:
			myui.Column(c).Grow(1).MinWidth(0).MinHeight(0)
		}
	})
}
