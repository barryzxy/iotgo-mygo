package notebook

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
)

// hosts.go 那层门面只回答四件事：这台机器挂着几篇、最新那篇是哪篇、替它补写一篇、机器改了名
// 把标签追平。四件都要读写共享库，所以这一组不能像 scope_test 那样只在内存里搭账——
// notes.Store.Save 在 root 为空时直接答 ErrNoStore（见 store_save.go）。

// hostBook 建一本能真落盘的账。host 传 nil 就是不接 Options.Host：门面那几条不看钩子，只有
// 窗口左边那一排「这台机器」才看它。
func hostBook(t *testing.T, host *notes.HostRef, lib notes.Library) *Book {
	t.Helper()
	a := newTestApp(t)
	if host != nil {
		got := *host
		a.o.Host = func() notes.HostRef { return got }
	}
	openNoteStore(t, a, lib)
	return a
}

// 替一台机器补写一篇要一次带上三样：挂在谁身上、谁写的、写了什么。SetTags 是整列替换，所以
// 「先补来源再挂机器」的写法会把来源那一句自己抹掉——共享库里那篇从此看不出是哪支 app 写的，
// 而那一句正是它的笔记要在多 app 的库里认得出的依据。
func TestHostNoteNewTagsMachineAndSourceTogether(t *testing.T) {
	a := hostBook(t, nil, notes.Library{Version: notes.Version})
	n, ok := a.HostNoteNew(scopeTestHost, "掉线现场", "八点起不来，先看电源。")
	if !ok {
		t.Fatal("一篇都没写进去")
	}
	if n.Title != "掉线现场" || n.Body != "八点起不来，先看电源。" {
		t.Errorf("标题或正文没带上：%q / %q", n.Title, n.Body)
	}
	for _, tag := range []string{notes.EncodeHostTag(scopeTestHost), notes.EncodeAppTag(testAppName)} {
		if !slices.Contains(n.Tags, tag) {
			t.Errorf("标签里少了 %q，实际 %v", tag, n.Tags)
		}
	}

	// 认不出机器时一个字都不写：那是一句没头的问题，落盘的只会是一篇谁的都没挂的孤儿，
	// 而它还会占掉「这台机器还没记过」那一格，让台账再也补不了真那一篇。
	before := len(a.noteLibrary().Notes)
	if _, ok := a.HostNoteNew(notes.HostRef{}, "没头的一句", "正文"); ok {
		t.Error("认不出机器还是回了 true")
	}
	if got := len(a.noteLibrary().Notes); got != before {
		t.Errorf("认不出机器却往库里加了 %d 篇", got-before)
	}

	// 标题给空串就顶一句「未命名」：树里那行不能是空白（noteFlush 同一条兜法）。
	blank, ok := a.HostNoteNew(scopeOther, "", "只有正文")
	if !ok {
		t.Fatal("第二台的一篇没写进去")
	}
	if blank.Title != notes.UntitledLabel {
		t.Errorf("空标题落成了 %q，想要 %q", blank.Title, notes.UntitledLabel)
	}
}

// NoteNew 写一篇不挂机器：那是没有台账的宿主（串口台架把测试结果记成一篇）的路——
// 来源标签与正文照写，host 标签一颗不挂；与 HostNoteNew 的差别就只有这一项。
func TestNoteNewWritesWithoutHostTag(t *testing.T) {
	a := hostBook(t, nil, notes.Library{Version: notes.Version})
	n, ok := a.NoteNew("测试结果", "## 发出\nAT\r\n\n## 收到\nOK")
	if !ok {
		t.Fatal("一篇都没写进去")
	}
	if n.Title != "测试结果" || n.Body == "" {
		t.Errorf("标题或正文没带上：%q / %q", n.Title, n.Body)
	}
	if !slices.Contains(n.Tags, notes.EncodeAppTag(testAppName)) {
		t.Errorf("来源标签丢了，实际 %v", n.Tags)
	}
	for _, tag := range n.Tags {
		if h, isHost := notes.ParseHostTag(tag); isHost && h.Known() {
			t.Errorf("没点过机器却挂上了 host 标签 %q", tag)
		}
	}
	// 标题空着的兜法与 HostNoteNew 同一条：树里那行不能是空白。
	blank, ok := a.NoteNew("", "只有正文")
	if !ok {
		t.Fatal("第二篇没写进去")
	}
	if blank.Title != notes.UntitledLabel {
		t.Errorf("空标题落成了 %q，想要 %q", blank.Title, notes.UntitledLabel)
	}
}

// 台账某一行上要的是「几篇」与「点开最新那篇」。一台机器常常先记现象、后记处置，人从那一行
// 回来找的是他最后写下的那一段，所以比的是 Updated 而不是树里排下来的顺序。
func TestHostNotesCountsAndTakesTheNewest(t *testing.T) {
	base := time.Now()
	later := base.Add(time.Hour)
	lib, older := notes.NewNote(notes.Library{Version: notes.Version}, "", base)
	lib, newest := notes.NewNote(lib, "", later)
	lib, other := notes.NewNote(lib, "", later)
	lib = noteTestTags(lib, older.ID, notes.EncodeHostTag(scopeTestHost))
	lib = noteTestTags(lib, newest.ID, notes.EncodeHostTag(scopeTestHost))
	lib = noteTestTags(lib, other.ID, notes.EncodeHostTag(scopeOther))
	a := hostBook(t, nil, lib)

	if n := a.HostNotes(scopeTestHost); n != 2 {
		t.Errorf("HostNotes = %d，想要 2（另一台那篇不该算进来）", n)
	}
	if n := a.HostNotes(scopeOther); n != 1 {
		t.Errorf("另一台的 HostNotes = %d，想要 1", n)
	}
	// 认不出机器（人从菜单开的窗口）答 0，而不是「整本都算它的」：后者会让台账每一行都亮着
	// 一个数，而那个数说的根本不是这一行。
	if n := a.HostNotes(notes.HostRef{}); n != 0 {
		t.Errorf("认不出机器时 HostNotes = %d，想要 0", n)
	}
	got, ok := a.HostNote(scopeTestHost)
	if !ok || got.ID != newest.ID {
		t.Errorf("HostNote 给的是 %q，想要最新那一篇 %q", got.ID, newest.ID)
	}
	// 一台没记过的机器：found 为 false，宿主据此说「还没记过」并走补写那一条。
	if _, ok := a.HostNote(notes.HostRef{ID: "zz99", Address: "10.0.0.99"}); ok {
		t.Error("那台没记过的机器回了 found")
	}
	if _, ok := a.HostNote(notes.HostRef{}); ok {
		t.Error("认不出机器时 HostNote 还回了 found")
	}
}

