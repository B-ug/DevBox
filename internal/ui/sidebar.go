package ui

import (
	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

const sidebarWidth = 220

func sidebar(a *model.App, c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Width(sidebarWidth).Shrink(0).Background(t.Surface).Children(func() {
		myui.Text(c, "工具导航").FontSize(12).Bold().TextColor(t.TextMuted).Padding(12, 16, 4)
		myui.Sidebar(c.Key("nav"), &a.Selection, func() {
			// Shortcuts come first so they stay on screen above the full catalog
			// when the window is short and the app pages are pinned below.
			if len(a.Favorites) > 0 {
				myui.SidebarSection(c, "收藏工具", nil, func() {
					sidebarTools(c, a.Favorites, model.FavoritePrefix)
				})
			}
			if len(a.Recent) > 0 {
				myui.SidebarSection(c, "最近使用", nil, func() {
					sidebarTools(c, a.Recent, model.RecentPrefix)
				})
			}
			myui.SidebarSection(c, "工具", nil, func() {
				for _, tool := range model.Tools() {
					myui.SidebarItem(c, tool.ID, toolIcon(tool.ID), tool.Name)
				}
			})
		}).Grow(1).MinHeight(0).Label("工具导航")
		myui.Divider(c)
		// App pages stay below the scrolling tool list so they remain
		// reachable when recent and favorite tools fill the sidebar.
		myui.Sidebar(c.Key("nav-app"), &a.Selection, func() {
			myui.SidebarSection(c, "应用", nil, func() {
				myui.SidebarItem(c, model.NavSettings, toolIcon(model.NavSettings), "设置")
				myui.SidebarItem(c, model.NavAbout, toolIcon(model.NavAbout), "关于")
			})
		}).Shrink(0).Label("应用")
	})
}

func sidebarTools(c *myui.Context, ids []string, prefix string) {
	for _, id := range ids {
		tool, ok := model.Lookup(id)
		if !ok {
			continue
		}
		myui.SidebarItem(c, prefix+tool.ID, toolIcon(tool.ID), tool.Name)
	}
}
