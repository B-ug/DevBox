package ui

import (
	"slices"
	"strings"

	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

// Layout builds the main window: sidebar, workspace, and status bar.
func Layout(a *model.App, editors *Editors, c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Fill().Children(func() {
		myui.Row(c).Grow(1).MinHeight(0).AlignItems(myui.Stretch).Children(func() {
			sidebar(a, c)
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
	if _, ok := model.Lookup(model.ToolOf(a.Selection)); !ok {
		a.Selection = a.CurrentTool
	}
	id := model.ToolOf(a.Selection)
	if !shortcutListed(a, a.Selection) {
		a.Selection = id
	}
	if a.CurrentTool == id && a.ShownTool == id {
		return
	}
	a.CurrentTool = id
	a.ShownTool = id
	clearStatus(a)
	if a.Remember(id) {
		persist(a)
	}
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

// shortcutListed reports whether a recent or favorite sidebar id is still
// in that list. Catalog ids and app pages stay listed.
func shortcutListed(a *model.App, selection string) bool {
	id := model.ToolOf(selection)
	switch {
	case strings.HasPrefix(selection, model.RecentPrefix):
		return slices.Contains(a.Recent, id)
	case strings.HasPrefix(selection, model.FavoritePrefix):
		return slices.Contains(a.Favorites, id)
	default:
		return true
	}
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
		myui.Row(c).Shrink(0).Padding(18, 24, 12).Gap(12).AlignItems(myui.Center).Children(func() {
			myui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
				pageTitle(c, toolIcon(a.CurrentTool), title)
				myui.Text(c, summary).TextColor(t.TextMuted).MinWidth(0)
			})
			if _, ok := model.Lookup(a.CurrentTool); ok {
				label := "收藏"
				icon := lucide("star")
				if a.IsFavorite(a.CurrentTool) {
					label = "取消收藏"
					icon = lucide("star-off")
				}
				if actionButton(c, icon, label).Shrink(0).Clicked() {
					if a.ToggleFavorite(a.CurrentTool) {
						persist(a)
					}
				}
			}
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
