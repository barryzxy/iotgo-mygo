package notes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

// Decode 读一条 JSON。坏数据在这里就报出去，绝不当「空库」吞掉：一个人有 200 篇
// 笔记的时候，把库里那条读坏了再说一句「先建一篇新的吧」，比崩溃更难解释。
func Decode(raw []byte) (Library, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return Library{}, fmt.Errorf("notes: empty library record")
	}
	var lib Library
	if err := json.Unmarshal(raw, &lib); err != nil {
		return Library{}, fmt.Errorf("notes: bad library record: %w", err)
	}
	// 规范化一遍：库里读回来的标签可能是旧版写的、顺序乱或有重复，而 UI 拿 Index
	// 对行号，两边的规范形不一致就会点一行改一篇。
	for i := range lib.Notes {
		lib.Notes[i].Tags = NormalizeTags(lib.Notes[i].Tags)
	}
	return lib, nil
}

// Merge 把 ours 相对 base 的改动并到 theirs 上。
//
// 规则只有四条，而且故意偏袒「我们这一侧的操作」：
//   - 我们没动过的一条，取 theirs（别人改的那几篇因此一句都丢不了）；
//   - 我们改过或新增的一条，取 ours，哪怕 theirs 上也有一个同 ID 的改动——最后一笔为准；
//   - 我们删掉的一条，不捞回来，哪怕它还在 theirs 上；
//   - 只有 theirs 有的（别人新增的），原样收下。
//
// 不做逐字段三方合并，也不因两边都改过同一 ID 就报错：笔记是整篇整篇写的，把标题
// 与正文拆成两路合并只会造出一篇谁都没写过的东西。
func Merge(base, ours, theirs Library) Library {
	out := Library{Version: Version}
	out.Notes = mergeNotes(base.Notes, ours.Notes, theirs.Notes)
	out.Folders = mergeFolders(base.Folders, ours.Folders, theirs.Folders)
	return out
}

func mergeNotes(base, ours, theirs []Note) []Note {
	byBase := indexNotes(base)
	byOurs := indexNotes(ours)
	byTheirs := indexNotes(theirs)
	out := make([]Note, 0, len(ours)+len(theirs))
	for _, n := range ours {
		b, hadBase := byBase[n.ID]
		t, hasTheirs := byTheirs[n.ID]
		switch {
		case !hadBase && hasTheirs:
			// 两边都新增了同一个 ID。随机号撞上的概率小到可以当没有，但撞上时保住
			// 库里那一份而不是覆盖它：那一篇已经被人看见了。
			out = append(out, t)
		case hadBase && !hasTheirs:
			// 别人删了它：我们没跟着改就一起没了；改过就当我们这一笔是「恢复并改写」。
			if !sameNote(b, n) {
				out = append(out, n)
			}
		case hadBase && sameNote(b, n):
			// 我们没动过：用别人的。这一条是整份合并的全部意义所在。
			if hasTheirs {
				out = append(out, t)
			}
		default:
			out = append(out, n)
		}
	}
	for _, t := range theirs {
		if _, ok := byOurs[t.ID]; ok {
			continue
		}
		if _, ok := byBase[t.ID]; ok {
			continue // 我们把它删了
		}
		out = append(out, t)
	}
	return out
}

func mergeFolders(base, ours, theirs []Folder) []Folder {
	byBase := indexFolders(base)
	byOurs := indexFolders(ours)
	byTheirs := indexFolders(theirs)
	out := make([]Folder, 0, len(ours)+len(theirs))
	for _, f := range ours {
		b, hadBase := byBase[f.ID]
		t, hasTheirs := byTheirs[f.ID]
		switch {
		case !hadBase && hasTheirs:
			out = append(out, t)
		case hadBase && !hasTheirs:
			if !sameFolder(b, f) {
				out = append(out, f)
			}
		case hadBase && sameFolder(b, f):
			if hasTheirs {
				out = append(out, t)
			}
		default:
			out = append(out, f)
		}
	}
	for _, t := range theirs {
		if _, ok := byOurs[t.ID]; ok {
			continue
		}
		if _, ok := byBase[t.ID]; ok {
			continue
		}
		out = append(out, t)
	}
	return out
}

