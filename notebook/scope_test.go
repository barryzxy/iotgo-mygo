package notebook

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
)

// 这一挡的根：库本来不认得任何一支配线，「从哪台机器打开的」只有宿主知道。所以接不接
// Options.Host 决定那一排存不存在，而接了以后也只有在「真筛得出东西」时才露面。

// scopeTestHost 是测试里那一台。Address 与 User 都给上：前者是它显示出来的那一句
// （没配 Label 时 DisplayName 落到地址），后者用来钉「同一地址不同用户是两台」那条
// 判词没在窗口这一头被偷懒合掉。
var scopeTestHost = notes.HostRef{ID: "ab12", Address: "10.0.0.8", User: "root"}

// scopeOther 是另一台：同网段、不同身份，用来验「屏幕上那个名字跟着当前那台换」。
var scopeOther = notes.HostRef{ID: "cd34", Address: "10.0.0.9", User: "root"}

// noteTestTags 给一篇换标签，只动 Tags 那一列。不用 notes.SetTags：它会把标签按前缀分流
// 重排（NormalizeTags）并给那一篇重发 Updated，而这一组测试要的是「恰好摆在这儿的这两枚」
// 与一个不动的时间戳。先复制 Notes 再改：直接写 l.Notes[i] 会动到调用方手里那一份。
func noteTestTags(l notes.Library, id string, tags ...string) notes.Library {
	out := l
	out.Notes = append([]notes.Note(nil), l.Notes...)
	for i := range out.Notes {
		if out.Notes[i].ID == id {
			out.Notes[i].Tags = tags
		}
	}
	return out
}

// scopeBook 建一本只在内存里的笔记，顺手接上「当前是哪台机器」。host 传 nil 就是不接钩子
// ——本包另外几支应用正是那个形状。
//
// noteReady 必须当场给真：newTestApp 故意不绑盘（几条要验「库还没绑上就别动」的路），而
// 没绑过的第一帧会让 notesBind 读一次空库盖掉这里塞进去的那一份。
func scopeBook(t *testing.T, host *notes.HostRef, lib notes.Library) *Book {
	t.Helper()
	a := newTestApp(t)
	a.noteStore = notes.NewStore("", "")
	a.noteDrafts = map[string]*noteDraft{}
	a.noteLib = lib
	a.noteReady = true
	if host != nil {
		got := *host
		a.o.Host = func() notes.HostRef { return got }
	}
	return a
}

// scopeFrame 叫出一扇窗口、喂一帧。分开写是为了让每条测试自己决定 View 里那句 scope。
func scopeFrame(t *testing.T, a *Book, v View) (*Window, *ui.Tester) {
	t.Helper()
	nw := newNoteWindow(a, v)
	tt := ui.NewTester(nw.notesView, 1200, 600)
	tt.Frame()
	return nw, tt
}

// scopeLib 摊一本两篇的库：一篇说的是某台机器，一篇谁的都没挂。后一篇是这一组测试的钥匙
// ——「全部笔记」那一挡要是也拿标签筛人，它最先消失，而那条路平时没人会去点。
func scopeLib(t *testing.T, host notes.HostRef) notes.Library {
	t.Helper()
	now := time.Now()
	lib, mine := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, mine.ID, "这台机器的一篇", now)
	lib, other := notes.NewNote(lib, "", now)
	lib = notes.SetTitle(lib, other.ID, "没挂机器的一篇", now)
	return noteTestTags(lib, mine.ID, "运维", notes.EncodeHostTag(host))
}

// 「这台机器」那一排只在两件事同时成立时才画：认得出从哪台机器进来，且库里真有一篇挂着
// 机器。少一条还画，就是一挡按下去只会看见空状态的按钮——它承诺了没有的东西。而没接钩子
// 的那几支必须一行都不多出来。
func TestScopeRowNeedsAHostAndATaggedNote(t *testing.T) {
	tagged := scopeLib(t, scopeTestHost)

	// 没接钩子：连挂着机器的那一篇都在库里，那一排也不该出现。
	if _, tt := scopeFrame(t, scopeBook(t, nil, tagged), View{}); counted(tt, "This Machine") != 0 {
		t.Fatal("没接 Host 钩子的一支多出来了那颗按钮")
	}
	// 接了钩子但认不出机器（人从菜单开的窗口，Host 答的就是零值）。
	if _, tt := scopeFrame(t, scopeBook(t, new(notes.HostRef), tagged), View{}); counted(tt, "This Machine") != 0 {
		t.Fatal("认不出机器时那一排还在")
	}
	// 认得出机器，可库里一篇都没挂机器（把挂了的那一篇的标签摘掉）。
	plain := noteTestTags(tagged, tagged.Notes[0].ID, "运维")
	if _, tt := scopeFrame(t, scopeBook(t, &scopeTestHost, plain), View{}); counted(tt, "This Machine") != 0 {
		t.Fatal("库里一篇没挂机时那一排还在")
	}
	// 两个条件都成立：那一排回来了，两颗都在。
	_, tt := scopeFrame(t, scopeBook(t, &scopeTestHost, tagged), View{})
	for _, name := range []string{"All Notes", "This Machine"} {
		if n := counted(tt, name); n != 1 {
			t.Errorf("该有 %q 一颗，实际 %d 颗", name, n)
		}
	}
}

