package ui

import (
	"context"
	"strings"
	"sync"

	"devbox/internal/model"
	"devbox/internal/tools/clipboard"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	myui "github.com/egoist/mygo/ui"
)

// ClipboardState is the clipboard tool's history, search, and save status
// for the life of the window.
type ClipboardState struct {
	mu         sync.Mutex
	History    clipboard.History
	Dir        string
	Locked     bool
	SaveFailed bool
	saveGen    int
	writeMu    sync.Mutex
	epoch      int

	Query          string
	list           myui.ListState
	chosen         myui.Selection[string]
	minimized      bool
	confirmClear   bool
	confirmReplace bool
	images         map[string]myui.ImageSource

	app     *model.App
	win     *mygo.Window
	stop    context.CancelFunc
	started bool
}

func newClipboardState() *ClipboardState {
	return &ClipboardState{}
}

// Load reads the history in dir. A file that cannot be opened stays on
// disk and the tool starts from an empty history.
func (st *ClipboardState) Load(dir string) {
	if st == nil {
		return
	}
	st.Dir = dir
	h, err := clipboard.Load(dir)
	if err != nil {
		st.Locked = true
		st.History = clipboard.History{}
		return
	}
	st.History = h
}

// Attach remembers where background saves publish status.
func (st *ClipboardState) Attach(a *model.App, win *mygo.Window) {
	if st == nil {
		return
	}
	st.app = a
	if win != nil {
		st.win = win
	}
}

// Start watches the system clipboard until Close.
func (st *ClipboardState) Start() {
	if st == nil || st.started {
		return
	}
	st.started = true
	ctx, cancel := context.WithCancel(context.Background())
	st.stop = cancel
	startWatch(ctx, st.win, st)
}

// Close stops the clipboard watch.
func (st *ClipboardState) Close() {
	if st != nil && st.stop != nil {
		st.stop()
	}
}

// Leave drops the search when another tool is showing.
func (st *ClipboardState) Leave() {
	if st == nil {
		return
	}
	st.Query = ""
	st.chosen.Clear()
	st.confirmClear = false
	st.confirmReplace = false
}

func (st *ClipboardState) noteCapture(win *mygo.Window, cap clipboard.Capture) {
	st.mu.Lock()
	changed := st.History.Ingest(cap)
	locked := st.Locked
	st.mu.Unlock()
	if !changed {
		return
	}
	if !locked {
		st.persist()
	}
	if win != nil {
		win.Update(func() {})
	}
}

func (st *ClipboardState) epochNow() int {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.epoch
}

