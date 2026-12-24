package ui

import (
	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

const sidebarWidth = 220

func sidebar(a *model.App, editors *Editors, c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Width(sidebarWidth).Shrink(0).Background(t.Surface).Children(func() {
		myui.Text(c, "工具导航").FontSize(12).Bold().TextColor(t.TextMuted).Padding(12, 16, 4)
		myui.Column(c).Grow(1).MinHeight(0).Padding(8, 8, 4).Gap(4).Children(func() {
			myui.Text(c, "工具").FontSize(12).Bold().TextColor(t.TextMuted).Padding(4, 8, 2)
			toolNav(a, editors, c, t)
		})
		myui.Divider(c)
		// App pages stay below the scrolling tool list so they remain
		// reachable when the tool list is long.
		myui.Sidebar(c.Key("nav-app"), &a.Selection, func() {
			myui.SidebarSection(c, "应用", nil, func() {
				myui.SidebarItem(c, model.NavSettings, toolIcon(model.NavSettings), "设置")
				myui.SidebarItem(c, model.NavAbout, toolIcon(model.NavAbout), "关于")
			})
		}).Shrink(0).Label("应用")
	})
}

// toolNav lists the shown tools. A drag moves a tool to another place,
// and the new order is saved.
func toolNav(a *model.App, editors *Editors, c *myui.Context, t *myui.Theme) {
	visible := a.VisibleTools()
	if len(visible) == 0 {
		myui.Text(c, "没有显示的工具").FontSize(12).TextColor(t.TextMuted).Padding(8, 8)
		return
	}
	if editors == nil {
		editors = &Editors{}
	}
	editors.navSelected = -1
	for i, tool := range visible {
		if tool.ID == a.Selection {
			editors.navSelected = i
			break
		}
	}
	editors.nav.Key = func(i int) any {
		if i < 0 || i >= len(visible) {
			return i
		}
		return visible[i].ID
	}
	editors.nav.Label = func(i int) string {
		if i < 0 || i >= len(visible) {
			return ""
		}
		return visible[i].Name
	}
	editors.nav.Selected = &editors.navSelected
	editors.nav.Reorder = func(rows []int, to int) {
		if a.MoveVisibleTools(rows, to) {
			persist(a)
		}
	}
	list := myui.List(c.Key("nav-tools"), &editors.nav, len(visible)).Grow(1).MinHeight(0).Label("工具导航")
	list.Rows(func(row myui.ListRow) {
		tool := visible[row.Index]
		on := row.Selected()
		iconColor, textColor := t.Text, t.Text
		if on && row.ListFocused() {
			iconColor, textColor = t.AccentText, t.AccentText
		}
		line := myui.Row(row.Context).FillWidth().MinWidth(0).Gap(8).AlignItems(myui.Center).Padding(6, 8)
		line.Children(func() {
			myui.Icon(row.Context, toolIcon(tool.ID)).Size(iconSize, iconSize).TextColor(iconColor).Shrink(0)
			myui.Text(row.Context, tool.Name).TextColor(textColor).SingleLine().Grow(1).MinWidth(0)
		})
	})
	if list.Changed() && editors.navSelected >= 0 && editors.navSelected < len(visible) {
		a.Selection = visible[editors.navSelected].ID
	}
}
