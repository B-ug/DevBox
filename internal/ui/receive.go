package ui

import (
	"strconv"
	"strings"

	"devbox/internal/model"
)

// Receive switches to tool and fills its input with text copied from another
// program. Empty text leaves what the tool already holds.
func (e *Editors) Receive(a *model.App, tool, text string) {
	e.ShowTool(a, tool)
	// Switch now: the next build would clear the status set below.
	syncNavigation(a)
	a.Error, a.Elapsed = "", ""
	if strings.TrimSpace(text) == "" {
		a.Status = "没有取到选中的文字"
		return
	}
	switch tool {
	case model.ToolJSON:
		e.JSON.Buffer.Set(text)
	case model.ToolBase64:
		e.Base64.Buffer.Set(text)
	case model.ToolTimestamp:
		// A number is a timestamp, and anything else is a date.
		value := strings.TrimSpace(text)
		if _, err := strconv.ParseInt(value, 10, 64); err == nil {
			e.Clock.Timestamp = value
		} else {
			e.Clock.Date = value
		}
		e.Clock.Result = ""
	case model.ToolTranslate:
		e.Translate.replaceSource(text)
	default:
		return
	}
	a.Status = "已填入选中的文字"
}