func clipboardWorkspace(a *model.App, editors *Editors, c *myui.Context) {
	st := editors.Clipboard
	if st == nil {
		st = newClipboardState()
		editors.Clipboard = st
	}
	st.Attach(a, editors.window)
	st.pruneImages()
	t := c.Theme()
	rows := st.visible()
	picked := st.picked(rows)
	var writeID, menuRow, act string
	myui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Padding(pagePadY, pagePadX).Gap(12).Children(func() {
		myui.Row(c).Gap(8).AlignItems(myui.Center).Children(func() {
			myui.Icon(c, lucide("search")).Size(iconSize, iconSize).TextColor(t.TextMuted).Shrink(0)
			myui.TextInput(c.Key("clipboard-search"), &st.Query).Placeholder("搜索文本或路径").Label("搜索").Grow(1).MinWidth(0)
			if actionButton(c, lucide("trash-2"), "清空").Shrink(0).Clicked() {
				st.confirmClear = true
			}
			if actionButton(c, lucide("copy"), "复制").Shrink(0).Disabled(len(picked) == 0).Clicked() {
				act = "copy"
			}
			if actionButton(c, lucide("send"), "发送").Shrink(0).Disabled(len(picked) == 0).Clicked() {
				act = "send"
			}
		})
		if st.Locked {
			myui.Row(c).Gap(12).AlignItems(myui.Center).Children(func() {
				myui.Text(c, "旧历史打不开。这次运行里的新记录还没写入。").Grow(1).MinWidth(0).TextColor(t.Danger)
				if myui.Button(c, "丢掉旧历史").Shrink(0).Clicked() {
					st.confirmReplace = true
				}
			})
		}
		if st.SaveFailed {
			myui.Text(c, "剪贴板历史没保存成功").TextColor(t.Danger)
		}
		if len(rows) == 0 {
			msg := "还没有记录"
			icon := lucide("clipboard")
			if st.Query != "" {
				msg = "没有匹配的记录"
				icon = lucide("search")
			}
			emptyState(c, icon, msg)
		}
		st.list.Key = func(i int) any {
			if i < 0 || i >= len(rows) {
				return i
			}
			return rows[i].ID
		}
		myui.List(c, &st.list, len(rows)).Grow(1).MinHeight(0).Rows(func(row myui.ListRow) {
			rec := rows[row.Index]
			id := rec.ID
			line := myui.Row(row.Context).Grow(1).FillWidth().MinWidth(0).Gap(12).AlignItems(myui.Center).Padding(8, 4)
			line.ContextMenu(func(m *myui.Menu) {
				copied := m.Item("复制").Chosen()
				sent := m.Item("发送").Chosen()
				deleted := m.Item("删除").Chosen()
				switch {
				case copied:
					act = "copy"
				case sent:
					act = "send"
				case deleted:
					act = "delete"
				default:
					menuRow = id
				}
			})
			// OnClick runs after this build and asks for another pass, so the
			// highlight is in the frame that handled the click. RowClicked
			// changes the selection only after the row has already been drawn.
			doubled := line.DoubleClicked()
			if doubled {
				writeID = id
			}
			line.OnClick(func() {
				if doubled {
					st.chosen.Add(id)
					return
				}
				st.toggle(id)
			})
			on := st.chosen.Has(id)
			line.Selected(on)
			line.Children(func() {
				kindColor := t.Text
				if !on {
					kindColor = t.TextMuted
				}
				myui.Icon(row.Context, kindIcon(rec.Kind)).Size(iconSize, iconSize).TextColor(kindColor).Shrink(0)
				kind := myui.Text(row.Context, kindLabel(rec.Kind)).Width(40).Shrink(0)
				if !on {
					kind.TextColor(t.TextMuted)
				}
				myui.Row(row.Context).Grow(1).MinWidth(0).AlignItems(myui.Center).Children(func() {
					if rec.Kind == clipboard.KindImage {
						if src := st.picture(rec); src != nil {
							myui.Image(row.Context, src).Height(48).Shrink(0)
						} else {
							missing := myui.Text(row.Context, "无法显示")
							if !on {
								missing.TextColor(t.TextMuted)
							}
						}
						return
					}
					myui.Text(row.Context, preview(rec)).MinWidth(0)
				})
			})
		})
	})
	if menuRow != "" && !st.chosen.Has(menuRow) {
		st.chosen.Clear()
		st.chosen.Add(menuRow)
	}
	if writeID != "" {
		st.chosen.Add(writeID)
		st.writeBack(c.Services(), writeID)
	}
	switch act {
	case "delete":
		st.removePicked(picked)
	case "copy":
		st.apply(c.Services(), picked, false)
	case "send":
		st.apply(c.Services(), picked, true)
	}
	switch myui.AlertDialog(c, &st.confirmClear, "清空剪贴板历史？", "系统剪贴板里当前的内容还在。", "取消", "确认清空") {
	case 1:
		st.clear()
	}
	switch myui.AlertDialog(c, &st.confirmReplace, "丢掉打不开的历史？", "打不开的那份会被这次运行里的记录替换。", "取消", "确认丢掉") {
	case 1:
		st.unlock()
	}
}

func (st *ClipboardState) visible() []clipboard.Record {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.History.Visible(st.Query)
}

func (st *ClipboardState) writeBack(svc myui.Services, id string) {
	st.mu.Lock()
	rec, ok := st.History.ByID(id)
	var raised bool
	if ok {
		st.epoch++
		raised = st.History.Raise(id)
	}
	st.mu.Unlock()
	if !ok {
		return
	}
	if err := putClipboard(svc, rec); err != nil {
		st.minimized = false
		st.setStatus("失败", "没能写回系统剪贴板")
		return
	}
	st.minimized = false
	st.setStatus("已写回", "")
	if raised {
		st.persist()
	}
}

func (st *ClipboardState) picked(rows []clipboard.Record) []clipboard.Record {
	var out []clipboard.Record
	for _, rec := range rows {
		if st.chosen.Has(rec.ID) {
			out = append(out, rec)
		}
	}
	return out
}

func (st *ClipboardState) toggle(id string) {
	if st.chosen.Has(id) {
		st.chosen.Remove(id)
		return
	}
	st.chosen.Add(id)
}

func (st *ClipboardState) apply(svc myui.Services, recs []clipboard.Record, send bool) {
	rec, err := clipboard.Combine(recs)
	if err != nil {
		st.minimized = false
		st.setStatus("失败", "不能一起复制")
		return
	}
	ids := make([]string, len(recs))
	for i, item := range recs {
		ids[i] = item.ID
	}
	st.mu.Lock()
	st.epoch++
	raised := false
	for i := len(ids) - 1; i >= 0; i-- {
		if st.History.Raise(ids[i]) {
			raised = true
		}
	}
	st.mu.Unlock()
	if err := putClipboard(svc, rec); err != nil {
		st.minimized = false
		st.setStatus("失败", "没能写回系统剪贴板")
		return
	}
	if send {
		st.minimized = true
		if st.win != nil {
			st.win.Minimize()
		}
		st.setStatus("已发送", "")
	} else {
		st.minimized = false
		st.setStatus("已写回", "")
	}
	if raised {
		st.persist()
	}
}

