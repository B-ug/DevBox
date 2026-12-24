package ui

import "testing"

func TestLucideIconsParse(t *testing.T) {
	if len(lucideIcons) == 0 {
		t.Fatal("no lucide icons loaded")
	}
	for _, name := range []string{
		"braces", "binary", "clock", "file-text", "languages", "globe", "coins",
		"clipboard", "cloud-sun", "settings", "info", "circle-help", "copy",
	} {
		if lucide(name) == nil {
			t.Fatalf("missing %s", name)
		}
	}
}
