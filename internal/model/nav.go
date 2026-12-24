package model

import "slices"

// ToolPref is one tool's place in the sidebar: its id, and whether the
// sidebar lists it.
type ToolPref struct {
	ID    string
	Shown bool
}

// initToolPrefs lists every catalog tool, shown, in catalog order.
func (a *App) initToolPrefs() {
	a.ToolPrefs = defaultToolPrefs()
}

func defaultToolPrefs() []ToolPref {
	tools := Tools()
	prefs := make([]ToolPref, len(tools))
	for i, tool := range tools {
		prefs[i] = ToolPref{ID: tool.ID, Shown: true}
	}
	return prefs
}

// UseToolLayout restores a saved order and the tools hidden from the
// sidebar. Unknown ids are dropped, missing catalog tools are appended
// and shown, and an empty order keeps the catalog order.
func (a *App) UseToolLayout(order, hidden []string) {
	ids := keepTools(order, 0)
	for _, tool := range Tools() {
		if !slices.Contains(ids, tool.ID) {
			ids = append(ids, tool.ID)
		}
	}
	hide := map[string]struct{}{}
	for _, id := range keepTools(hidden, 0) {
		hide[id] = struct{}{}
	}
	prefs := make([]ToolPref, len(ids))
	for i, id := range ids {
		_, hidden := hide[id]
		prefs[i] = ToolPref{ID: id, Shown: !hidden}
	}
	a.ToolPrefs = prefs
}

// VisibleTools is the sidebar list: shown tools, in the user's order.
func (a *App) VisibleTools() []Tool {
	var out []Tool
	for _, pref := range a.prefs() {
		if !pref.Shown {
			continue
		}
		if tool, ok := Lookup(pref.ID); ok {
			out = append(out, tool)
		}
	}
	return out
}

// ToolIDs is the saved order of every catalog tool.
func (a *App) ToolIDs() []string {
	prefs := a.prefs()
	ids := make([]string, len(prefs))
	for i, pref := range prefs {
		ids[i] = pref.ID
	}
	return ids
}

// HiddenToolIDs is the tools the sidebar does not list.
func (a *App) HiddenToolIDs() []string {
	var ids []string
	for _, pref := range a.prefs() {
		if !pref.Shown {
			ids = append(ids, pref.ID)
		}
	}
	return ids
}

// MoveVisibleTools reorders the shown tools the way a list drop asks:
// the rows, in order, go before the row at to, or to the end when to is
// the number of shown tools. Hidden tools keep their places among the
// neighbours they already had. It reports whether the order changed.
func (a *App) MoveVisibleTools(rows []int, to int) bool {
	prefs := append([]ToolPref{}, a.prefs()...)
	var visible []int
	for i, pref := range prefs {
		if pref.Shown {
			visible = append(visible, i)
		}
	}
	if len(visible) == 0 {
		return false
	}
	moved := moveIndex(len(visible), rows, to)
	if slices.Equal(moved, indexRange(len(visible))) {
		return false
	}
	nextVisible := make([]ToolPref, len(visible))
	for i, from := range moved {
		nextVisible[i] = prefs[visible[from]]
	}
	at := 0
	for _, i := range visible {
		prefs[i] = nextVisible[at]
		at++
	}
	a.ToolPrefs = prefs
	return true
}

func (a *App) prefs() []ToolPref {
	if len(a.ToolPrefs) == 0 {
		return defaultToolPrefs()
	}
	return a.ToolPrefs
}

// keepTools returns known ids in order, without duplicates. A positive
// limit stops after that many.
func keepTools(ids []string, limit int) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		if _, ok := Lookup(id); !ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
		if limit > 0 && len(out) == limit {
			break
		}
	}
	return out
}

func indexRange(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// moveIndex returns the order after moving rows before index to.
func moveIndex(n int, rows []int, to int) []int {
	items := indexRange(n)
	return moveItems(items, rows, to)
}

func moveItems[T any](items []T, rows []int, to int) []T {
	moved := make([]T, 0, len(rows))
	rest := make([]T, 0, len(items))
	before := 0
	seen := map[int]struct{}{}
	for _, row := range rows {
		if row < 0 || row >= len(items) {
			continue
		}
		seen[row] = struct{}{}
	}
	for i, it := range items {
		if _, ok := seen[i]; ok {
			moved = append(moved, it)
			if i < to {
				before++
			}
			continue
		}
		rest = append(rest, it)
	}
	at := to - before
	if at < 0 {
		at = 0
	}
	if at > len(rest) {
		at = len(rest)
	}
	return slices.Concat(rest[:at], moved, rest[at:])
}
