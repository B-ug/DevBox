package clipboard

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestIngestKindPriorityAndSkips(t *testing.T) {
	var h History
	if h.Ingest(Capture{Concealed: true, Text: "secret", HasText: true}) || len(h.Records) != 0 {
		t.Fatal("concealed content was recorded")
	}
	if h.Ingest(Capture{HasText: true, Text: " \n\t"}) || len(h.Records) != 0 {
		t.Fatal("whitespace was recorded")
	}
	if h.Ingest(Capture{}) || len(h.Records) != 0 {
		t.Fatal("empty capture was recorded")
	}
	if !h.Ingest(Capture{Paths: []string{"", filepath.Join("a", "b")}, Text: "names", HasText: true, Image: []byte{1, 2}}) {
		t.Fatal("file capture was skipped")
	}
	if h.Records[0].Kind != KindFile || h.Records[0].Text != "" || len(h.Records[0].Paths) != 1 {
		t.Fatalf("file record %+v", h.Records[0])
	}
	if !h.Ingest(Capture{Image: []byte{9}, Text: "caption", HasText: true}) {
		t.Fatal("image capture was skipped")
	}
	if h.Records[0].Kind != KindImage || h.Records[0].Text != "" {
		t.Fatalf("image record %+v", h.Records[0])
	}
	if !h.Ingest(Capture{HasText: true, Text: "  hello"}) {
		t.Fatal("text capture was skipped")
	}
	if h.Records[0].Kind != KindText || h.Records[0].Text != "  hello" {
		t.Fatalf("text record %+v", h.Records[0])
	}
}

func TestIngestSizeLimitsDoNotTruncate(t *testing.T) {
	var h History
	bigText := strings.Repeat("a", MaxTextBytes+1)
	if h.Ingest(Capture{HasText: true, Text: bigText}) || len(h.Records) != 0 {
		t.Fatal("oversized text was recorded")
	}
	if !h.Ingest(Capture{HasText: true, Text: strings.Repeat("b", MaxTextBytes)}) {
		t.Fatal("text at the limit was skipped")
	}
	h = History{}
	image := make([]byte, MaxImageBytes+1)
	image[0] = 1
	if h.Ingest(Capture{Image: image, HasText: true, Text: "fallback"}) || len(h.Records) != 0 {
		t.Fatal("oversized image fell through to text")
	}
}

func TestIngestDuplicateRisesAndCaseDiffers(t *testing.T) {
	var h History
	h.Ingest(Capture{HasText: true, Text: "A"})
	h.Ingest(Capture{HasText: true, Text: "B"})
	if h.Ingest(Capture{HasText: true, Text: "B"}) {
		t.Fatal("top duplicate changed the history")
	}
	if !h.Ingest(Capture{HasText: true, Text: "A"}) {
		t.Fatal("older duplicate did not rise")
	}
	if h.Records[0].Text != "A" || h.Records[1].Text != "B" || h.Records[0].ID != "1" || len(h.Records) != 2 {
		t.Fatalf("raised %+v", h.Records)
	}
	if !h.Ingest(Capture{HasText: true, Text: "a"}) || len(h.Records) != 3 || h.Records[0].Text != "a" {
		t.Fatalf("case mismatch %+v", h.Records)
	}
}

func TestIngestFileOrderAndImageBytes(t *testing.T) {
	var h History
	one := filepath.Join("dir", "a")
	two := filepath.Join("dir", "b")
	h.Ingest(Capture{Paths: []string{one, two}})
	if !h.Ingest(Capture{Paths: []string{two, one}}) || len(h.Records) != 2 {
		t.Fatalf("reordered paths %+v", h.Records)
	}
	h.Ingest(Capture{Image: []byte{1, 2, 3}})
	if h.Ingest(Capture{Image: []byte{1, 2, 3}}) {
		t.Fatal("same image changed the history")
	}
	if !h.Ingest(Capture{Image: []byte{1, 2, 4}}) || h.Records[0].Kind != KindImage {
		t.Fatal("different image was not recorded")
	}
}