// 机器在台账里改了名，笔记标签里那几格缓存就得追平，否则树上与搜索里还挂着它从前的样子。但
// 「台账删了一行」不等于「这台机器不存在」——真那么判，一次清理就连同人家写下的字一起删了，
// 所以只有笔记记得的那一台必须原样留着。正在编辑的那一篇也照样追平：草稿里那一份 tags 只是
// 库里那一列的基线镜像，跳过它反而让旧名字永远修不好。
func TestReconcileHostsFollowsRenamedAndKeepsForgotten(t *testing.T) {
	now := time.Now()
	stale := notes.HostRef{ID: "ab12", Address: "10.0.0.8", User: "root", Label: "老名字"}
	renamed := notes.HostRef{ID: "ab12", Address: "10.0.0.8", User: "root", Label: "网关一号"}
	ghost := notes.HostRef{ID: "cd34", Address: "10.0.0.9", User: "root", Label: "拆掉的"}

	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = noteTestTags(lib, one.ID, "运维", notes.EncodeHostTag(stale))
	lib, forgotten := notes.NewNote(lib, "", now)
	lib = noteTestTags(lib, forgotten.ID, notes.EncodeHostTag(ghost))
	lib, editing := notes.NewNote(lib, "", now)
	lib = noteTestTags(lib, editing.ID, notes.EncodeHostTag(stale))
	a := hostBook(t, nil, lib)

	// 那一篇正被人改着标题——标题不在标签这一列里，追平它不该把人刚打的字顶掉。
	d := a.noteDraftOf(editing.ID)
	d.title = "他刚打的标题"

	if n := a.ReconcileHosts([]notes.HostRef{renamed}); n != 2 {
		t.Errorf("ReconcileHosts = %d，想要 2（改名那两篇）", n)
	}
	for _, id := range []string{one.ID, editing.ID} {
		n, ok := a.noteLib.NoteByID(id)
		if !ok {
			t.Fatalf("库里找不到 %q", id)
		}
		if !slices.Contains(n.Tags, notes.EncodeHostTag(renamed)) {
			t.Errorf("%q 还挂着旧名字：%v", n.Title, n.Tags)
		}
	}
	// 普通标签是人自己写的，没人有资格拿机器名单裁决它不存在。
	if tagged, _ := a.noteLib.NoteByID(one.ID); !slices.Contains(tagged.Tags, "运维") {
		t.Error("「运维」那一句被追平顺手丢了")
	}
	// 台账里没了的那一台，标签原样留着（名单是它自己补回来的）。
	if n, _ := a.noteLib.NoteByID(forgotten.ID); !slices.Contains(n.Tags, notes.EncodeHostTag(ghost)) {
		t.Errorf("只有笔记记得的那一台被丢了：%v", n.Tags)
	}
	// 草稿基线跟着对齐（notesWrite 回抄），标题那一份改动留着。
	if !slices.Contains(d.tags, notes.EncodeHostTag(renamed)) {
		t.Errorf("草稿的标签基线没跟上：%v", d.tags)
	}
	if d.title != "他刚打的标题" {
		t.Errorf("追平把人刚打的标题顶掉了：%q", d.title)
	}
	// 再跑一次该一篇都不动：否则台账每同步一次就全库重写一遍，每一篇的时间戳都跳一下。
	if n := a.ReconcileHosts([]notes.HostRef{renamed}); n != 0 {
		t.Errorf("第二次 ReconcileHosts = %d，想要 0", n)
	}
}

// 从台账那一行点开笔记本要「只看这一台」，而这一挡不该取决于窗口在不在：没开时写的就是下一次
// 开窗要读回的那一份设置。它也不动 Options.Host 认的那一台——那是宿主自己的状态，换完得自己打
// 一声 HostChanged（见 scope_test 里换机器那一条）。
func TestShowScopeUsesTheOpenWindowOtherwiseTheSettings(t *testing.T) {
	a := hostBook(t, &scopeTestHost, scopeLib(t, scopeTestHost))
	testStoredView, testStoredViewFound = View{}, false

	a.ShowScope(ScopeHost)
	if testStoredView.Scope != ScopeHost {
		t.Errorf("没开窗时那一挡没进设置：存的是 %q", testStoredView.Scope)
	}

	nw := newNoteWindow(a, View{})
	a.noteWin = nw
	a.ShowScope(ScopeAll)
	if nw.view.Scope != ScopeAll {
		t.Errorf("开着的那一扇没跟着切：%q", nw.view.Scope)
	}
	if testStoredView.Scope != ScopeAll {
		t.Errorf("开着时没写回设置：%q", testStoredView.Scope)
	}
	if got := a.o.Host(); got != scopeTestHost {
		t.Errorf("ShowScope 把 Host 钩子改了：%+v", got)
	}
}
