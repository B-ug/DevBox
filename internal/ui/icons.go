package ui

import (
	"embed"
	"path"
	"strings"

	"devbox/internal/model"

	myui "github.com/egoist/mygo/ui"
)

// The icons are Lucide (https://lucide.dev), from lucide-static 0.469.0,
// ISC licensed. Only the files this program draws are kept; the license
// beside them ships in the program too.
//
//go:embed icons/lucide/*.svg
var lucideFiles embed.FS

var lucideIcons = loadLucideIcons()

func loadLucideIcons() map[string]*myui.SVG {
	entries, err := lucideFiles.ReadDir("icons/lucide")
	if err != nil {
		panic(err) // the files are part of the program
	}
	out := make(map[string]*myui.SVG, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".svg") {
			continue
		}
		data, err := lucideFiles.ReadFile(path.Join("icons/lucide", name))
		if err != nil {
			panic(err)
		}
		out[strings.TrimSuffix(name, ".svg")] = myui.MustParseSVG(data)
	}
	return out
}

// lucide is the parsed icon named name. A missing file is a program error.
func lucide(name string) *myui.SVG {
	icon, ok := lucideIcons[name]
	if !ok {
		panic("missing lucide icon " + name)
	}
	return icon
}

func toolIcon(id string) *myui.SVG {
	switch id {
	case model.ToolJSON:
		return lucide("braces")
	case model.ToolBase64:
		return lucide("binary")
	case model.ToolTimestamp:
		return lucide("clock")
	case model.ToolPDF:
		return lucide("file-text")
	case model.ToolTranslate:
		return lucide("languages")
	case model.ToolTunnel:
		return lucide("globe")
	case model.ToolGold:
		return lucide("coins")
	case model.ToolClipboard:
		return lucide("clipboard")
	case model.ToolWeather:
		return lucide("cloud-sun")
	case model.NavSettings:
		return lucide("settings")
	case model.NavAbout:
		return lucide("info")
	default:
		return lucide("app-window")
	}
}
