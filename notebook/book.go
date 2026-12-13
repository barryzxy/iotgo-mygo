package notebook

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Book 是一本笔记的进程级状态：库的工作副本、每篇在编辑器里的那一份、以及
// 「这一本现在有点毛病」那一句。
//
// 为什么状态挂在 Book 而不是挂在窗口上：正文与撤销历史属于一篇笔记，而看它的不止
// 一扇窗口（以后那一扇抽屉也读同一篇）——两处各存一份，谁后画谁就把前者的正文盖掉，
// Ctrl+Z 撤掉的是另一个 surface 里打的字。反过来「看哪一篇、展开哪些文件夹、哪一态」
// 属于那一扇窗口，所以它进 View，落盘归宿主的设置。
//
// 字段名沿用宿主那边的原名（noteLib、noteDrafts……）：它们全是包内的，导出与否不影响
// 调用方，而改名要在两千行里逐个动刀——那些刀口只会带来编译不过的假象，换不来任何东西。
type Book struct {
	o Options

	noteStore    *notes.Store
	noteLib      notes.Library
	noteDrafts   map[string]*noteDraft
	noteReady    bool
	noteWarn     string
	noteSavedAt  time.Time
	noteWin      *Window
	noteParts    []string
	noteLinks    notes.LinkIndex
	noteBroken   []notes.BrokenLink
	noteGen      uint64
	noteRestores map[string]notes.DraftRecord

	// rev 是从 Options 抄下来的一格重绘计数。窗口那一整块内容包在 ui.DynamicOn(rev.Get,…)
	// 里：1.0 的视图只装配一轮，不推这一格，换篇、折列、开弹窗就永远上不了屏。
	rev *ui.Signal[int]
	// treeRev 只推左边那一棵。换篇若连树一起 DynamicOn 重装，List 会回到顶上——人刚滑到
	// 下面点一篇，整列又弹回开头。点选只推 rev（正文），树的开合/搜索/增删才推这一格。
	treeRev *ui.Signal[int]
	// menus 与 scrolls 是按 key 存的两本账。库件要的是指针，而本包的键都是窗口里写死的
	// 少数几个（三颗下拉、一列大纲），量不会涨；跨进程留着没意义，所以跟着 Book 走。
	menus   map[string]*overlay.MenuState
	scrolls map[string]*ui.ScrollState
}

// ---------------------------------------------------------------- 宿主的便道
//
// 下面这些一行到三行的方法存在的理由只有一个：让搬过来的两千行仍然写 b.redraw()，
// 而不是在每一处都摊开「先判 nil 再调」的那三层。契约的形状在 Options 上说清了，
// 这里只是本包内部顺手的读法。

// redraw 推正文与左边那一棵。搜索、钉住、增删这些会改树上能看见的东西，走这一条。
// 换篇只改选中时走 redrawBody，免得 List 被拆掉滑回顶上。
func (b *Book) redraw() {
	if b.treeRev != nil {
		b.treeRev.Set(b.treeRev.Peek() + 1)
	}
	if b.o.Redraw != nil {
		b.o.Redraw()
	}
}

// redrawBody 只推正文与弹窗那一层（rev），不拆左边的 List。
func (b *Book) redrawBody() {
	if b.o.Redraw != nil {
		b.o.Redraw()
	}
}

// redrawTree 只让左边那一棵重装。窗口要脏一次才会画到新的 treeRev。
func (b *Book) redrawTree() {
	if b.treeRev != nil {
		b.treeRev.Set(b.treeRev.Peek() + 1)
	}
	b.InvalidateWindow()
}

// bumpLater 是「下一帧再说」：窗口关掉那一类事件发生在这一帧的绘制之后，当场重绘
// 会被丢掉的那一帧盖过去。
func (b *Book) bumpLater() {
	if b.o.Bump != nil {
		b.o.Bump()
	}
}

func (b *Book) themeFn() *ui.Theme {
	if b.o.Theme == nil {
		return themeOf()
	}
	return b.o.Theme()
}

