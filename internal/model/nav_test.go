package model

import (
	"slices"
	"testing"
)

func TestNewShowsEveryTool(t *testing.T) {
	a := New()
	if got, want := idsOf(a.VisibleTools()), idsOf(Tools()); !slices.Equal(got, want) {
		t.Fatalf("visible %v", got)
	}
	if hidden := a.HiddenToolIDs(); len(hidden) != 0 {
		t.Fatalf("hidden %v", hidden)
	}
}

func TestUseToolLayout(t *testing.T) {
	a := New()
	a.UseToolLayout(
		[]string{ToolWeather, "nope", ToolWeather, ToolJSON},
		[]string{ToolJSON, ToolJSON, "gone"},
	)
	wantOrder := []string{ToolWeather, ToolJSON, ToolBase64, ToolTimestamp, ToolPDF, ToolTranslate, ToolTunnel, ToolGold, ToolClipboard}
	if got := a.ToolIDs(); !slices.Equal(got, wantOrder) {
		t.Fatalf("order %v", got)
	}
	if got := a.HiddenToolIDs(); !slices.Equal(got, []string{ToolJSON}) {
		t.Fatalf("hidden %v", got)
	}
	if got := idsOf(a.VisibleTools()); slices.Contains(got, ToolJSON) || got[0] != ToolWeather {
		t.Fatalf("visible %v", got)
	}

	a.UseToolLayout(nil, nil)
	if got, want := a.ToolIDs(), idsOf(Tools()); !slices.Equal(got, want) {
		t.Fatalf("empty order %v", got)
	}
}

func TestMoveVisibleToolsKeepsHiddenPlaces(t *testing.T) {
	a := New()
	a.UseToolLayout(idsOf(Tools()), []string{ToolBase64})
	// Shown: JSON, 时间戳, PDF, ...
	if !a.MoveVisibleTools([]int{2}, 0) {
		t.Fatal("expected PDF to move to the front")
	}
	if got := idsOf(a.VisibleTools()); got[0] != ToolPDF || got[1] != ToolJSON {
		t.Fatalf("visible %v", got)
	}
	if got := a.ToolIDs(); got[0] != ToolPDF || got[1] != ToolBase64 || got[2] != ToolJSON {
		t.Fatalf("order %v", got)
	}
	if a.MoveVisibleTools([]int{0}, 0) || a.MoveVisibleTools([]int{0}, 1) {
		t.Fatal("dropping a tool on itself changed the order")
	}
}

func TestKeepToolsLimit(t *testing.T) {
	got := keepTools([]string{ToolJSON, "nope", ToolJSON, ToolBase64, ToolTimestamp}, 2)
	if !slices.Equal(got, []string{ToolJSON, ToolBase64}) {
		t.Fatalf("kept %v", got)
	}
}

func idsOf(tools []Tool) []string {
	ids := make([]string, len(tools))
	for i, tool := range tools {
		ids[i] = tool.ID
	}
	return ids
}
