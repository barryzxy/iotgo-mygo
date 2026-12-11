package notes

import (
	"slices"
	"strings"
)

// FolderPath 是一个文件夹的斜杠路径（"服务器/机房"）。ok 为 false 表示它不存在，
// 或者父链成环——这两种都当「没有路径」处理，而不是拿半截路径去拼文件名。
func FolderPath(l Library, id string) (string, bool) {
	if id == "" {
		return "", true
	}
	var parts []string
	seen := map[string]bool{}
	for cur := id; cur != ""; {
		if seen[cur] {
			return "", false
		}
		seen[cur] = true
		f, ok := l.FolderByID(cur)
		if !ok {
			return "", false
		}
		name := f.Name
		if name == "" {
			name = UntitledLabel
		}
		parts = append(parts, name)
		cur = f.Parent
	}
	slices.Reverse(parts)
	return strings.Join(parts, "/"), true
}

// FolderWithin 判断 id 是不是 ancestor 的子孙（含自身）。空 ancestor 是根，任何
// 文件夹都在根之下。带防环，理由与 FolderPath 同。
func FolderWithin(l Library, id, ancestor string) bool {
	if id == "" || ancestor == "" {
		return id != ""
	}
	if id == ancestor {
		return true
	}
	seen := map[string]bool{}
	for cur := id; cur != ""; {
		if cur == ancestor {
			return true
		}
		if seen[cur] {
			return false
		}
		seen[cur] = true
		f, ok := l.FolderByID(cur)
		if !ok {
			return false
		}
		cur = f.Parent
	}
	return false
}

// SameFolder 是「留在原来那一层」的记号。为什么不用空串：空串有它自己的意思（根），
// 拿它当「原地不动」就没法把一篇笔记从文件夹里提回根上——而拖到列表顶部那个空白处
// 正是人最常用的那一下。
const SameFolder = "\x00same"
