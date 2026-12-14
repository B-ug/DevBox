//go:build !windows

package ui

import (
	"context"

	"github.com/egoist/mygo"
)

func startWatch(context.Context, *mygo.Window, *ClipboardState) {}
