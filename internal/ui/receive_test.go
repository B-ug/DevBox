package ui

import (
	"slices"
	"testing"

	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

func TestReceive(t *testing.T) {
	a := model.New()
	editors, tt := layoutTester(a, 1200, 800)
	receive := func(tool, text, status string) {
		t.Helper()
		editors.Receive(a, tool, text)
		tt.Frame()
		tt.Frame()
		if a.CurrentTool != tool || a.Status != status {
			t.Fatalf("%s %q: tool %s status %s", tool, text, a.CurrentTool, a.Status)
		}
	}
	const filled, empty = "已填入选中的文字", "没有取到选中的文字"

	editors.Translate.Result = "旧译文"
	editors.OpenPalette()
	receive(model.ToolTranslate, "hello", filled)
	shown := slices.ContainsFunc(tt.AccessAll(), func(box myui.AccessInfo) bool {
		return box.Name == "原文" && box.Value == "hello"
	})
	if !shown || editors.Translate.Result != "" || !editors.Showing(a, model.ToolTranslate) {
		t.Fatalf("shown %v translate %+v", shown, editors.Translate)
	}
	receive(model.ToolTranslate, "", empty)
	if editors.Translate.Source != "hello" {
		t.Fatalf("nothing selected replaced the source with %q", editors.Translate.Source)
	}

	receive(model.ToolJSON, `{"a":1}`, filled)
	receive(model.ToolBase64, "aGk=", filled)
	if editors.JSON.Buffer.String() != `{"a":1}` || editors.Base64.Buffer.String() != "aGk=" {
		t.Fatalf("json %q base64 %q", editors.JSON.Buffer.String(), editors.Base64.Buffer.String())
	}

	receive(model.ToolTimestamp, " 1700000000\n", filled)
	receive(model.ToolTimestamp, "2026-12-22 15:00:00", filled)
	if editors.Clock.Timestamp != "1700000000" || editors.Clock.Date != "2026-12-22 15:00:00" {
		t.Fatalf("clock %+v", editors.Clock)
	}
}
