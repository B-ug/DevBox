package selection

import (
	"errors"
	"testing"
	"time"
)

// fakeSystem holds the modifiers for held polls and writes the clipboard only
// when the copy finds them released and something is selected.
type fakeSystem struct {
	held     int
	selected bool
	sends    int
	writes   uint32
}

func (s *fakeSystem) modifiersHeld() bool {
	if s.held == 0 {
		return false
	}
	s.held--
	return true
}

func (s *fakeSystem) sendCopy() error {
	s.sends++
	if s.selected && s.held == 0 {
		s.writes++
	}
	return nil
}

func (s *fakeSystem) sequence() uint32 { return s.writes }

func TestCopy(t *testing.T) {
	for _, test := range []struct {
		name   string
		system fakeSystem
		err    error
		sends  int
	}{
		{"selected", fakeSystem{selected: true}, nil, 1},
		{"waits for the shortcut to be released", fakeSystem{held: 5, selected: true}, nil, 1},
		{"nothing selected", fakeSystem{}, errNothing, 1},
		{"never released", fakeSystem{held: 1000, selected: true}, errHeld, 0},
	} {
		s := test.system
		if err := copyWith(&s, func(time.Duration) {}); !errors.Is(err, test.err) || s.sends != test.sends {
			t.Fatalf("%s: err %v sends %d", test.name, err, s.sends)
		}
	}
}
