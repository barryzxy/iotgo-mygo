package notes

import (
	"slices"
	"time"
)

// MoveNote 把一篇挪进 folder 那一层（SameFolder 是留在原层），落在 beforeID 那一条
// 之前（beforeID 为空就是该层末尾）。filtered 为真（屏幕上只剩命中那几行）时直接
// 拒绝：那时看见的相邻关系是筛出来的，按它写回的 Order 会把没显示的那几篇排到不知道
// 哪儿去。motty 同样拒，而且不报错——重排在筛选态里不是坏了，是不成立。
//
// 序号算法照 motty 的插入排序：目标序号取 before 的那一个，层内所有 >= 它的全体 +1，
// 插到末尾则取层内最大 +1。为什么要动别人：号段一旦复用，两次插入就会撞出同一个
// Order，排序得靠标题兜底，人的落点当场就变了。
func MoveNote(l Library, id, folder, beforeID string, filtered bool) (Library, bool) {
	if filtered || id == "" || id == beforeID {
		return l, false
	}
	out := l.Clone()
	at := slices.IndexFunc(out.Notes, func(n Note) bool { return n.ID == id })
	if at < 0 {
		return l, false
	}
	moved := out.Notes[at]
	target := moved.Folder
	if folder != SameFolder {
		target = folder
		if target != "" {
			if _, ok := out.FolderByID(target); !ok {
				return l, false
			}
		}
	}
	place := -1
	if beforeID != "" {
		// 落点要跟要去的那一层对得上：屏幕上拖向的是看见的那一行，可看见的行与目标层
		// 不一致只有一个解释——那是另一个窗口刚动过的现场，硬排会把两边都排乱。
		b, ok := out.NoteByID(beforeID)
		if !ok || b.ID == id || b.Folder != target {
			return l, false
		}
		place = b.Order
	}
	if place < 0 {
		moved.Folder = target
		moved.Order = nextOrder(out.Notes, noteFolder, noteOrder, target)
		out.Notes[at] = moved
		return out, true
	}
	for i := range out.Notes {
		if out.Notes[i].Folder != target || out.Notes[i].ID == id {
			continue
		}
		if out.Notes[i].Order >= place {
			out.Notes[i].Order++
		}
	}
	moved.Folder = target
	moved.Order = place
	out.Notes[at] = moved
	return out, true
}

// MoveFolder 是同一个插入排序给文件夹那一层走一遍。规则与 MoveNote 一致，只多一条：
// 不能把自己塞进自己的子孙里，也不能塞到自己身上——那两刀一下整棵树就没有根了，
// 而后果不是报错，是每一个列目录的地方都转不完。
func MoveFolder(l Library, id, parent, beforeID string, filtered bool) (Library, bool) {
	if filtered || id == "" || id == beforeID {
		return l, false
	}
	out := l.Clone()
	at := slices.IndexFunc(out.Folders, func(f Folder) bool { return f.ID == id })
	if at < 0 {
		return l, false
	}
	moved := out.Folders[at]
	target := moved.Parent
	if parent != SameFolder {
		target = parent
		if target != "" {
			if _, ok := out.FolderByID(target); !ok {
				return l, false
			}
		}
	}
	if target == id || slices.Contains(DescendantFolders(out, id), target) {
		return l, false
	}
	place := -1
	if beforeID != "" {
		b, ok := out.FolderByID(beforeID)
		if !ok || b.ID == id || b.Parent != target {
			return l, false
		}
		place = b.Order
	}
	moved.Parent = target
	if place < 0 {
		moved.Order = nextOrder(out.Folders, folderParent, folderOrder, target)
		out.Folders[at] = moved
		return out, true
	}
	for i := range out.Folders {
		if out.Folders[i].Parent != target || out.Folders[i].ID == id {
			continue
		}
		if out.Folders[i].Order >= place {
			out.Folders[i].Order++
		}
	}
	moved.Order = place
	out.Folders[at] = moved
	return out, true
}

// DescendantFolders 是一个文件夹的全部子孙 ID（不含自身），带防环。
func DescendantFolders(l Library, id string) []string {
	var out []string
	seen := map[string]bool{id: true}
	var walk func(parent string)
	walk = func(parent string) {
		for _, f := range l.Folders {
			if f.Parent != parent || seen[f.ID] {
				continue
			}
			seen[f.ID] = true
			out = append(out, f.ID)
			walk(f.ID)
		}
	}
	walk(id)
	return out
}

// RemoveFolder 删掉一个文件夹，两档照 motty：
//   - cascade 为 false 只摘这一层，子文件夹与笔记上移到它的父那里；
//   - cascade 为 true 连整棵一起摘，里面的笔记也跟着没。
//
// 两档都不动磁盘上的文件（n4 那条：断引用而不是删人家的东西），也都不重排上层的
// 序号——留空洞无害，重排才会跟别人的插入撞车。
func RemoveFolder(l Library, id string, cascade bool, now time.Time) Library {
	if id == "" {
		return l
	}
	out := l.Clone()
	f, ok := out.FolderByID(id)
	if !ok {
		return l
	}
	drop := map[string]bool{id: true}
	if cascade {
		for _, descendant := range DescendantFolders(out, id) {
			drop[descendant] = true
		}
	}
	kept := make([]Folder, 0, len(out.Folders))
	for _, one := range out.Folders {
		if drop[one.ID] {
			continue
		}
		if !cascade && one.Parent == id {
			one.Parent = f.Parent
		}
		kept = append(kept, one)
	}
	out.Folders = kept
	notes := make([]Note, 0, len(out.Notes))
	for _, one := range out.Notes {
		if drop[one.Folder] {
			if cascade {
				continue
			}
			one.Folder = f.Parent
			one.Updated = stamp(now)
		}
		notes = append(notes, one)
	}
	out.Notes = notes
	return out
}

// RenameNote 改标题。空标题允许：那一格让人自己填，屏幕上的占位由 Flatten 负责
// （UntitledLabel），库里不留一个假名字。
func RenameNote(l Library, id, title string, now time.Time) Library {
	out := l.Clone()
	for i := range out.Notes {
		if out.Notes[i].ID == id && out.Notes[i].Title != title {
			out.Notes[i].Title = title
			out.Notes[i].Updated = stamp(now)
		}
	}
	return out
}

// TouchUpdated 只在别处已经写完正文、补一句「这篇动过」的时刻用：把 Updated 推到
// 给定的串。单独开这一个函数，是因为 SetBody 会重发版本号，而有些改动（改标签、改
// 挂接）不该冒充一次新的正文版本。
func TouchUpdated(l Library, id string, now time.Time) Library {
	out := l.Clone()
	for i := range out.Notes {
		if out.Notes[i].ID == id {
			out.Notes[i].Updated = stamp(now)
		}
	}
	return out
}