func TestIngestDropsOldestPastCap(t *testing.T) {
	var h History
	for i := range MaxRecords {
		if !h.Ingest(Capture{HasText: true, Text: itoa(i)}) {
			t.Fatalf("record %d", i)
		}
	}
	if len(h.Records) != MaxRecords || h.Records[0].Text != itoa(MaxRecords-1) || h.Records[len(h.Records)-1].Text != "0" {
		t.Fatalf("full head %s tail %s len %d", h.Records[0].Text, h.Records[len(h.Records)-1].Text, len(h.Records))
	}
	if !h.Ingest(Capture{HasText: true, Text: "new"}) || len(h.Records) != MaxRecords || h.Records[0].Text != "new" || h.Records[len(h.Records)-1].Text != "1" {
		t.Fatalf("overflow head %s tail %s", h.Records[0].Text, h.Records[len(h.Records)-1].Text)
	}
	if h.Ingest(Capture{HasText: true, Text: "1"}) == false && h.Records[len(h.Records)-1].Text == "1" {
		t.Fatal("rising duplicate was treated as a new record that drops the tail")
	}
	if h.Records[0].Text != "1" || len(h.Records) != MaxRecords || h.Records[len(h.Records)-1].Text != "2" {
		t.Fatalf("after rise head %s tail %s len %d", h.Records[0].Text, h.Records[len(h.Records)-1].Text, len(h.Records))
	}
}

func TestVisibleSearch(t *testing.T) {
	path := filepath.Join("Users", "le", "report.pdf")
	h := History{Records: []Record{
		{ID: "1", Kind: KindText, Text: "Foo"},
		{ID: "2", Kind: KindImage, Image: []byte{1}},
		{ID: "3", Kind: KindFile, Paths: []string{path}},
	}}
	if got := h.Visible(""); len(got) != 3 {
		t.Fatalf("empty query %d", len(got))
	}
	if got := h.Visible("foo"); len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("text search %+v", got)
	}
	if got := h.Visible("report"); len(got) != 1 || got[0].ID != "3" {
		t.Fatalf("file search %+v", got)
	}
	cross := "le" + string(filepath.Separator) + "report"
	if got := h.Visible(cross); len(got) != 0 {
		t.Fatalf("cross-segment search %+v", got)
	}
	if got := h.Visible("image"); len(got) != 0 {
		t.Fatalf("image matched %+v", got)
	}
}

func TestDeleteClearAndRaise(t *testing.T) {
	var h History
	h.Ingest(Capture{HasText: true, Text: "A"})
	h.Ingest(Capture{HasText: true, Text: "B"})
	if !h.Delete("2") || len(h.Records) != 1 || h.Records[0].Text != "A" {
		t.Fatalf("delete %+v", h.Records)
	}
	if h.Delete("2") {
		t.Fatal("second delete")
	}
	if !h.Raise("1") && h.Records[0].Text == "A" {
		// already on top
	}
	h.Ingest(Capture{HasText: true, Text: "C"})
	if !h.Raise("1") || h.Records[0].ID != "1" || h.Records[1].Text != "C" {
		t.Fatalf("raise %+v", h.Records)
	}
	if !h.Clear() || len(h.Records) != 0 || h.Clear() {
		t.Fatal("clear")
	}
}

func TestCombineTextFilesAndRejectsMixed(t *testing.T) {
	one := filepath.Join("dir", "a")
	two := filepath.Join("dir", "b")
	three := filepath.Join("dir", "c")
	text, err := Combine([]Record{
		{Kind: KindText, Text: "beta"},
		{Kind: KindText, Text: "alpha"},
	})
	if err != nil || text.Kind != KindText || text.Text != "beta\nalpha" {
		t.Fatalf("text %+v %v", text, err)
	}
	files, err := Combine([]Record{
		{Kind: KindFile, Paths: []string{one, two}},
		{Kind: KindFile, Paths: []string{three}},
	})
	if err != nil || files.Kind != KindFile || len(files.Paths) != 3 || files.Paths[0] != one || files.Paths[1] != two || files.Paths[2] != three {
		t.Fatalf("files %+v %v", files, err)
	}
	image, err := Combine([]Record{{ID: "1", Kind: KindImage, Image: []byte{1}}})
	if err != nil || image.ID != "1" || len(image.Image) != 1 {
		t.Fatalf("image %+v %v", image, err)
	}
	for _, recs := range [][]Record{
		nil,
		{{Kind: KindImage, Image: []byte{1}}, {Kind: KindImage, Image: []byte{2}}},
		{{Kind: KindText, Text: "a"}, {Kind: KindImage, Image: []byte{1}}},
		{{Kind: KindText, Text: "a"}, {Kind: KindFile, Paths: []string{one}}},
		{{Kind: "other"}},
	} {
		if _, err := Combine(recs); !errors.Is(err, ErrCombine) {
			t.Fatalf("combine %+v err %v", recs, err)
		}
	}
}
