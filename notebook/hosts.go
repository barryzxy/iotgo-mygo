package notebook

// hosts.go 是给「自己养着一张机器台账」那一类宿主的门面：一台机器挂着几篇、替它补写一篇、
// 把笔记本指过去、机器改名之后把标签追平。这些话题本身是宿主的领域（「台账的那一行」不是本包
// 的概念），所以这里只回答它们问到的那几件事实——按 host 标签找人、把一次结构改动写成一个
// commit、切视图那一挡时窗口开着就改内存里那一份。判词与算式全在 notes 包（HostKeep、
// ReconcileTags、SetTags），本包不抄第二遍。
//
// 为什么不是直接把 noteLib 交出去：那一份快照与草稿、索引、盘上那本是一整套账，宿主拿着它
// 改一笔就会绕过 notesWrite 的 flush、notePrune 与重索引——留下的是「界面说存上了、库里那篇还
// 是旧的」这种最难查的现场。

import (
	"slices"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
)

// HostNotes 说这台机器挂着几篇笔记，也就是台账某一行上那个数。认不出机器（ID 与地址都空）就
// 答 0：那是一句没头的问题，不是「筛出一本」的钥匙。
//
// 它读的是缓存而不是盘：那一行每帧都要报数，而笔记本回到台前本来就会重读一遍库（见
// openNoteWindow 的 OnShow），把 stat 挂在绘制那一趟里是这一家反复说过的那笔开销。
func (b *Book) HostNotes(h notes.HostRef) int {
	keep := notes.HostKeep(h)
	if keep == nil {
		return 0
	}
	n := 0
	for _, one := range b.noteLibrary().Notes {
		if keep(one) {
			n++
		}
	}
	return n
}

// HostNote 找这台机器上最新写的那一篇，连着它所在的层一起回——通往它的那条路要跟着展开，
// 只回一个 ID 就等于把人丢在一片没点开的树里。一篇也没有时 found 为 false。
//
// 为什么要「最新」而不是「第一个」：一台机器常常先记现象、后记处置，人从那一行回来要找的是
// 他最后写下的那一段。时间戳是精确到纳秒的 RFC3339 串，按字面比就是按时间比。
func (b *Book) HostNote(h notes.HostRef) (notes.Note, bool) {
	keep := notes.HostKeep(h)
	if keep == nil {
		return notes.Note{}, false
	}
	best, found := notes.Note{}, false
	for _, one := range b.noteLibrary().Notes {
		if !keep(one) {
			continue
		}
		if !found || one.Updated >= best.Updated {
			best, found = one, true
		}
	}
	return best, found
}

// HostNoteNew 新写一篇挂在这台机器上的笔记，标题与正文在写进来之前就已经算好（不是空白一篇
// 等人再打），落点是宿主此刻看着的那一层。宿主拿回那一篇，再决定要不要 PointNote。
//
// 四笔写进同一个 commit：分开写的话，笔记本在两步之间被关掉会留下一篇挂在谁身上的空笔记，或
// 一篇有标签没来源的篇——共享库里看不出这句话是在哪里写下的，比没有这句话更麻烦。
func (b *Book) HostNoteNew(h notes.HostRef, title, body string) (notes.Note, bool) {
	if !h.Known() {
		return notes.Note{}, false
	}
	return b.noteNewDoc(h, title, body)
}

// NoteNew 新写一篇不挂机器的笔记：标题与正文照旧是写进来之前就算好的，来源标签照本 app 补上，
// 唯独不挂 host 标签——那是没有机器台账的宿主（串口台架把测试结果记成一篇）要的形状。
// 与 HostNoteNew 共用同一条闸门与同一个 commit，区别只在不 SetTags。
func (b *Book) NoteNew(title, body string) (notes.Note, bool) {
	return b.noteNewDoc(notes.HostRef{}, title, body)
}

// noteNewDoc 是两条建笔记路的公共躯体：h 认得出机器才挂 host 标签，认不出就只写
// 来源、标题、正文三笔。标题空着顶一句「未命名」——树里那行不能是空白（noteFlush 同一条兜法）。
func (b *Book) noteNewDoc(h notes.HostRef, title, body string) (notes.Note, bool) {
	now := time.Now()
	v := b.loadView()
	if b.noteWin != nil {
		v = b.noteWin.view
	}
	folder := b.chosenFolder(&v)
	id := ""
	if !b.notesWrite(func(l notes.Library) notes.Library {
		next, one := notes.NewNote(l, folder, now)
		if one.ID == "" {
			return next
		}
		id = one.ID
		// 先挂机器再补来源：SetTags 是整列替换，反过来写的话来源那一句会被自己抹掉，
		// 而「看不出这句话是在哪里写下的」正是这一句要防的事（见 noteNew 的同一条讲究）。
		if h.Known() {
			next = notes.SetTags(next, id, []string{notes.EncodeHostTag(h)}, now)
		}
		next = notes.SetAppSource(next, id, b.o.App, now)
		if strings.TrimSpace(title) != "" {
			next = notes.SetTitle(next, id, title, now)
		} else {
			next = notes.SetTitle(next, id, notes.UntitledLabel, now)
		}
		return notes.SetBody(next, id, body, now)
	}) {
		return notes.Note{}, false
	}
	n, ok := b.noteLib.NoteByID(id)
	return n, ok
}

