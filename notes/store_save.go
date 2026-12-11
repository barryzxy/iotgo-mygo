package notes

import (
	"bytes"
	"slices"
	"time"
)

// Save 校验、拿锁、重读索引、按 ID 合并、先写文件后写索引。返回真正落库的那一份，
// 调用方拿它更新快照——不一定是传进来的那一份，因为别人的改动可能把我们要写的那一条
// 换了位置。
//
// 校验一定在动任何东西之前（motty 的「一次操作只一个 commit」）：先写后错就会留下
// 一个「界面说没存上、库其实半新半旧」的现场，那种现场没人能靠看日志复原。
//
// 先写文件、后写索引：这样索引里每一篇的 Baseline 都对得上已经落盘的那一份内容。
// 反过来先写索引，中途失败会留下一本「索引说有这个文件、盘上没有」的库——那正是
// 「文件缺失」警告条的来路，比一次失败的保存难解释得多。
func (s *Store) Save(next Library) (Library, error) {
	if err := Validate(next); err != nil {
		return Library{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.loaded || s.root == "" {
		return Library{}, ErrNoStore
	}
	return s.commit(s.lib, s.raw, next)
}

// commit 是写的那一条路：锁内重读 → 合并 → 校验 → 把删掉的请出 notes/ → 收孤儿 →
// 写文件 → 写索引。调用方持 s.mu（快照的写入都在这一步里）。
//
// base 与 raw 是「我们这一侧的基准」：上一次读到或写出的快照与当时的索引字节。两者
// 分开传而不是只用 s.lib，是因为 readBack 刚采纳完磁盘就想写一次索引，那时基准与盘上
// 那一份是同一版（不该再走一次合并）。
//
// 「先请出 notes/ 再收孤儿」这个顺序是整条路的要害：删一篇时它的 .md 还在原位，孤儿
// 扫描认的是「没被索引引用的文件」，于是同一支文件立刻被当成用户新丢进来的东西再收一
// 篇（换个 ID，内容照旧）。人看到的现场就是「我删了它，它改个名字又冒出来」。反过来
// 先收孤儿再扔文件，扔的就是刚收进来那一篇自己的文件。所以删除必须先落地。
// 校验仍排在一切磁盘动作之前——见 Save 上那段注释。
func (s *Store) commit(base Library, raw []byte, ours Library) (Library, error) {
	var merged Library
	err := withLock(s.root, func() error {
		stored, storedRaw, found, err := readIndexFile(s.root)
		if err != nil {
			return err
		}
		if !found {
			stored, storedRaw = Library{Version: Version}, nil
		} else {
			// theirs 的正文必须从盘上来：索引里从来没有正文，直接拿它合并等于把
			// 每一篇都说成「别人把正文清空了」。
			stored, _, _ = adoptFiles(s.root, stored, s.app)
		}
		merged = ours
		if storedRaw != nil && !bytes.Equal(storedRaw, raw) {
			// 库里那份与我们读到的不是同一版：有人（另一个窗口、另一个 app、或一次
			// 还没落盘的迁移）动过。把我们的改动并到它那一份上去，而不是整块盖掉它。
			//
			// storedRaw 为 nil（索引被人删了）则不走合并：没有别人的东西可并，
			// 拿一个空库去走合并会把我们没改过的每一条当成「别人删了它」而丢掉。
			merged = Merge(base, ours, stored)
		}
		merged.Version = Version
		if err := Validate(merged); err != nil {
			return err
		}
		// 这里拿的是 merged 而不是 written：删掉的那些篇不在 merged 里，它们在盘上的路径
		// 就是基准里那一条 External（还没被这次的重命名动过），而 kept 要的正是「这次之后
		// 还有谁引用着这个路径」。
		s.events.Stuck = append(s.events.Stuck, trashRemoved(s.root, base, merged, s.app)...)
		// 被显式换过档的那几篇（拖进另一分区）也得排在收孤儿之前挪文件：它们的新路径就是
		// 派生值，persistFiles 认这个路径、不会再动文件，老位置那支 .md 于是成了一支没人引用
		// 的文件，被扫描当成用户新丢进来的又收一篇。道理与上面那条删除是同一个。
		var movedRO []string
		merged, movedRO, err = relocateMoved(s.root, base, merged)
		if err != nil {
			return err
		}
		var imported int
		merged, imported, _ = importOrphans(s.root, merged, s.app, time.Now())
		s.events.Imported += imported
		// 目录先立起来再搬文件：新建的那一层里一篇笔记都没有时，persistFiles 一次也不会
		// MkdirAll，人在文件管理器里就看不见自己刚建的层（也就没法往里丢 .md）。
		if err := ensureFolderDirs(s.root, s.app, merged); err != nil {
			return err
		}
		written, conflicts, readOnly, err := persistFiles(s.root, base, merged, s.app)
		if err != nil {
			return err
		}
		// 收壳排在写文件之后：改名与删层留下的空目录，要等里面的 .md 与附件夹都挪走了，
		// 它才算真空着（pruneFolderDirs 只删空的）。收掉几层不必报给 UI——那几层本来就不
		// 在左栏里，人看见的从来只有索引里那些。
		_ = pruneFolderDirs(s.root, s.app, written)
		s.events.Conflicts += conflicts
		// 同一支只读文件可能在两步里各报一次（既拖了档又改了正文），说一句就够。
		for _, rel := range append(movedRO, readOnly...) {
			if !slices.Contains(s.events.ReadOnly, rel) {
				s.events.ReadOnly = append(s.events.ReadOnly, rel)
			}
		}
		blob, err := writeIndexFile(s.root, written)
		if err != nil {
			return err
		}
		s.lib, s.raw, s.loaded = written.Clone(), blob, true
		merged = written
		return nil
	})
	if err != nil {
		return Library{}, err
	}
	return merged.Clone(), nil
}

// Adopt 把一本旧的「每个 app 自己存一份」的库（internal/app 从本 app 的 KV 里解出来的
// Library）并进共享库：逐篇落 .md、挂上来源标签，文件夹按「同父同名」复用现有那层。
//
// 归并认的是 sha256(正文) 而不是 ID：旧库里那几篇是各 app 自己发的号，同一句话在两本
// 旧库里是两个 ID，只有内容能说明它们是同一篇——各 app 都种过的那一条「更新说明」就是
// 这一类。空正文不参与归并：那是「一篇还没写字的笔记」，不是一个内容指纹。
//
// app 是来源标签的名字（internal/app 传本 app 的名），空着不打标签。返回收进来的篇数；
// 一篇都没并进来说明旧库已经迁过了，不写盘。调用方（notesBind）负责在成功后把旧 KV
// 那一键刷成墓碑——这个包不知道 localstore，也不该知道。
func (s *Store) Adopt(old Library, app string, now time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.loaded || s.root == "" {
		return 0, ErrNoStore
	}
	next := s.lib.Clone()
	byBody := map[string]bool{}
	for _, n := range next.Notes {
		if n.Body != "" {
			byBody[Hash(n.Body)] = true
		}
	}
	folderOf := map[string]string{}
	for _, f := range next.Folders {
		folderOf[f.Parent+"/"+f.Name] = f.ID
	}
	taken := 0
	for _, n := range old.Notes {
		if _, ok := next.NoteByID(n.ID); ok {
			// 这个 ID 已经在库里（上一遍迁过但墓碑没写成）：内容哈希那条归并不管空正文，
			// 而「一篇还没写字的笔记」恰恰是最容易被第二遍收进来的那一篇。
			continue
		}
		sum := Hash(n.Body)
		if n.Body != "" && byBody[sum] {
			continue
		}
		one := n
		one.Baseline = ""
		one.Folder = ""
		if n.Folder != "" {
			if src, ok := old.FolderByID(n.Folder); ok {
				dst, mapped := folderOf[src.Parent+"/"+src.Name]
				if !mapped {
					dst = NewID()
					next.Folders = append(next.Folders, Folder{ID: dst, Name: src.Name, Parent: src.Parent, Order: src.Order})
					folderOf[src.Parent+"/"+src.Name] = dst
				}
				one.Folder = dst
			}
		}
		if app != "" && !HasAppTag(one.Tags) {
			one.Tags = NormalizeTags(append(append([]string(nil), one.Tags...), EncodeAppTag(app)))
		}
		// 路径排在标签与父链之后算：LayoutOf 认的就是这两件，先占上来源标签才能
		// 落进正确的分区，先挂好目录才会多出几层目录段。反过来先算路径再改这两样，
		// 索引就会指着一个新的位置而文件还在老地方。
		one.External = ExternalRel(LayoutOf(next, app, one), one.Title, one.ID)
		one.Order = nextOrder(next.Notes, noteFolder, noteOrder, one.Folder)
		next.Notes = append(next.Notes, one)
		if n.Body != "" {
			byBody[sum] = true
		}
		taken++
	}
	if taken == 0 {
		return 0, nil
	}
	if _, err := s.commit(s.lib, s.raw, next); err != nil {
		return 0, err
	}
	return taken, nil
}
