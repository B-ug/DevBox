// Package clipboard is the clipboard history: one record per captured
// change, newest first, without the window or the operating system.
package clipboard

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"unicode"
)

// ErrCombine is returned when records cannot be written as one clipboard value.
var ErrCombine = errors.New("clipboard: cannot combine records")

const (
	// MaxRecords is how many records a history keeps. A new record past
	// this drops the oldest, which is the last.
	MaxRecords = 200
	// MaxTextBytes is the largest plain text a record keeps. Larger text
	// is skipped whole.
	MaxTextBytes = 8 << 20
	// MaxImageBytes is the largest image a record keeps. A larger image
	// skips that capture whole.
	MaxImageBytes = 32 << 20
)

// Kind is the one representation a record keeps.
type Kind string

const (
	KindText  Kind = "text"
	KindImage Kind = "image"
	KindFile  Kind = "file"
)

// Record is one captured clipboard change.
type Record struct {
	ID    string   `json:"id"`
	Kind  Kind     `json:"kind"`
	Text  string   `json:"text,omitempty"`
	Image []byte   `json:"image,omitempty"`
	Paths []string `json:"paths,omitempty"`
}

// Capture is one reading of the system clipboard, already reduced to the
// representations history understands.
type Capture struct {
	Concealed bool
	Paths     []string
	Image     []byte
	Text      string
	HasText   bool
}

// History is the timeline of records, newest first.
type History struct {
	NextID  int      `json:"nextID"`
	Records []Record `json:"records"`
}

// Ingest folds a capture into the history. A repeated kind and content
// raises the existing record. It reports whether the timeline changed.
func (h *History) Ingest(c Capture) bool {
	if h == nil || c.Concealed {
		return false
	}
	if paths := nonempty(c.Paths); len(paths) > 0 {
		return h.put(Record{Kind: KindFile, Paths: paths})
	}
	if len(c.Image) > 0 {
		if len(c.Image) > MaxImageBytes {
			return false
		}
		return h.put(Record{Kind: KindImage, Image: append([]byte(nil), c.Image...)})
	}
	if !c.HasText || len(c.Text) > MaxTextBytes || whitespace(c.Text) {
		return false
	}
	return h.put(Record{Kind: KindText, Text: c.Text})
}

func (h *History) put(rec Record) bool {
	for i, old := range h.Records {
		if !same(old, rec) {
			continue
		}
		if i == 0 {
			return false
		}
		h.raise(i)
		return true
	}
	h.NextID++
	rec.ID = itoa(h.NextID)
	h.Records = append([]Record{rec}, h.Records...)
	if len(h.Records) > MaxRecords {
		h.Records = h.Records[:MaxRecords]
	}
	return true
}

// Raise moves the record to the front. It reports whether the order changed.
func (h *History) Raise(id string) bool {
	if h == nil {
		return false
	}
	for i := range h.Records {
		if h.Records[i].ID != id {
			continue
		}
		if i == 0 {
			return false
		}
		h.raise(i)
		return true
	}
	return false
}

func (h *History) raise(i int) {
	rec := h.Records[i]
	next := make([]Record, 0, len(h.Records))
	next = append(next, rec)
	next = append(next, h.Records[:i]...)
	next = append(next, h.Records[i+1:]...)
	h.Records = next
}

// Delete removes the record. It reports whether one was removed.
func (h *History) Delete(id string) bool {
	if h == nil {
		return false
	}
	for i := range h.Records {
		if h.Records[i].ID != id {
			continue
		}
		h.Records = append(h.Records[:i], h.Records[i+1:]...)
		return true
	}
	return false
}

// Clear removes every record. It reports whether any were removed.
func (h *History) Clear() bool {
	if h == nil || len(h.Records) == 0 {
		return false
	}
	h.Records = nil
	return true
}

// Combine merges records, in the order given, into one clipboard value.
// One record is returned as that kind. Text joins with newlines. File
// paths append in order. More than one image, or mixed kinds, cannot.
func Combine(recs []Record) (Record, error) {
	if len(recs) == 0 {
		return Record{}, ErrCombine
	}
	kind := recs[0].Kind
	for _, rec := range recs[1:] {
		if rec.Kind != kind {
			return Record{}, ErrCombine
		}
	}
	switch kind {
	case KindText:
		parts := make([]string, len(recs))
		for i, rec := range recs {
			parts[i] = rec.Text
		}
		return Record{Kind: KindText, Text: strings.Join(parts, "\n")}, nil
	case KindFile:
		var paths []string
		for _, rec := range recs {
			paths = append(paths, rec.Paths...)
		}
		return Record{Kind: KindFile, Paths: paths}, nil
	case KindImage:
		if len(recs) > 1 {
			return Record{}, ErrCombine
		}
		return recs[0], nil
	default:
		return Record{}, ErrCombine
	}
}

// ByID returns the record.
func (h History) ByID(id string) (Record, bool) {
	for _, rec := range h.Records {
		if rec.ID == id {
			return rec, true
		}
	}
	return Record{}, false
}

// Visible returns records the search shows, in history order. An empty
// query shows every record. A query hides images and matches text or a
// path segment, without regard to case.
func (h History) Visible(query string) []Record {
	if query == "" {
		out := make([]Record, len(h.Records))
		copy(out, h.Records)
		return out
	}
	q := strings.ToLower(query)
	var out []Record
	for _, rec := range h.Records {
		if rec.Kind == KindImage {
			continue
		}
		if matches(rec, q) {
			out = append(out, rec)
		}
	}
	return out
}

// Clone returns a history that does not share record buffers.
func (h History) Clone() History {
	out := h
	if len(h.Records) == 0 {
		out.Records = nil
		return out
	}
	out.Records = make([]Record, len(h.Records))
	for i, rec := range h.Records {
		out.Records[i] = rec
		if rec.Image != nil {
			out.Records[i].Image = append([]byte(nil), rec.Image...)
		}
		if rec.Paths != nil {
			out.Records[i].Paths = append([]string(nil), rec.Paths...)
		}
	}
	return out
}

func matches(rec Record, qLower string) bool {
	switch rec.Kind {
	case KindText:
		return strings.Contains(strings.ToLower(rec.Text), qLower)
	case KindFile:
		for _, path := range rec.Paths {
			if segmentHas(path, qLower) {
				return true
			}
		}
	}
	return false
}

func segmentHas(path, qLower string) bool {
	rest := path
	for range 64 {
		dir, file := filepath.Split(rest)
		if file != "" && strings.Contains(strings.ToLower(file), qLower) {
			return true
		}
		next := strings.TrimRight(dir, string(filepath.Separator))
		if next == "" || next == rest {
			base := strings.TrimRight(rest, string(filepath.Separator))
			return base != "" && base != file && strings.Contains(strings.ToLower(base), qLower)
		}
		rest = next
	}
	return false
}

func same(a, b Record) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case KindText:
		return a.Text == b.Text
	case KindImage:
		return bytes.Equal(a.Image, b.Image)
	case KindFile:
		if len(a.Paths) != len(b.Paths) {
			return false
		}
		for i := range a.Paths {
			if a.Paths[i] != b.Paths[i] {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func nonempty(paths []string) []string {
	var out []string
	for _, path := range paths {
		if path != "" {
			out = append(out, path)
		}
	}
	return out
}

func whitespace(s string) bool {
	if s == "" {
		return true
	}
	for _, r := range s {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
