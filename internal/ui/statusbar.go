package ui

import (
	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

func statusbar(a *model.App, c *myui.Context) {
	t := c.Theme()
	elapsed := "—"
	if a.Elapsed != "" {
		elapsed = a.Elapsed
	}
	statusIcon := lucide("circle-check")
	statusColor := t.TextMuted
	if a.Error != "" {
		statusIcon = lucide("circle-x")
		statusColor = t.Danger
	} else if a.Status != "" && a.Status != model.StatusReady {
		statusIcon = lucide("info")
	}
	myui.Row(c).Shrink(0).Padding(8, 16).Gap(12).AlignItems(myui.Center).Background(t.Surface).Children(func() {
		myui.Row(c).Gap(6).AlignItems(myui.Center).MinWidth(0).Children(func() {
			myui.Icon(c, statusIcon).Size(14, 14).TextColor(statusColor).Shrink(0)
			myui.Text(c, "状态："+a.Status).FontSize(12).TextColor(t.TextMuted).Role(myui.RoleStatus).MinWidth(0)
		})
		if a.Error != "" {
			myui.Row(c).Gap(6).AlignItems(myui.Center).Shrink(1).MinWidth(0).Children(func() {
				myui.Icon(c, lucide("triangle-alert")).Size(14, 14).TextColor(t.Danger).Shrink(0)
				myui.Text(c, "错误："+a.Error).FontSize(12).TextColor(t.Danger).MinWidth(0)
			})
		}
		myui.Spacer(c)
		myui.Row(c).Gap(6).AlignItems(myui.Center).Shrink(0).Children(func() {
			myui.Icon(c, lucide("clock")).Size(14, 14).TextColor(t.TextMuted)
			myui.Text(c, "耗时："+elapsed).FontSize(12).TextColor(t.TextMuted)
		})
	})
}