// 按下去要真的筛那棵树，并且把这一选择留进 settings——这一挡不是装饰。切回「全部笔记」时
// 那篇没挂机的必须回来：Keep 一旦被接成永不为 nil 的判词，它会在选「全部」时也把人筛掉，
// 那是这一处最静、也最要命的错法。
func TestScopeThisMachineFiltersTheTree(t *testing.T) {
	nw, tt := scopeFrame(t, scopeBook(t, &scopeTestHost, scopeLib(t, scopeTestHost)), View{})
	if counted(tt, "这台机器的一篇") != 1 || counted(tt, "没挂机器的一篇") != 1 {
		t.Fatal("选「全部」时两篇都该在")
	}
	if err := tt.Click("This Machine"); err != nil {
		t.Fatalf("按不动「这台机器」：%v", err)
	}
	tt.Frame()

	if nw.view.Scope != ScopeHost {
		t.Errorf("view.Scope = %q，想要 %q", nw.view.Scope, ScopeHost)
	}
	if testStoredView.Scope != ScopeHost {
		t.Errorf("那一挡没写回 settings：存的是 %q", testStoredView.Scope)
	}
	if counted(tt, "这台机器的一篇") != 1 {
		t.Error("挂着这台机器的那一篇被筛掉了")
	}
	if counted(tt, "没挂机器的一篇") != 0 {
		t.Error("没挂机器的那一篇还留在「这台机器」那一挡里")
	}
	// 那一挡说的是哪一台必须写在脸上：光说「这台机器」不说清是哪台等于没说。
	if counted(tt, scopeTestHost.Address) != 1 {
		t.Error("筛着的时候没把机器名标出来")
	}

	if err := tt.Click("All Notes"); err != nil {
		t.Fatalf("按不动「全部笔记」：%v", err)
	}
	tt.Frame()
	if nw.view.Scope != ScopeAll {
		t.Errorf("切回去以后 view.Scope = %q，想要空串", nw.view.Scope)
	}
	if counted(tt, "没挂机器的一篇") != 1 {
		t.Error("切回「全部笔记」以后那篇没挂机的没回来")
	}
	if counted(tt, scopeTestHost.Address) != 0 {
		t.Error("已经不筛了还挂着机器名")
	}
}

// 屏幕上那个名字得跟着当前那台换：Host 是每次现问的钩子，宿主换了那一台不必重建这一本。
// 只读过一次就会留下「筛的是 B、脸上写着 A」那一幕。
func TestScopeFollowsTheCurrentHost(t *testing.T) {
	current := scopeTestHost
	a := scopeBook(t, nil, scopeLib(t, scopeTestHost))
	// 钩子读的是那一个变量：后面改 current 就是换了那一台，不必重建这一本。
	a.o.Host = func() notes.HostRef { return current }

	nw, tt := scopeFrame(t, a, View{Scope: ScopeHost})
	if counted(tt, scopeTestHost.Address) != 1 {
		t.Fatal("第一台的名字没标出来")
	}
	current = scopeOther
	// 钩子是每帧现问的，可那一列整个坐在 treeRev 上：HostChanged 就是宿主换机器那一格该
	// 打的一声——光把窗口弄脏重跑不了装配，屏幕上会留着旧那一台。
	a.HostChanged()
	tt.Frame()
	if counted(tt, scopeTestHost.Address) != 0 {
		t.Error("已经换了机器，屏幕上还挂着旧名字")
	}
	if counted(tt, scopeOther.Address) != 1 {
		t.Error("没跟着标出新那台的名字")
	}
	// 换机器不把那一挡顶回「全部」：人筛着的是「我点的这一台」，换一台还是筛。
	if nw.view.Scope != ScopeHost {
		t.Errorf("换机器把那一挡改了：%q", nw.view.Scope)
	}
}

// 那一挡露面过、人按下去了，而这台机器一篇没有（库里挂的是别的机器）：空列要说清是
// 「标着这台机器的」没有，而不是「笔记」没有——只说后者会把人引向再建一篇。
func TestScopeEmptySaysItIsTheMachineThatHasNone(t *testing.T) {
	_, tt := scopeFrame(t, scopeBook(t, &scopeTestHost, scopeLib(t, scopeOther)), View{Scope: ScopeHost})
	if counted(tt, "这台机器的一篇") != 0 {
		t.Error("另一台的那一篇没被筛掉")
	}
	if n := counted(tt, "Nothing here is tagged with this machine."); n != 1 {
		t.Fatalf("这一棵没说清是「标着这台机器的」没有：那句空状态出现 %d 次", n)
	}
}
