package clipboard

import "testing"

func TestSeqIgnoresTheFirstObservation(t *testing.T) {
	var s Seq
	if s.Fresh(3, false) || s.Fresh(3, true) || s.Fresh(3, true) {
		t.Fatal("first observations looked new")
	}
	if !s.Fresh(4, true) {
		t.Fatal("a new sequence was stored before commit")
	}
	if !s.Fresh(4, true) {
		t.Fatal("a new sequence was stored before commit")
	}
	s.Commit(4)
	if s.Fresh(4, true) || !s.Fresh(5, true) {
		t.Fatal("commit did not stick")
	}
}
