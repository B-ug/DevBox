package clipboard

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestStoreRoundTripAndLockedFile(t *testing.T) {
	dir := t.TempDir()
	codec := Codec{
		Protect: func(b []byte) ([]byte, error) { return append([]byte("v1:"), b...), nil },
		Open: func(b []byte) ([]byte, error) {
			rest, ok := bytes.CutPrefix(b, []byte("v1:"))
			if !ok {
				return nil, ErrLocked
			}
			return rest, nil
		},
	}
	if _, err := LoadWith(filepath.Join(dir, "missing"), codec); err != nil {
		t.Fatal(err)
	}
	h := History{}
	h.Ingest(Capture{HasText: true, Text: "hello"})
	h.Ingest(Capture{Image: []byte{1, 2, 3}})
	if err := SaveWith(dir, h, codec); err != nil {
		t.Fatal(err)
	}
	got, err := LoadWith(dir, codec)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Records) != 2 || got.Records[0].Kind != KindImage || string(got.Records[0].Image) != "\x01\x02\x03" || got.Records[1].Text != "hello" {
		t.Fatalf("loaded %+v", got.Records)
	}
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte("nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWith(dir, codec); err != ErrLocked {
		t.Fatalf("locked err %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, fileName)); err != nil || string(b) != "nope" {
		t.Fatalf("file changed %q %v", b, err)
	}
	if err := SaveWith("", h, codec); err != nil {
		t.Fatal(err)
	}
}
