package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"testing"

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
	if !tt.HasText("alpha") || !tt.HasText("beta") || tt.HasText("还没有记录") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if err := tt.Click("alpha"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "alpha" || editors.Clipboard.History.Records[0].Text != "alpha" {
		t.Fatalf("clipboard %q history %+v", tt.Clipboard(), editors.Clipboard.History.Records)
	}
	if a.Status != "已写回" {
		t.Fatalf("status %s", a.Status)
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
	if editors.Clipboard.Query != "" || !tt.HasText("beta") || !tt.HasText("alpha") {
		t.Fatalf("query %q texts %q", editors.Clipboard.Query, tt.Texts())
	}

	if err := tt.Click("删除"); err != nil {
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
	if err := tt.Click(path); err != nil {
		t.Fatal(err)
	}
	files, err := tt.ClipboardData().Files()
	if err != nil || len(files) != 1 || files[0] != path {
		t.Fatalf("files %v %v", files, err)
	}
	if err := tt.Click("图像"); err != nil {
		t.Fatal(err)
	}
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
	tt.ClickAt(label.X+label.W+20, label.Y+label.H/2)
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
