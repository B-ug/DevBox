package clipboard

// Seq remembers the last clipboard sequence it accepted, so the first
// observation is not treated as a new copy.
type Seq struct {
	have bool
	n    uint32
}

// Fresh reports a sequence that differs from the one last committed.
// The first observation is recorded and is not fresh.
func (s *Seq) Fresh(n uint32, ok bool) bool {
	if s == nil || !ok {
		return false
	}
	if !s.have {
		s.have = true
		s.n = n
		return false
	}
	return n != s.n
}

// Commit remembers a sequence after its capture was read.
func (s *Seq) Commit(n uint32) {
	if s == nil {
		return
	}
	s.have = true
	s.n = n
}
