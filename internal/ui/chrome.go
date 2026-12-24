package ui

import (
	myui "github.com/egoist/mygo/ui"
)

const (
	pagePadY   = 16
	pagePadX   = 24
	iconSize   = 16
	headerIcon = 22
)

// actionButton is a themed button with an icon and its Chinese label.
func actionButton(c *myui.Context, icon *myui.SVG, label string) myui.Element {
	return labeledAction(myui.Button(c, ""), c, icon, label)
}

// primaryAction is the accent action button with an icon and its label.
func primaryAction(c *myui.Context, icon *myui.SVG, label string) myui.Element {
	return labeledAction(myui.PrimaryButton(c, ""), c, icon, label)
}

func labeledAction(b myui.Element, c *myui.Context, icon *myui.SVG, label string) myui.Element {
	// The visible text names the button. An extra Label would list the
	// same string twice in tests.
	b.Children(func() {
		if icon != nil {
			myui.Icon(c, icon).Size(iconSize, iconSize)
		}
		myui.Text(c, label).SingleLine()
	})
	return b
}

// pageTitle draws a workspace heading with its icon.
func pageTitle(c *myui.Context, icon *myui.SVG, title string) {
	myui.Row(c).Gap(10).AlignItems(myui.Center).MinWidth(0).Children(func() {
		if icon != nil {
			myui.Icon(c, icon).Size(headerIcon, headerIcon).Shrink(0)
		}
		myui.Text(c, title).FontSize(22).Bold().MinWidth(0)
	})
}

// sectionTitle is a settings or form heading.
func sectionTitle(c *myui.Context, icon *myui.SVG, title string) {
	t := c.Theme()
	myui.Row(c).Gap(8).AlignItems(myui.Center).MinWidth(0).Children(func() {
		if icon != nil {
			myui.Icon(c, icon).Size(iconSize, iconSize).TextColor(t.TextMuted).Shrink(0)
		}
		myui.Text(c, title).FontSize(16).Bold()
	})
}

// fieldCaption is a form label, optionally followed by a help control.
func fieldCaption(c *myui.Context, editors *Editors, caption, helpID, helpLabel, helpText string) {
	myui.Row(c).Gap(6).AlignItems(myui.Center).MinWidth(0).Children(func() {
		myui.Text(c, caption).FontSize(13).Bold()
		if helpText != "" {
			helpHint(c, editors, helpID, helpLabel, helpText)
		}
	})
}

// emptyState is a muted placeholder with an icon.
func emptyState(c *myui.Context, icon *myui.SVG, text string) {
	t := c.Theme()
	myui.Column(c).MinHeight(80).Gap(8).AlignItems(myui.Center).Justify(myui.Center).Children(func() {
		if icon != nil {
			myui.Icon(c, icon).Size(28, 28).TextColor(t.TextMuted)
		}
		myui.Text(c, text).TextColor(t.TextMuted)
	})
}

// panel is a surface card used by settings and similar pages.
func panel(c *myui.Context, body func()) {
	t := c.Theme()
	myui.Column(c).Padding(14, 16).Gap(10).Radius(10).Background(t.Surface).MinWidth(0).Children(body)
}
