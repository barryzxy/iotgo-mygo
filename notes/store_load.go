package notes

import (
	"time"
)

// Migration 是两条一次性迁移的输入，由 internal/app 填：只有它拿得到配置档，也只有
// 它知道「全局笔记」那一句该显示成什么文案。
type Migration struct {
	GlobalTitle string
	GlobalBody  string
	Profiles    []LegacyProfileNote

	// App 是本 app 的名字：迁出来的那几篇要打上来源标签，否则共享库里看不出这句话
	// 是在哪里写下的。空着就不打（单测与拿不到名字的环境）。
	App string
}

// LegacyProfileNote 是配置档上那一篇旧笔记。挂接写成 host 串而不是另开一个字段，
// 因为迁移之后「这台机器的笔记」与「人在标签里点出来的那台机器」必须是同一件事，
// 留两条路就早晚会有两边不一致。
type LegacyProfileNote struct {
	Host HostRef
	Body string
}

// Load 读库：立目录 → 读索引 → 逐篇按 External 把盘上的正文读回来 → 收编 notes/ 里
// 没被引用的孤儿 .md。索引从来没写过的那一次顺手跑两条一次性迁移，把旧的全局笔记与
// 配置档上那些 notes 接成库里的篇并直接落盘；索引已在的那一次则顺手把还站在老路径上的
// 正文搬进「分区 + 目录链」那一层（见 needsRelocate）。
//
// 与旧版的分别那里写着「库里没有记录时…已有记录就一个字都不碰旧键」：现在那两条
// 迁移的闸门仍是 Library.Version，而它落在索引里。首次读库不管有没有迁出东西都写出
// 一份索引（哪怕只有 version）——文件库里「这本库到底存不存在」得有一个能看的凭据，
// 否则下一个 app 开起来会以为还得再迁一遍。
func (s *Store) Load(m Migration) (Library, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.root == "" {
		return Library{}, ErrNoStore
	}
	if err := EnsureDirs(s.root); err != nil {
		return Library{}, err
	}
	s.events = Events{}
	lib, raw, found, err := readIndexFile(s.root)
	if err != nil {
		return Library{}, err
	}
	if !found {
		fresh, _ := migrateInto(Library{}, m, time.Now())
		fresh.Version = Version
		fresh = tagSources(fresh, m.App, time.Now())
		lib, err := s.commit(Library{}, nil, fresh)
		if err != nil {
			return Library{}, err
		}
		s.startupSweep()
		return lib, nil
	}
	read, err := s.readBack(lib, raw)
	if err != nil {
		return Library{}, err
	}
	// 老库那批还平摊在 notes/ 顶层的正文，在启动这一趟一次搬齐。平时它们靠 persistFiles
	// 按篇惰性搬——改一次标题才挪一次，于是共享库里就长期半新半旧：文件管理器里看不出
	// 哪几篇是谁写的，而「左栏目录就是盘上目录」这条也只对动过的那几篇成立。
	//
	// 只挂在 Load 不挂 Refresh：那是笔记本每次回到台前都要走的路（每秒都可能），搬家是一次
	// 性的事，搬完这一趟就再也不会命中。失败静默：搬不成照旧每篇改到时才搬，不能挡在「把
	// 库读出来」前面。
	if needsRelocate(s.root, read, s.app) {
		// 走 commit 而不是 Save：Load 头上已经持着 s.mu，而 Save 会再锁一次（非重入）。
		// 基准用刚读回来的这一版，合并那一趟不会把「我们没改过的篇」当成别人删掉的。
		if relocated, err := s.commit(s.lib, s.raw, read); err == nil {
			read = relocated
		}
	}
	s.startupSweep()
	return read, nil
}

// startupSweep 是只有启动才做的两件事：清一次回收站、把上次没存下来的草稿读回来。
//
// 为什么不放在 Refresh 里：那条路是笔记本每次回到台前都要走的（每秒都可能），而删文件
// 与「攒一份恢复提示等人看」都不该在那个频率上发生。两者也只对「这一轮刚打开」有意义。
// 出错一律静默：这两样是安全网，它们本身坏了不能挡在「把库读出来」前面。
func (s *Store) startupSweep() {
	if pruned, err := PruneTrash(s.root, time.Now()); err == nil && pruned > 0 {
		s.events.Pruned += pruned
	}
	drafts, stuck := LoadDrafts(s.root)
	if len(drafts) > 0 {
		s.drafts = drafts
		s.events.Drafts = len(drafts)
	}
	s.events.Stuck = append(s.events.Stuck, stuck...)
}

// Refresh 在笔记本重新回到台前时读一次盘：外部编辑器与另一个 app 写的字从这条路进来。
// 它不跑迁移（那些只在第一次建库时要紧），也不等人改完什么——盘上是什么样就是什么样。
func (s *Store) Refresh() (Library, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.loaded || s.root == "" {
		return Library{}, ErrNoStore
	}
	s.events = Events{}
	lib, raw, found, err := readIndexFile(s.root)
	if err != nil {
		return Library{}, err
	}
	if !found {
		// 索引被人删了（手滑、网盘冲突）：不能当空库读。读成空库会让我们快照里的
		// 每一篇都被当成「我们删了它」而清进回收站；先拿旧快照顶一帧，下一次 Save
		// 会把索引重建回去（文件都还在，那是真本）。
		return s.lib.Clone(), nil
	}
	return s.readBack(lib, raw)
}

// readBack 是「索引已在」那一头的读盘。采纳了磁盘或收进了孤儿时走一次 commit 把索引
// 刷回去：Baseline 只有落了盘，下一个读到这本地的人才不会把同一份内容再当成一次外部改动。
func (s *Store) readBack(lib Library, raw []byte) (Library, error) {
	next, adopted, missing := adoptFiles(s.root, lib, s.app)
	next, imported, skipped := importOrphans(s.root, next, s.app, time.Now())
	s.events = Events{Adopted: adopted, Imported: imported, Missing: missing, Skipped: skipped}
	if adopted > 0 || imported > 0 {
		return s.commit(next, raw, next)
	}
	s.lib, s.raw, s.loaded = next, raw, true
	return next.Clone(), nil
}

// tagSources 给刚迁出来的那几篇写上来源。只补没有来源的那几篇：从文件管理器丢进来的
// 孤儿不该被哪个 app 抢去当成自己的——它谁也不是。
func tagSources(l Library, app string, now time.Time) Library {
	if app == "" {
		return l
	}
	for _, n := range l.Notes {
		if !HasAppTag(n.Tags) {
			l = SetAppSource(l, n.ID, app, now)
		}
	}
	return l
}

// migrateInto 跑两条迁移。闸门在 MigrateGlobalNote / MigrateProfileNotes 自己那一头
// （Version 非 0 就不动），所以这里要等它们都跑完才能把版本钉上——提前钉，两条都会
// 以为「已经迁过了」，一条都不动。
func migrateInto(lib Library, m Migration, now time.Time) (Library, bool) {
	if lib.Version != 0 {
		return lib, false
	}
	next, didGlobal := MigrateGlobalNote(lib, m.GlobalTitle, m.GlobalBody, now)
	next, count := MigrateProfileNotes(next, m.Profiles, now)
	if !didGlobal && count == 0 {
		// 什么都没迁（旧键全空）：内存里把版本钉上，但不落盘——为一条空记录去占
		// 一个键，只会让下次打开时多一次“库里到底有没有东西”的歧义。
		out := lib.Clone()
		out.Version = Version
		return out, false
	}
	if next.Version == 0 {
		next.Version = Version
	}
	return next, true
}
