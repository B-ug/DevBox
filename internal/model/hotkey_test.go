package model

import (
	"slices"
	"testing"
)

func TestNormalizeHotkey(t *testing.T) {
	for in, want := range map[string]string{
		"":             HotkeyDefault,
		"Ctrl+Q":       "Ctrl+Q",
		"Shift+Alt+D":  "Alt+Shift+D",
		"Win+`":        "Win+`",
		"F8":           "F8",
		"Shift+F8":     "Shift+F8",
		"Q":            HotkeyDefault,
		"Shift+Q":      HotkeyDefault,
		"F":            HotkeyDefault,
		"Ctrl+Escape":  HotkeyDefault,
		"Hyper+Q":      HotkeyDefault,
		"Ctrl+":        HotkeyDefault,
		HotkeyOff:      HotkeyOff,
	} {
		if got := NormalizeHotkey(in); got != want {
			t.Fatalf("NormalizeHotkey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSearchTools(t *testing.T) {
	ids := func(query string) []string {
		var got []string
		for _, tool := range SearchTools(query) {
			got = append(got, tool.ID)
		}
		return got
	}
	if got := ids("  "); len(got) != len(Tools()) {
		t.Fatalf("blank query %q", got)
	}
	if got := ids("JSON"); !slices.Equal(got, []string{ToolJSON}) {
		t.Fatalf("JSON %q", got)
	}
	if got := ids("datetime"); !slices.Equal(got, []string{ToolTimestamp}) {
		t.Fatalf("id %q", got)
	}
	// "文本" appears only in summaries; "翻" matches a name.
	if got := ids("文本"); !slices.Contains(got, ToolTranslate) || !slices.Contains(got, ToolClipboard) {
		t.Fatalf("summary %q", got)
	}
	if got := ids("zzz"); got != nil {
		t.Fatalf("no match %q", got)
	}
}