func indexNotes(items []Note) map[string]Note {
	out := make(map[string]Note, len(items))
	for _, one := range items {
		out[one.ID] = one
	}
	return out
}

func indexFolders(items []Folder) map[string]Folder {
	out := make(map[string]Folder, len(items))
	for _, one := range items {
		out[one.ID] = one
	}
	return out
}

// sameNote 比较两条记录里「人写过、看得见」的那一半（正文与版本号都算）。为什么不比
// Updated：那个串在「改了又改回来」时也会变，而内容没变的一次不该被当成冲突。
//
// 也不比 External 与 Baseline：那两格是磁盘侧的记账，不是人的意图。比了就会把「手上这份
// 还没落过盘」（新建的一篇、或一个没接住 Save 返回值的调用方）说成「我们改过它」，于是
// 本进程拿旧正文盖掉另一个窗口刚写的正文——而它一个字都没改过。
func sameNote(a, b Note) bool {
	return a.Revision == b.Revision && a.Title == b.Title && a.Body == b.Body &&
		a.Folder == b.Folder && a.Pinned == b.Pinned && a.Order == b.Order &&
		a.Created == b.Created && a.Updated == b.Updated &&
		bytesJoin(a.Tags) == bytesJoin(b.Tags)
}

func sameFolder(a, b Folder) bool {
	return a.Name == b.Name && a.Parent == b.Parent && a.Order == b.Order
}

// bytesJoin 是标签组的可比较键。逗号在标签里已经不合法（ValidPlainTag），拿它当
// 分隔符不会与内容撞车，因此不需要转义这一层。
func bytesJoin(tags []string) string {
	var b []byte
	for _, one := range tags {
		b = append(b, one...)
		b = append(b, ',')
	}
	return string(b)
}

// MigrateGlobalNote 把 global_note 那一条原文变成第一篇笔记。跑过的凭据是
// Library.Version：非 0 就一个字都不动，所以「先跑迁移再落库」与「先落库再跑」
// 两种顺序里只有一种会真的写。
//
// 这里绝不把 Version 钉上：钉了就等于宣布「迁完了」，而紧跟在后头的
// MigrateProfileNotes 会因此以为无需动手，旧配置档上那些笔记就永远留在原地。
// 版本钉由 migrateInto 在两条都跑完之后统一做。
func MigrateGlobalNote(l Library, title, raw string, now time.Time) (Library, bool) {
	if l.Version != 0 || raw == "" {
		return l, false
	}
	out := l.Clone()
	if title == "" {
		title = UntitledLabel
	}
	out.Notes = append(out.Notes, Note{
		ID:       NewID(),
		Revision: NewID(),
		Title:    title,
		Body:     raw,
		Order:    nextOrder(out.Notes, noteFolder, noteOrder, ""),
		Created:  stamp(now),
		Updated:  stamp(now),
	})
	return out, true
}

// MigrateProfileNotes 把每主机那一篇旧笔记变成一篇挂了 host 的笔记。空正文的不迁：
// 配置档上那一栏一直是可选的，迁出一篇空笔记只是让人多删一次。
func MigrateProfileNotes(l Library, in []LegacyProfileNote, now time.Time) (Library, int) {
	if l.Version != 0 || len(in) == 0 {
		return l, 0
	}
	out := l.Clone()
	count := 0
	for _, one := range in {
		if one.Body == "" || one.Host.ID == "" {
			continue
		}
		title := one.Host.DisplayName()
		out.Notes = append(out.Notes, Note{
			ID:       NewID(),
			Revision: NewID(),
			Title:    title,
			Body:     one.Body,
			Tags:     NormalizeTags([]string{EncodeHostTag(one.Host)}),
			Order:    nextOrder(out.Notes, noteFolder, noteOrder, ""),
			Created:  stamp(now),
			Updated:  stamp(now),
		})
		count++
	}
	return out, count
}
