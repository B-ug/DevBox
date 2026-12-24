package ui

import myui "github.com/egoist/mygo/ui"

func toolbar(c *myui.Context) {
	myui.Toolbar(c.Key("toolbar"), func() {
		myui.Row(c).Gap(8).AlignItems(myui.Center).Children(func() {
			myui.Icon(c, lucide("app-window")).Size(18, 18)
			myui.Text(c, "DevBox").FontSize(16).Bold()
		})
	}).Label("工具栏")
}