// ink 是本包的取色入口：每一支颜色都从这一格走，没有第二个来源。它挂在 Book 而不是做成
// 包级函数，为的是「宿主接了 Theme 就能在绘制轮次之外取到色」（导出那一路与几次格式化
// 之后的聚焦都是那种路）；没接就退回当前那一帧，那在绘制期照样成立。
func (b *Book) ink() ink { return inkOfTheme(b.themeFn()) }

// syncDock 让宿主把托盘与任务栏那一套对一遍。笔记本开一扇新窗口会改变「哪个窗口
// 在前」，而那件事只有宿主自己知道怎么记。
func (b *Book) syncDock() {
	if b.o.Dock != nil {
		b.o.Dock()
	}
}

// placeOnMainDisplay 是新建窗口后那一次摆位：多屏机器上，不摆的话窗口会开在
// 系统默认那一个位置，常常是第二块屏的左上角。
func (b *Book) placeOnMainDisplay(win *mygo.Window) {
	if b.o.Place != nil && win != nil {
		b.o.Place(win)
	}
}

// hasMainWindow 回答「主窗口还在吗」。没接就当在：纯引擎单测里没有界面，而那一路
// 本来也不该因为摸不到窗口就不干活。
func (b *Book) hasMainWindow() bool {
	return b.o.HasMainWindow == nil || b.o.HasMainWindow()
}

// windowBG 是那扇窗口的地面色。它是字符串而不是 style.Color——原生窗口的背景
// 走的是系统那一层，「light-dark(#ffffff, #141416)」这种写法由宿主解释。
func (b *Book) windowBG() string {
	if b.o.WindowBG == nil {
		return ""
	}
	return b.o.WindowBG()
}

// loadView 拿上次那一扇窗口的样子。没接、或没存过，都给默认那一份（编辑态、
// 正中的分割线、两列都看得见）。
func (b *Book) loadView() View {
	if b.o.LoadView == nil {
		return defaultView(View{})
	}
	v, ok := b.o.LoadView()
	if !ok {
		return defaultView(View{})
	}
	return defaultView(v)
}

// saveView 写回那一扇窗口的样子。调用点全在闸门上（切态、切选中、折列），一次手势
// 一次落盘——它是「怎么看」，不需要 debounce 那一条自动保存的路。
func (b *Book) saveView(v View) {
	v = defaultView(v)
	if b.o.SaveView == nil {
		return
	}
	_ = b.o.SaveView(v)
}

// menuState 拿一把锚点菜单的跨帧状态。菜单开着与否、鼠标停在第几项，都得住在
// Book 上：窗口画一次就散了，而库件要的是同一个指针。
func (b *Book) menuState(key string) *overlay.MenuState {
	if b.menus == nil {
		b.menus = map[string]*overlay.MenuState{}
	}
	st, ok := b.menus[key]
	if !ok {
		st = &overlay.MenuState{}
		b.menus[key] = st
	}
	return st
}

// appMenu 是一颗按钮挂着的一串动作。它把 trigger 塞进一个 pass-through 的盒子里，
// 让菜单那一层能骑在按钮的坐标上，而盒子自己不占位、不改那一排的高度。
func (b *Book) appMenu(key string, trigger ui.Element, label string, list []overlay.MenuItem, active int, picked func(int)) ui.Element {
	holder := ui.Box().Key(key).Style(style.AlignSelf(style.Start)).PassThrough(true)
	st := b.menuState(key)
	holder.Children(func() {
		st.Menu(trigger, label, list, active, picked)
	})
	return holder
}

// innerScrollState 拿一个可滚动区域的滚动位置。住在 Book 而不是住在元素里：
// 大纲那一列在换篇时会整块重建，元素散了位置就没了，而人期望的是「翻到哪还停在哪」。
// 造它只能走 ui.NewScrollState：那一个结构体里挂着两根信号，零值的 ScrollState 在
// ScrollArea 第一轮跟踪时就摸到空指针。
func (b *Book) innerScrollState(key string) *ui.ScrollState {
	if b.scrolls == nil {
		b.scrolls = map[string]*ui.ScrollState{}
	}
	st, ok := b.scrolls[key]
	if !ok {
		st = ui.NewScrollState()
		b.scrolls[key] = st
	}
	return st
}