// ReconcileHosts 拿现在的机器名单把笔记里缓存的机器名与分组追平一遍，返回改掉的篇数。机器改
// 了名、换了地址、换了责任人之后，那一篇篇笔记不该还挂着它从前的样子——标签里那三格缓存就是
// 给人看与给人搜的。
//
// known 只要放宿主当前说得出的那几台：库里每一篇已经点过名的机器都会被这一句自己补回名单，
// 因为「台账里删掉了一行」不等于「这台机器不存在了」——真那么判的话，一次清理就连同人家写的
// 字一起删了。分组同理，拿每篇自己挂着的那些路径当现存的那批：本包没有分组名册，替宿主判哪
// 一组没了是把它的领域规则搬到库里来。
//
// 正在编辑的那一篇照样追平：草稿里那一份 tags 只是库里那一列的基线镜像（唯一的写点是
// noteFlush 尾部），跳过去只会让那一台旧名字一直挂在屏幕上——而下一次 flush 又把基线里那一份
// 旧值原样写回库，等于永远修不好。写盘成功后 notesWrite 会按库回抄每个草稿的 tags，所以这里
// 动它不会顶掉任何人刚打的字（正文与标题都不在这一列里）。
func (b *Book) ReconcileHosts(known []notes.HostRef) int {
	lib := b.noteLibrary()
	byID := make(map[string]notes.HostRef, len(known)+len(lib.Notes))
	for _, h := range known {
		if h.ID != "" {
			byID[h.ID] = h
		}
	}
	type rewrite struct {
		id   string
		tags []string
	}
	var edits []rewrite
	for _, one := range lib.Notes {
		for _, tag := range one.Tags {
			if h, ok := notes.ParseHostTag(tag); ok && h.ID != "" {
				if _, seen := byID[h.ID]; !seen {
					byID[h.ID] = h
				}
			}
		}
	}
	roster := make([]notes.HostRef, 0, len(byID))
	for _, h := range byID {
		roster = append(roster, h)
	}
	for _, one := range lib.Notes {
		groups := make([]string, 0, len(one.Tags))
		for _, tag := range one.Tags {
			if path, ok := notes.ParseGroupTag(tag); ok {
				groups = append(groups, path)
			}
		}
		fresh, _ := notes.ReconcileTags(one.Tags, roster, groups)
		if slices.Equal(fresh, one.Tags) {
			continue
		}
		edits = append(edits, rewrite{one.ID, fresh})
	}
	if len(edits) == 0 {
		return 0
	}
	now := time.Now()
	if !b.notesWrite(func(l notes.Library) notes.Library {
		for _, e := range edits {
			l = notes.SetTags(l, e.id, e.tags, now)
		}
		return l
	}) {
		return 0
	}
	// 正在编辑的那一篇的基线到这一步也一并对齐了：notesWrite 在写盘成功后按库把每个草稿的
	// tags 回抄一遍，这里再补一刀就是替包里的规矩打补丁。
	return len(edits)
}

// ShowScope 把笔记本切到某一挡范围（ScopeAll 还是 ScopeHost）。窗口开着就改内存里那一份并
// 重装那一棵，没开时写的就是下一次开窗要读回的那一份设置——与 PointNote 同一个讲究：宿主要
// 的「从这一行点开就只看这一台」不该取决于窗口在不在。
//
// 它不动 Options.Host 认的那一台，那是宿主自己的状态。换了那台的宿主在这一句之后再打一声
// HostChanged，否则左边那一列坐在 treeRev 上，屏幕上还是旧那台的名字。
func (b *Book) ShowScope(scope string) {
	if nw := b.noteWin; nw != nil {
		nw.view.Scope = scope
		nw.viewChanged()
		return
	}
	v := b.loadView()
	v.Scope = scope
	b.saveView(v)
}

// PointNote 把笔记本指到已经写好的那一篇：选中它、把通往它的那一层展开，顺手把「正看着的那一
// 层」也换过去。开着的那一扇窗口立刻看见它，没开时也存进设置，人下一次打开就直接停在这一篇。
func (b *Book) PointNote(id, folder string) { b.notePoint(id, folder) }
