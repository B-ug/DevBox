package ui

import (
	"time"

	myui "github.com/egoist/mygo/ui"
)

// helpHint is a circled question mark. The hint shows as soon as the
// pointer rests on it, or the keyboard focus comes to it. A local theme
// sets TooltipDelay below zero so this control does not wait the default
// 0.6 seconds; other tooltips keep the window delay.
// ButtonBase keeps the focus and the tip without the theme's button face,
// so the icon is not boxed.
func helpHint(c *myui.Context, _ *Editors, id, label, text string) {
	if text == "" {
		return
	}
	t := c.Theme()
	theme := *t
	theme.TooltipDelay = -time.Nanosecond
	myui.Themed(c, &theme).Background(myui.Transparent).Shrink(0).Children(func() {
		btn := myui.ButtonBase(c.Key("help-"+id)).
			Label(label).
			Description(text).
			Tooltip(text).
			Cursor(myui.CursorPointer).
			Padding(2)
		btn.Children(func() {
			myui.Icon(c, lucide("circle-help")).Size(iconSize, iconSize).TextColor(t.TextMuted)
		})
	})
}
