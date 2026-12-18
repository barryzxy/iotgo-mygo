package notebook

import (
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/shell"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// noteRowHeight 是一行的固定高度：量的一头与画的一头都从这一个数走，别处不再写 30。
const noteRowHeight = 26

// noteTreeWidth 是那棵树那一列的宽度。它只是索引，正文才是读的东西，所以定死一个数
// 而不是再存一条可拖的份额：窗口本身可拖可最大化，正文拿剩下的，而编辑与预览那条
// 分割线已经有自己的份额（view.Percent）。
const noteTreeWidth = 280

// noteOutlineWidth 是右边那一列大纲的宽度。与树同一道理：它是一篇的索引，不是另一篇
// 正文，所定死一个数而不是一条可拖的份额。
const noteOutlineWidth = 180

// noteBaseFont 是内核编辑器的默认字号（它自己的文档里那一句：系统等宽字体 13 DIP）。
// 字号那一挡存的是增量，要落回绝对值就得有一个基准——写在这里而不是散在几处加法里。
const noteBaseFont = float32(13)

// noteChipLimit 是「谁引用了我」那一排最多画几枚。notes.MaxBacklinks（200）是算式那
// 一头的上限，画到屏幕上两百枚芯片只会把正文顶出窗口：那里要说的是「有几篇、是哪几篇」。
const noteChipLimit = 12

// Window 是笔记本那一扇窗口。一进程一扇：开第二扇看到的还是同一本，而两扇的
// 选中与展开会互相踩。
//
// 名字说明：这里的字段一律带 List/Idx 后缀以外的短名（edit/name/ask），因为
// connWin 早就有 note(dir, text) 那一句往记录里追加一行，note 这个字段名是被占的。
type Window struct {
	a   *Book
	win *mygo.Window

	view View
	// treeOpen 是此刻张着的那几层。库的 Tree 要的就是这一格集合（1.0 的 ui.Set[string]，
	// 只有 Add/Delete/Has/PeekKeys，旧版那份 ui.Selection 没有），settings 里那份 []string
	// 是同一个数的落盘形状：每装配一次前按名单摊给它，画完再抄回来（见 syncOpen、keepOpen）。
	// 指针而不是值：测试里的窗口是直接 &Window{a: a} 出来的，所以惰性创建（见 openSet）。
	treeOpen *ui.Set[string]
	// treeChosen 是树上此刻停着的那一行，目录与笔记都算。view.Selected 回答的是「在
	// 读哪一篇」，两问不同：点中一层目录也会亮一行，而那一篇没换。存的形状是
	// notes.Row.Key 而不是库 ID——分区那一档开着时同一层目录在各分区下各有一行。
	treeChosen string
	// treeRows 与 treeKeys 是这一帧那两本对账的簿子：键查回行、库 ID 查回键。摊一次
	// 树建一本（treeItems 顺手填上），点中哪一行与「选中那一篇该亮哪一行」两头都要用。
	// 跨帧留着没意义：库一变色行就换了，留着只会把点击落到一篇已经不在的行上。
	treeRows map[string]notes.Row
	treeKeys map[string]string
	md       markdown.Options // markdown.View 的配置（OnTask/OnLink）
	// mdAnchor 是预览要滚到的那一锚。markdown.Options.Anchor 从 1.0 起只收取值函数，
	// 而视图只装配一轮：一个字符串字段改了没人再读它，只能住进信号让 View 自己跟上。
	// 测里的窗口是直接 &Window{a: a} 出来的，所以它惰性创建（见 noteAnchor）。
	mdAnchor *ui.Signal[string]

	// 双栏那一态的同步滚动：预览那一半的位置由容器读写（ui.ScrollState 那一套），编辑那一半
	// 只能问 editor.State 要。两个 md*Y 是「上一帧见过什么」，与落盘无关。
	mdScroll *ui.ScrollState
	// toolsScroll 是正文上面那一排自己的位置：格式与命令合成一串之后，窄窗口里那一串比
	// 那一排宽，只能滚着摸。它不进 settings：那是一次手势，不是怎么看。
	toolsScroll *ui.ScrollState
	// dropHots 是「图片正悬在哪一列」那几格开关（键是那一列的 key）：旧版直接问元素自己
	// FileDragOver()，元素天然分得清两半；1.0 把它改成回调，悬没悬得由宿主自己记住。
	// 惰性建（见 dropHot），理由与 openSet 相同。
	dropHots map[string]*ui.Signal[bool]
	mdFor    string  // 两个基线属于哪一篇，换了一篇就得重对
	mdEdY    float64 // 上一帧编辑那一半的位置
	mdPvY    float64 // 上一帧预览那一半的位置

	edit string // 正在改名的那一层 ID，"new" 是新建那一格
	// editParent 只在「新建那一格」里有意义：右键某一层说「在这一层下面新建」时落点就是它，
	// 顶上那一颗新建留空，由 commitName 退回 chosenFolder（人正看着的那一层）。
	editParent string
	name       string // 改名弹窗打开时带进去的文字
	// askNote 与 askFolder 是等答句的那两行：一篇、一层。以前删一篇的答句是标题底下那一行
	// 危言、要按第二下才真删，可右键点中的常常不是正在读的那一篇——那一行说的是另一篇的事。
	// 现在答句是弹窗，自己带着名字，第二下的规矩就不必了。
	askNote   string
	askFolder string // 等回答「删到哪一档」的那一层 ID
	// noteEdit 与 noteName 是改标题那一格：不借用 edit / name，因为树上右键来的篇常常不是
	// 正在读的那一篇，而 view.Selected 要留给正文——混用会得到「给一篇改名，写的是另一篇」。
	noteEdit string
	noteName string
	// editOpen / askOpen / noteEditOpen / askNoteOpen 是那四扇弹窗开没开。目标与文字仍寄在
	// edit / name / askFolder / noteEdit 上，开关单拎一份是因为库的弹窗只认 *bool：点蒙层、
	// Escape、右上那一颗都会由它自己把这一位拨下去，宿主下一帧看见灭了才把目标一起收干净
	// ——留着就是一个没人问的改名。
	editOpen     bool
	askOpen      bool
	noteEditOpen bool
	askNoteOpen  bool
	// openFolderAsk 是「打开本地文件夹」后问要不要复制到库根的那一扇。
	openFolderAsk  bool
	openFolderPath string
	openFolderName string

	// PDF 导出页式对话框。
	pdfAsk       bool
	pdfPaper     string
	pdfLandscape bool
	pdfMarginMM  float64
	pdfFontSize  float64

	// mindMapOpen 是思维导图浮层。
	mindMapOpen bool

	// quickNote 随手记面板窗口。
	quickWin   *mygo.Window
	quickText  string
	quickToast string
	// copyLink 是在菜单里点了「复制为双链」的那一篇。菜单那一格的签名只有 *ui.Menu，拿不到
	// 这一帧的上下文（写剪贴板要 c），而跨帧抓住 c 是红线，所以只记一个 ID，下一帧在视图里补写。
	copyLink string
	toast    string // 这一扇窗口自己那一句话（导出成没成），进下一帧时被抽走
	// missing 是刚被按下、但库里没有对应笔记的那条双链的标题：点击只能说到「没有」为止，
	// 那句「就这个名字新建一篇」必须留在那一格里让人答一次，所以记一个待答的状态。
	missing string
	// sizing 是「字号与行宽」那一挡开没开。它是这一次手势而不是怎么看，所以不进 settings：
	// 两个下拉常年占着两百 DIP，那一排右边的按钮在窄窗口里就摸不到了。
	sizing bool

	// outlineCollapsed 是大纲树上被收起来的那些节（键是 notes.OutlineBranch.Path），
	// outlineFor 记下它们属于哪一篇：换了一篇还留着上一版的折叠，等于凭空让这一篇的
	// 某几节看起来「少了标题」，而那两节的名字可能正好相同。它是这一次会话的手势，
	// 不像 NoOutline 那样进 settings。
	outlineCollapsed map[string]bool
	outlineFor       string
	// outlineChosen 记人最后点中的是哪一条（同样是 Path）。编辑那一态的高亮跟着光标走，
	// 不必问它；只有纯阅读那一态没有光标可读（正文滚到锚点不回读），点完得留个记号，
	// 否则点哪一条都不亮，那一列看着像坏了。
	outlineChosen string

	// 块手柄那一排菜单是这一次手势，不进 settings：blockLine 是刚被点的那一行（-1 为没有，
	// 改用光标那一路），blockOpen 是菜单开没开——1.0 的 ui.MenuBase 要信号，
	// 所以它惰性创建（见 blockOpenSig）。
	blockLine int
	blockOpen *ui.Signal[bool]
	// slashAsk 是「这一帧之前刚打了一个斜杠」那一句话：OnInput 拿到事件时字还没进 buffer，
	// 只能先记下来，等下一个帧画正文之前再看一眼光标那一行（见 note_slash.go 开头）。
	slashAsk bool
	// jumpLine 是从搜索那一排点了「第 N 行」之后要跳过去的那一行（-1 是没有）：编辑器要
	// 到下一帧才画得出来，而切换三态本身就在这一帧，所以先记一手。
	jumpLine int
	// linksSeen 是上一回挂双链替身时的版本号。每帧重挂一次会拿全文做一次扫描，一篇写了
	// 几年的笔记那就是每帧几十万次字符比较——替身区间随编辑漂移本来就由编辑器负责。
	linksSeen uint64
	// linksGen 是上一回挂替身时那一本索引的第几版（app.noteGen）。只比版本号会漏掉
	// 「字没动而库动了」那一次：别人新建了 [[某篇]] 链的那一篇，替身得从「断」变色成「通」。
	linksGen uint64
	// blocks 是这一帧切出来的那些块（refreshText 里算一次，块手柄与专注模式都读它）。它
	// 不跨帧：正文变了那些行号就是错的，而错一帧比留一份会过期的缓存便宜。
	blocks []notes.Block
}

// newNoteWindow 造一扇笔记本窗口的状态。开窗口的那一步与测试都走这一条，因为有两个哨兵
// 值必须一起写：blockLine 与 jumpLine 的「没有」是 -1，而 Go 的零值 0 恰好是一个合法行号
// ——直接 &Window{a: a} 出来的窗口会在首帧把光标甩到第 0 行，块菜单也会认在第一行上，
// 于是「人还没点过行号槽」那一个现场在测试里就是假的。
func newNoteWindow(a *Book, view View) *Window {
	return &Window{a: a, view: view, blockLine: -1, jumpLine: -1}
}

// openSet / mdScrollState / toolsScrollState 惰性建那三件 1.0 的集合与滚动状态：
// 测试里那几扇窗口是直接 &Window{a: a} 出来的，构造函数里的初始化轮不到它们（与
// blockOpenSig、noteAnchor 同一个路子）。
func (nw *Window) openSet() *ui.Set[string] {
	if nw.treeOpen == nil {
		nw.treeOpen = ui.NewSet[string]()
	}
	return nw.treeOpen
}

func (nw *Window) mdScrollState() *ui.ScrollState {
	if nw.mdScroll == nil {
		nw.mdScroll = ui.NewScrollState()
	}
	return nw.mdScroll
}

func (nw *Window) toolsScrollState() *ui.ScrollState {
	if nw.toolsScroll == nil {
		nw.toolsScroll = ui.NewScrollState()
	}
	return nw.toolsScroll
}

// dropHot 取回（没有就建）那一列的悬停开关。
func (nw *Window) dropHot(who string) *ui.Signal[bool] {
	if nw.dropHots == nil {
		nw.dropHots = map[string]*ui.Signal[bool]{}
	}
	sig := nw.dropHots[who]
	if sig == nil {
		sig = ui.NewSignal(false)
		nw.dropHots[who] = sig
	}
	return sig
}

// openNoteWindow 开笔记本。host 是「这台机器」那一挡要认的那一台：从某台机器的顶栏
// 进来就带上它，从菜单或命令面板进来不带，沿用上一次记住的那一台——这一扇窗口不属于
// 任何连接，能认的只有「人是从哪儿进来的」。
//
// 守卫与设置、用户中心那一扇同一个理由：一扇平台窗口都造不出来的应用（那就是测试）
// 没有可放的位置，测试因此直接构造 Window 再拿 ui.NewTester 画它那一格。
func (b *Book) openNoteWindow() {
	if !b.hasMainWindow() {
		return
	}
	if b.noteWin != nil {
		if b.noteWin.win != nil {
			b.noteWin.win.Show()
			b.noteWin.win.Focus()
		}
		// 重开也算回到台前：另一个 app 或外部编辑器写的字从这一读进来。
		b.notesRefresh()
		b.redraw()
		return
	}
	nw := newNoteWindow(b, b.loadView())
	// 这一页有它自己的一棵树，所以拿 plain 外壳：sidebar 外壳会在一扇窗口里放两栏
	// 导航，而那颗标题就是「笔记本」这一件事。开度按「一棵索引 + 一篇正文并排」给。
	sh := shell.NewWindow(shell.WindowOptions{
		Title:     b.tr("Notebook"),
		Width:     1120,
		Height:    760,
		MinWidth:  720,
		MinHeight: 420,
		StateKey:  "notebook-window",
		Theme:     b.themeFn,
		Toasts:    feedback.ToasterOptions{Placement: func() feedback.ToastPlacement { return feedback.ToastBottom }},
		Content:   nw.notesView,
	})
	nw.win = sh.Window()
	b.noteWin = nw
	// 记在别的屏上的那一格要带回主窗口这块屏：笔记本是从主窗口点的，弹到另一块
	// 显示器上就等于没弹（见 placeOnMainDisplay）。
	b.placeOnMainDisplay(nw.win)
	// 底色没跟上不影响功能，但值得留一行日志：深色主题下它会露出一条白边，而操作员
	// 只会说「窗口不对」。
	if err := nw.win.SetBackgroundColor(b.windowBG()); err != nil {
		b.log(LogWarn, "notebook window background", "error", err)
	}
	nw.win.OnClosed(nw.close)
	// 窗口重新拿到焦点时读一次盘：笔记本是共享的一本，人不该为了看见另一个 app 刚写的
	// 那一篇先关一次窗口。读盘只在回台前这一次，不进绘制那一趟——那是一帧一次 stat。
	nw.win.OnFocus(func() {
		b.notesRefresh()
		b.redraw()
	})
	nw.win.OnShow(func() {
		b.notesRefresh()
		b.redraw()
	})
	b.syncDock()
	b.redraw()
}

// ShowNotebook 是顶栏与菜单那一头的入口：这一版笔记本跟着人不跟着某一台设备，没有
// 「这台机器」那一挡（那是 issh 连接特有的东西），所以直接开笔记本那一扇窗口就好。
func (b *Book) ShowNotebook() { b.openNoteWindow() }

// InvalidateWindow 请笔记本那一扇窗口重画一轮。宿主的「推全部窗口」那一句要挨个数自己的
// 窗口，笔记本是其中一个；窗口没开就什么也不做——开窗口那一步本来就会按当下的主题取色。
func (b *Book) InvalidateWindow() {
	if b.noteWin != nil && b.noteWin.win != nil {
		b.noteWin.win.Invalidate()
	}
}

// HostChanged 是宿主把「现在说的是哪一台机器」换掉那一格时要打的招呼。
//
// 为什么必须有这一句而 InvalidateWindow 顶不上：Options.Host 是每帧现问的，可左边那一列
// 整个坐在 ui.DynamicOn(treeRev) 上——只把窗口弄脏不会重跑装配，屏幕上就还是旧那一台的名字
// 与旧那一棵行。也不必修什么额外的账：换机器不改库，改的只是那一挡筛选，走的正是窗口回到
// 台前那一路（OnShow 里的 redraw）。必须在 UI 线程上打，理由与 Update 同。
func (b *Book) HostChanged() { b.redraw() }

// RecolorWindow 把原生窗口的底色换成当下那一份。shell 每帧装的是绘制层的主题，而窗口
// 自己的地面色是系统那一层的，切换外观不会自动带上它；漏掉这一句，深色主题下窗口边缘
// 会露出一条白边。错误不报也不提示：开窗口那一路同样只记一行日志，而这里是人在设置页里
// 选了又选，为一次颜色没跟上就弹一句警告只会把那一页淹没。
func (b *Book) RecolorWindow() {
	if b.noteWin == nil || b.noteWin.win == nil {
		return
	}
	_ = b.noteWin.win.SetBackgroundColor(b.windowBG())
}

// Update 把 fn 丢到笔记本那一扇窗口所属的 UI 线程上，丢成了返回 true。
//
// 宿主留着它只为一件事：那一串「随便挑一个还开着的窗口当跳板」——后台线程（模拟引擎、
// 串口热插拔、SSH 读流）都得先回到 UI 线程才动 app 上的状态，而只开着笔记本时这一扇是唯一
// 还在的窗口。窗口没开就返回 false，让宿主自己去数它别的窗口：库不知道宿主一共有几扇，也
// 不该把 win 交出去让宿主替它保管（见 InvalidateWindow 同样的道理）。
func (b *Book) Update(fn func()) bool {
	if b.noteWin == nil || b.noteWin.win == nil {
		return false
	}
	b.noteWin.win.Update(fn)
	return true
}

// close 是这扇窗口关掉的最后一步：先把正在打的那一篇落盘，再把视图写回 settings。
//
// 存不进去也照样关：平台窗口已经不在了，拦不住它，而 noteFail 已经在那条警告条上
// 说过一句，下一次开窗口读回的还是同一份库。闸门留给人做的那些手势（切篇、切态、
// 新建、删）——那里拦住他是为了别丢掉刚写的字。
func (nw *Window) close() {
	a := nw.a
	_ = a.noteFlush(nw.view.Selected)
	nw.viewChanged()
	a.noteWin = nil
	a.syncDock()
	a.redraw()
}
