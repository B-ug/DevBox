package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"testing"
	"time"

	"devbox/internal/model"
	"devbox/internal/tools/clipboard"

	"github.com/egoist/mygo/transfer"
)

func TestClipboardWriteBackSearchDeleteAndClear(t *testing.T) {
	a := model.New()
	editors, tt := layoutTester(a, 1200, 800)
	editors.Clipboard.mu.Lock()
	editors.Clipboard.History = clipboard.History{
		NextID: 2,
		Records: []clipboard.Record{
			{ID: "2", Kind: clipboard.KindText, Text: "beta"},
			{ID: "1", Kind: clipboard.KindText, Text: "alpha"},
		},
	}
	editors.Clipboard.mu.Unlock()

	if err := tt.Click("剪贴板"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("alpha") || !tt.HasText("beta") || tt.HasText("还没有记录") || tt.HasText("删除") {
		t.Fatalf("texts %q", tt.Texts())
	}
	clickApart(t, tt, "alpha")
	if tt.Clipboard() != "" || !editors.Clipboard.chosen.Has("1") || editors.Clipboard.chosen.Len() != 1 {
		t.Fatalf("click clipboard %q chosen %d", tt.Clipboard(), editors.Clipboard.chosen.Len())
	}
	if err := tt.Click("alpha"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "alpha" || editors.Clipboard.History.Records[0].Text != "alpha" || a.Status != "已写回" || editors.Clipboard.minimized || !editors.Clipboard.chosen.Has("1") {
		t.Fatalf("clipboard %q history %+v status %s minimized %v", tt.Clipboard(), editors.Clipboard.History.Records, a.Status, editors.Clipboard.minimized)
	}

	if err := tt.Click("搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Type("alp")
	tt.Frame()
	if tt.HasText("beta") || !tt.HasText("alpha") {
		t.Fatalf("search texts %q query %q", tt.Texts(), editors.Clipboard.Query)
	}

	if err := tt.Click("JSON"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("剪贴板"); err != nil {
		t.Fatal(err)
	}
	if editors.Clipboard.Query != "" || editors.Clipboard.chosen.Len() != 0 || !tt.HasText("beta") || !tt.HasText("alpha") {
		t.Fatalf("query %q chosen %d texts %q", editors.Clipboard.Query, editors.Clipboard.chosen.Len(), tt.Texts())
	}

	tt.Advance(time.Second)
	if err := tt.RightClick("alpha"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("删除"); err != nil {
		t.Fatal(err)
	}
	if len(editors.Clipboard.History.Records) != 1 || editors.Clipboard.History.Records[0].Text != "beta" || a.Status != "已删除" {
		t.Fatalf("after delete %+v status %s", editors.Clipboard.History.Records, a.Status)
	}

	if err := tt.Click("清空"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if len(editors.Clipboard.History.Records) != 1 {
		t.Fatalf("cancel cleared %+v", editors.Clipboard.History.Records)
	}
	if err := tt.Click("清空"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("确认清空"); err != nil {
		t.Fatal(err)
	}
	if len(editors.Clipboard.History.Records) != 0 || a.Status != "已清空" || !tt.HasText("还没有记录") {
		t.Fatalf("cleared %+v status %s texts %q", editors.Clipboard.History.Records, a.Status, tt.Texts())
	}
}

func TestClipboardWritesFileAndImage(t *testing.T) {
	a := model.New()
	editors, tt := layoutTester(a, 1200, 800)
	path := filepath.Join(t.TempDir(), "note.txt")
	editors.Clipboard.History = clipboard.History{
		NextID: 2,
		Records: []clipboard.Record{
			{ID: "1", Kind: clipboard.KindFile, Paths: []string{path}},
			{ID: "2", Kind: clipboard.KindImage, Image: []byte{1, 2, 3, 4}},
		},
	}
	if err := tt.Click("剪贴板"); err != nil {
		t.Fatal(err)
	}
	doubleClick(t, tt, path)
	files, err := tt.ClipboardData().Files()
	if err != nil || len(files) != 1 || files[0] != path {
		t.Fatalf("files %v %v", files, err)
	}
	doubleClick(t, tt, "图像")
	got, err := tt.ClipboardData().Read(transfer.PNG)
	if err != nil || string(got) != "\x01\x02\x03\x04" {
		t.Fatalf("image %v %v", got, err)
	}
}

func TestClipboardImageClickWritesBack(t *testing.T) {
	a := model.New()
	editors, tt := layoutTester(a, 1200, 800)
	pngBytes := tinyPNG(t)
	editors.Clipboard.History = clipboard.History{
		NextID: 1,
		Records: []clipboard.Record{
			{ID: "1", Kind: clipboard.KindImage, Image: pngBytes},
		},
	}
	if err := tt.Click("剪贴板"); err != nil {
		t.Fatal(err)
	}
	label, ok := tt.Find("图像")
	if !ok {
		t.Fatal("missing kind label")
	}
	// Just to the right of the kind label, on the thumbnail.
	x, y := label.X+label.W+20, label.Y+label.H/2
	tt.Advance(time.Second)
	tt.ClickAt(x, y)
	if got, err := tt.ClipboardData().Read(transfer.PNG); err == nil && len(got) > 0 {
		t.Fatalf("single click wrote %d bytes", len(got))
	}
	tt.ClickAt(x, y)
	got, err := tt.ClipboardData().Read(transfer.PNG)
	if err != nil || !bytes.Equal(got, pngBytes) {
		t.Fatalf("image %d bytes, err %v", len(got), err)
	}
	if editors.Clipboard.History.Records[0].ID != "1" || a.Status != "已写回" {
		t.Fatalf("history %+v status %s", editors.Clipboard.History.Records, a.Status)
	}
}

func tinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	img.Set(0, 0, color.NRGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestClipboardLockedHistoryNeedsConfirmation(t *testing.T) {
	a := model.New()
	editors, tt := layoutTester(a, 1200, 800)
	editors.Clipboard.Locked = true
	editors.Clipboard.History.Ingest(clipboard.Capture{HasText: true, Text: "kept"})
	if err := tt.Click("剪贴板"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("旧历史打不开。这次运行里的新记录还没写入。") || !tt.HasText("kept") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if err := tt.Click("丢掉旧历史"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if !editors.Clipboard.Locked {
		t.Fatal("cancel unlocked")
	}
	if err := tt.Click("丢掉旧历史"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("确认丢掉"); err != nil {
		t.Fatal(err)
	}
	if editors.Clipboard.Locked {
		t.Fatal("still locked")
	}
}

func TestClipboardSelectionPaintsOnClick(t *testing.T) {
	a := model.New()
	editors, tt := layoutTester(a, 1200, 800)
	editors.Clipboard.History = clipboard.History{
		NextID:  2,
		Records: []clipboard.Record{{ID: "1", Kind: clipboard.KindText, Text: "alpha"}},
	}
	if err := tt.Click("剪贴板"); err != nil {
		t.Fatal(err)
	}
	label, ok := tt.Find("alpha")
	if !ok {
		t.Fatal("missing alpha")
	}
	x, y := label.X+2, label.Y+label.H/2
	pixel := func() color.RGBA {
		t.Helper()
		return tt.Image().RGBAAt(int(x), int(y))
	}
	tt.Move(label.X+label.W/2, label.Y+label.H/2)
	tt.Frame()
	idle := pixel()
	tt.Advance(time.Second)
	tt.ClickAt(label.X+label.W/2, label.Y+label.H/2)
	selected := pixel()
	if selected == idle || !editors.Clipboard.chosen.Has("1") {
		t.Fatalf("click pixel %v idle %v chosen %v", selected, idle, editors.Clipboard.chosen.Has("1"))
	}
	tt.Frame()
	if pixel() != selected {
		t.Fatal("highlight waited for a later frame")
	}
	tt.Advance(time.Second)
	tt.ClickAt(label.X+label.W/2, label.Y+label.H/2)
	if pixel() == selected || editors.Clipboard.chosen.Has("1") {
		t.Fatalf("second click pixel %v selected %v chosen %v", pixel(), selected, editors.Clipboard.chosen.Has("1"))
	}
}

func TestClipboardSelectionCopySendAndDelete(t *testing.T) {
	a := model.New()
	editors, tt := layoutTester(a, 1200, 800)
	editors.Clipboard.History = clipboard.History{
		NextID: 4,
		Records: []clipboard.Record{
			{ID: "3", Kind: clipboard.KindText, Text: "c"},
			{ID: "2", Kind: clipboard.KindText, Text: "b"},
			{ID: "1", Kind: clipboard.KindText, Text: "a"},
		},
	}
	if err := tt.Click("剪贴板"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("复制"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "" || a.Status == "已写回" {
		t.Fatalf("copy with nothing selected: clipboard %q status %s", tt.Clipboard(), a.Status)
	}
	clickApart(t, tt, "b")
	clickApart(t, tt, "a")
	clickApart(t, tt, "b")
	if editors.Clipboard.chosen.Has("2") || !editors.Clipboard.chosen.Has("1") {
		t.Fatal("second click on b did not clear only b")
	}
	clickApart(t, tt, "b")
	if err := tt.Click("复制"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "b\na" || editors.Clipboard.minimized || a.Status != "已写回" {
		t.Fatalf("copy clipboard %q status %s minimized %v", tt.Clipboard(), a.Status, editors.Clipboard.minimized)
	}
	ids := recordIDs(editors.Clipboard.History.Records)
	if ids[0] != "2" || ids[1] != "1" || ids[2] != "3" {
		t.Fatalf("raised %v", ids)
	}
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "b\na" || !editors.Clipboard.minimized || a.Status != "已发送" {
		t.Fatalf("send clipboard %q status %s minimized %v", tt.Clipboard(), a.Status, editors.Clipboard.minimized)
	}

	editors.Clipboard.mu.Lock()
	editors.Clipboard.History.Records = append([]clipboard.Record{{ID: "4", Kind: clipboard.KindImage, Image: []byte{9}}}, editors.Clipboard.History.Records...)
	editors.Clipboard.mu.Unlock()
	tt.Frame()
	clickApart(t, tt, "图像")
	before := tt.Clipboard()
	if err := tt.Click("复制"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != before || a.Status != "失败" || a.Error != "不能一起复制" || editors.Clipboard.minimized {
		t.Fatalf("mixed clipboard %q status %s error %s minimized %v", tt.Clipboard(), a.Status, a.Error, editors.Clipboard.minimized)
	}

	clickApart(t, tt, "图像")
	tt.Advance(time.Second)
	if err := tt.RightClick("b"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Menu(); len(got) != 3 || got[0] != "复制" || got[1] != "发送" || got[2] != "删除" {
		t.Fatalf("menu %q", got)
	}
	if err := tt.ChooseMenuItem("删除"); err != nil {
		t.Fatal(err)
	}
	ids = recordIDs(editors.Clipboard.History.Records)
	if len(ids) != 2 || ids[0] != "4" || ids[1] != "3" || a.Status != "已删除" {
		t.Fatalf("deleted %v status %s", ids, a.Status)
	}
}

func TestClipboardRightClickSelectsOnlyThatRow(t *testing.T) {
	a := model.New()
	editors, tt := layoutTester(a, 1200, 800)
	editors.Clipboard.History = clipboard.History{
		NextID: 3,
		Records: []clipboard.Record{
			{ID: "2", Kind: clipboard.KindText, Text: "beta"},
			{ID: "1", Kind: clipboard.KindText, Text: "alpha"},
		},
	}
	if err := tt.Click("剪贴板"); err != nil {
		t.Fatal(err)
	}
	clickApart(t, tt, "beta")
	tt.Advance(time.Second)
	if err := tt.RightClick("alpha"); err != nil {
		t.Fatal(err)
	}
	if editors.Clipboard.chosen.Has("2") || !editors.Clipboard.chosen.Has("1") {
		t.Fatal("right-click kept the previous selection")
	}
	if err := tt.ChooseMenuItem("发送"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "alpha" || !editors.Clipboard.minimized || a.Status != "已发送" || editors.Clipboard.History.Records[0].Text != "alpha" {
		t.Fatalf("send clipboard %q status %s history %+v", tt.Clipboard(), a.Status, editors.Clipboard.History.Records)
	}
}

func TestClipboardCopiesFilePathsTogether(t *testing.T) {
	a := model.New()
	editors, tt := layoutTester(a, 1200, 800)
	one := filepath.Join(t.TempDir(), "a.txt")
	two := filepath.Join(t.TempDir(), "b.txt")
	editors.Clipboard.History = clipboard.History{
		NextID: 3,
		Records: []clipboard.Record{
			{ID: "1", Kind: clipboard.KindFile, Paths: []string{one}},
			{ID: "2", Kind: clipboard.KindFile, Paths: []string{two}},
		},
	}
	if err := tt.Click("剪贴板"); err != nil {
		t.Fatal(err)
	}
	clickApart(t, tt, one)
	clickApart(t, tt, two)
	if err := tt.Click("复制"); err != nil {
		t.Fatal(err)
	}
	files, err := tt.ClipboardData().Files()
	if err != nil || len(files) != 2 || files[0] != one || files[1] != two || editors.Clipboard.minimized {
		t.Fatalf("files %v %v minimized %v", files, err, editors.Clipboard.minimized)
	}
}

func clickApart(t *testing.T, tt interface {
	Advance(time.Duration)
	Click(string) error
}, label string) {
	t.Helper()
	tt.Advance(time.Second)
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func doubleClick(t *testing.T, tt interface {
	Advance(time.Duration)
	Click(string) error
}, label string) {
	t.Helper()
	clickApart(t, tt, label)
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func recordIDs(recs []clipboard.Record) []string {
	ids := make([]string, len(recs))
	for i, rec := range recs {
		ids[i] = rec.ID
	}
	return ids
}
