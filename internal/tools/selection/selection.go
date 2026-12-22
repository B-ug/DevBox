// Package selection copies what is selected in the program in front.
package selection

import (
	"errors"
	"time"
)

const (
	poll = 10 * time.Millisecond
	// releaseWait is how long the shortcut's modifiers may stay down.
	releaseWait = time.Second
	// copyWait is how long the program in front has to fill the clipboard.
	copyWait = 500 * time.Millisecond
	// settle lets that program finish writing and close the clipboard.
	settle = 30 * time.Millisecond
)

var (
	errHeld    = errors.New("快捷键没有松开")
	errNothing = errors.New("没有复制到内容")
)

// system is the keyboard and clipboard of the desktop.
type system interface {
	modifiersHeld() bool
	sendCopy() error
	// sequence changes whenever the clipboard is written.
	sequence() uint32
}

// Copy asks the program in front to copy its selection, and returns nil once
// the clipboard holds it. It blocks, so keep it off the UI thread.
func Copy() error {
	return copyWith(desktop{}, time.Sleep)
}

func copyWith(s system, sleep func(time.Duration)) error {
	// A modifier still down from the shortcut would turn Ctrl+Insert into
	// another combination.
	for waited := time.Duration(0); s.modifiersHeld(); waited += poll {
		if waited >= releaseWait {
			return errHeld
		}
		sleep(poll)
	}
	before := s.sequence()
	if err := s.sendCopy(); err != nil {
		return err
	}
	for waited := time.Duration(0); s.sequence() == before; waited += poll {
		if waited >= copyWait {
			return errNothing
		}
		sleep(poll)
	}
	sleep(settle)
	return nil
}