func (st *ClipboardState) removePicked(recs []clipboard.Record) {
	if len(recs) == 0 {
		return
	}
	st.mu.Lock()
	changed := false
	for _, rec := range recs {
		if st.History.Delete(rec.ID) {
			changed = true
		}
	}
	st.mu.Unlock()
	if !changed {
		return
	}
	for _, rec := range recs {
		delete(st.images, rec.ID)
		st.chosen.Remove(rec.ID)
	}
	st.setStatus("已删除", "")
	st.persist()
}

func (st *ClipboardState) clear() {
	st.mu.Lock()
	changed := st.History.Clear()
	st.mu.Unlock()
	st.images = nil
	st.chosen.Clear()
	if !changed {
		return
	}
	st.setStatus("已清空", "")
	st.persist()
}

func (st *ClipboardState) unlock() {
	st.mu.Lock()
	st.Locked = false
	st.mu.Unlock()
	st.persist()
}

func (st *ClipboardState) setStatus(status, err string) {
	if st.app == nil {
		return
	}
	st.app.Status = status
	st.app.Error = err
}

func (st *ClipboardState) pruneImages() {
	if len(st.images) == 0 {
		return
	}
	st.mu.Lock()
	live := make(map[string]struct{}, len(st.History.Records))
	for _, rec := range st.History.Records {
		live[rec.ID] = struct{}{}
	}
	st.mu.Unlock()
	for id := range st.images {
		if _, ok := live[id]; !ok {
			delete(st.images, id)
		}
	}
}

func (st *ClipboardState) picture(rec clipboard.Record) myui.ImageSource {
	if st.images == nil {
		st.images = map[string]myui.ImageSource{}
	}
	if src, ok := st.images[rec.ID]; ok {
		return src
	}
	src, err := myui.DecodeImage(rec.Image)
	if err != nil {
		return nil
	}
	st.images[rec.ID] = src
	return src
}

func (st *ClipboardState) persist() {
	st.mu.Lock()
	if st.Locked || st.Dir == "" {
		st.mu.Unlock()
		return
	}
	st.saveGen++
	gen := st.saveGen
	snap := st.History.Clone()
	dir := st.Dir
	st.mu.Unlock()

	go func() {
		st.writeMu.Lock()
		defer st.writeMu.Unlock()
		st.mu.Lock()
		latest := st.saveGen
		st.mu.Unlock()
		if gen != latest {
			return
		}
		err := clipboard.Save(dir, snap)
		done := func() {
			st.mu.Lock()
			defer st.mu.Unlock()
			if gen != st.saveGen {
				return
			}
			st.SaveFailed = err != nil
			if st.app == nil {
				return
			}
			if err != nil {
				st.app.Status = "失败"
				st.app.Error = "剪贴板历史没保存成功"
				return
			}
			if st.app.Error == "剪贴板历史没保存成功" {
				st.app.Error = ""
				if st.app.Status == "失败" {
					st.app.Status = model.StatusReady
				}
			}
		}
		if st.win != nil {
			st.win.Update(done)
		} else {
			done()
		}
	}()
}

func putClipboard(svc myui.Services, rec clipboard.Record) error {
	switch rec.Kind {
	case clipboard.KindText:
		svc.WriteClipboard(rec.Text)
		return nil
	case clipboard.KindImage:
		svc.WriteClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, rec.Image))))
		return nil
	case clipboard.KindFile:
		data, err := transfer.FileData(rec.Paths...)
		if err != nil {
			return err
		}
		svc.WriteClipboardData(data)
		return nil
	default:
		return clipboard.ErrLocked
	}
}

func kindLabel(kind clipboard.Kind) string {
	switch kind {
	case clipboard.KindFile:
		return "文件"
	case clipboard.KindImage:
		return "图像"
	default:
		return "文本"
	}
}

func kindIcon(kind clipboard.Kind) *myui.SVG {
	switch kind {
	case clipboard.KindFile:
		return lucide("file")
	case clipboard.KindImage:
		return lucide("image")
	default:
		return lucide("type")
	}
}

func preview(rec clipboard.Record) string {
	var text string
	switch rec.Kind {
	case clipboard.KindFile:
		text = strings.Join(rec.Paths, "、")
	case clipboard.KindImage:
		text = "图像"
	default:
		text = strings.ReplaceAll(rec.Text, "\n", " ")
	}
	runes := []rune(text)
	if len(runes) > 160 {
		return string(runes[:160]) + "…"
	}
	return text
}
