//go:build windows

package ui

import (
	"context"
	"errors"
	"time"

	"devbox/internal/tools/clipboard"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"golang.org/x/sys/windows"
)

const concealedFormat = transfer.Format("ExcludeClipboardContentFromMonitorProcessing")

var procClipboardSequence = windows.NewLazySystemDLL("user32.dll").NewProc("GetClipboardSequenceNumber")

func startWatch(ctx context.Context, win *mygo.Window, st *ClipboardState) {
	go func() {
		var seen clipboard.Seq
		tick := time.NewTicker(500 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				n, ok := clipboardSequence()
				if !seen.Fresh(n, ok) {
					continue
				}
				epoch := st.epochNow()
				shot, err := readCapture()
				if err != nil || st.epochNow() != epoch {
					continue
				}
				seen.Commit(n)
				st.noteCapture(win, shot)
			}
		}
	}()
}

func clipboardSequence() (uint32, bool) {
	if err := procClipboardSequence.Find(); err != nil {
		return 0, false
	}
	r, _, _ := procClipboardSequence.Call()
	return uint32(r), true
}

func readCapture() (clipboard.Capture, error) {
	formats := mygo.Clipboard.Formats()
	for _, format := range formats {
		if format == concealedFormat {
			return clipboard.Capture{Concealed: true}, nil
		}
	}
	files, err := mygo.Clipboard.ReadFiles()
	if err != nil && !errors.Is(err, transfer.ErrFormat) {
		return clipboard.Capture{}, err
	}
	if len(files) > 0 {
		return clipboard.Capture{Paths: files}, nil
	}
	for _, format := range formats {
		if format != transfer.PNG {
			continue
		}
		image := mygo.Clipboard.ReadImage()
		if len(image) == 0 {
			return clipboard.Capture{}, nil
		}
		return clipboard.Capture{Image: image}, nil
	}
	for _, format := range formats {
		if format == transfer.Text {
			return clipboard.Capture{HasText: true, Text: mygo.Clipboard.ReadText()}, nil
		}
	}
	return clipboard.Capture{}, nil
}
