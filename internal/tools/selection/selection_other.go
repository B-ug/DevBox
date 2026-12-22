//go:build !windows

package selection

import "errors"

type desktop struct{}

func (desktop) modifiersHeld() bool { return false }

func (desktop) sendCopy() error { return errors.New("自动复制只支持 Windows") }

func (desktop) sequence() uint32 { return 0 }
