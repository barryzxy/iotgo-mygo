package navigation

import (
	"path"
	"strings"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// FileNav 是按类型带图标的文件夹树。
func FileNav(label string, list []Node, chosen *string, open map[string]bool) ui.Element {
	return tree("FileNav", label, list, chosen, open, fileIcon, sound.Select)
}

// fileIcon 按文件夹或扩展名选图标。
func fileIcon(n Node, open bool) string {
	switch {
	case n.Children != nil && open:
		return "folder-open"
	case n.Children != nil:
		return "folder"
	}
	switch strings.ToLower(path.Ext(n.Label)) {
	case ".go", ".js", ".ts", ".py", ".rs", ".c", ".css", ".html", ".json":
		return "file-code"
	case ".md", ".txt":
		return "file-text"
	case ".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp":
		return "file-image"
	}
	return "file"
}
