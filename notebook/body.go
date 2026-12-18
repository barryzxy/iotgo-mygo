package notebook

import (
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// notesView 是这一扇窗口的内容：左边那一列目录（顶上那一排 + 树）、右边正文，以及
// 写不进库时那一句。
//
// 正文与弹窗跟 a.rev；左边那一棵跟 a.treeRev。换篇只推 rev——若整页共一格，List 每次
// 被拆掉都会滑回顶上。开合、搜索、增删才推 treeRev，让树真有结构变化时再重装。
func (nw *Window) notesView() {
	a := nw.a
	p := nw.ink()
	ui.Column().Style(style.Padding(theme.InsetRow.Pad()), style.MinHeight(0), style.Grow(1), style.Gap(8)).Children(func() {
		ui.DynamicOn(kit.Hold(a.rev.Get), func(int) {
			nw.notesChromeOnce()
		})
		ui.Row().Style(style.MinHeight(0), style.Grow(1), style.Gap(8)).Children(func() {
			ui.DynamicOn(kit.Hold(a.treeRev.Get), func(int) {
				if nw.view.aside() {
					nw.asideColumn()
					ui.Box().Style(style.Background(p.hairline), style.NoShrink(true), style.Height(style.Fill), style.Width(1))
				}
			})
			ui.DynamicOn(kit.Hold(a.rev.Get), func(int) {
				d := a.noteDraftOf(nw.view.Selected)
				nw.applyView(d)
				nw.noteBody(d)
			})
		})
		ui.DynamicOn(kit.Hold(a.rev.Get), func(int) {
			nw.rowDialogs()
			nw.openFolderDialog()
			nw.pdfExportDialog()
			nw.mindMapDialog()
			nw.takeCopiedLink()
		})
	})
}

// notesChromeOnce 是换篇也会跑的那一截：toast、自动存、读库、警告条与快捷键。
// 不画树、不画正文——那两半各跟自己的代数。
func (nw *Window) notesChromeOnce() {
	c := ui.Current()
	a := nw.a
	nw.registerNotebookShortcuts()
	if nw.toast != "" {
		c.Toast(nw.toast)
		nw.toast = ""
	}
	a.noteAutosave(c.Now())
	a.noteLibrary()
	warnLine(a.noteWarn)
}

// asideColumn 是左边那一整列：顶上那两排（整本的动作、搜索与全部展开/折回），下面一棵树。
// 那一排放在这一列里而不是窗口顶上，是因为它说的全是「在这一棵里看哪一篇」，与树同一件事；
// 而正文那一格要拿整幅宽度去摆那一排格式按钮。改名与删层的回答不在这里，是弹窗
// （rowDialogs）——它们说的是右键点中的那一行，摆在这一列顶上就会离得很远。
func (nw *Window) asideColumn() {
	ui.Column().Key("note-aside").Style(style.Gap(6), style.MinHeight(0), style.Height(style.Fill), style.NoShrink(true), style.Width(noteTreeWidth)).Children(func() {
		nw.asideHead()
		nw.tree()
	})
}

// asideToggle 是「左边那一棵目录要不要」那一颗，摆在标题那一行的最左边而不是目录那一列的顶上：
// 那一列折起来时它顶上那两排整块不画，开关跟着一起没就是一扇单向门——折得出去、回不来。
// 它只是索引，正文才是读的东西，而正文上面那一排按钮合并之后需要宽度。亮着的是「这一列现在看得见」，
// 与大纲那一颗同一个讲究。
func (nw *Window) asideToggle() {
	a := nw.a
	v := &nw.view
	asideLabel, asideTip, asideIcon := a.tr("Show Folder List"), a.tr("Bring the list of notes back on the left."), "panel-left-open"
	if v.aside() {
		asideLabel, asideTip, asideIcon = a.tr("Hide Folder List"), a.tr("Fold the list of notes away, and give the text its width back."), "panel-left-close"
	}
	// 「亮着」就是「这一列现在看得见」：旧调用靠一个颜色说这件事，库把它收在 Active 里。
	btn := toggleBtn(asideIcon, asideLabel, v.aside())
	overlay.RichTooltip(btn, "", asideTip)
	btn.OnClick(func() {
		v.NoTree = !v.NoTree
		nw.viewChanged()
		a.redraw()
	})
}

// asideHead 是那几排：上面一排是整本的动作（新建一篇、新建一层，右端贴看盘上与导出），
// 下面一排是搜索与「全部展开 / 全部折回」，最后那一排范围（scopeRow）只在宿主认得出
// 「从哪台机器进来」时才有。为什么拆成几排而不是撑成一行：那一列只有
// 280 DIP，六颗摆一行再加上搜索框一定摸不到右边那几个（同一个窗口里已经坏过一次）。按
// 项目的硬规矩每排自己包进 ui.Row，散写进 Column 会被纵向撑高。
//
// 折不折那一颗不在这里：它画在标题那一行的最左边（asideToggle），因为这一列折起来时
// 这里整块都不画了，开关跟着一起没就等于一次单向门。
func (nw *Window) asideHead() {
	a := nw.a
	v := &nw.view
	ui.Column().Key("note-aside-head").Style(style.NoShrink(true), style.Gap(5)).Children(func() {
		ui.Row().Style(style.NoShrink(true), style.Overflow(style.Clip), style.Align(style.Center), style.Gap(4)).Children(func() {
			newBtn := iconBtn("plus", a.tr("New Note"), iconPlain)
			newBtn.Disabled(!a.noteReady)
			newBtn.OnClick(func() {
				nw.create()
			})
			folderBtn := iconBtn("folder-plus", a.tr("New Folder"), iconPlain)
			folderBtn.Disabled(!a.noteReady)
			folderBtn.OnClick(func() {
				// 新建与改名共用一扇弹窗（rowDialogs）：都是「给这一层起个名」，区别只在
				// 落点是选中的那一层还是根，那一条已经由 commitName 管着。editParent 在这里
				// 必须清空：上一回可能是右键某一层建的子目录，落点跟着那一层走。
				nw.edit, nw.name, nw.editOpen = "new", "", true
				nw.editParent = ""
				// 弹窗挂在装配里（rowDialogs 读的正是这三笔）：只把变量改了不推 rev，
				// 按下去窗里什么也不会多出来。
				a.redraw()
			})
			// 改名与删层挪到了目录那一行的右键里（noteRowMenu）：顶上这一排管的是「整本要做的
			// 事」——新建一篇、新建一层、看盘上那一本、导出；改哪一层、删哪一层说的是「这一行」，
			// 摆在行上才对得上点的到底是哪一层。以前那两颗只在选中某层时才画出来，而选中会被
			// 上下键与另一扇窗口顶掉，按下去改的常常不是眼睛看着的那一层。
			ui.Box().Style(style.Grow(1))
			// 随手记 / 思维导图 / 打开本地文件夹 / 揭开库根 / 导出：整本的事都在这一排右端。
			nw.quickNoteButton()
			nw.mindMapButton()
			nw.openLocalFolderButton()
			nw.storeFolderButton()
			// 导出贴在这一排右端：它管的是「把写的字带走」，与左边的新建与目录同属整本的事，
			// 而不属于正文那一格——那里已经有三态与保存，再挤就摸不到了。
			nw.exportMenu()
		})
		ui.Row().Style(style.NoShrink(true), style.Overflow(style.Clip), style.Align(style.Center), style.Gap(4)).Children(func() {
			box := input.TextInput(&v.Query, input.TextInputOptions{
				LeadingIcon: "search",
			}).Key("note-query")
			// 搜索那一串是普通字段：不推那一格，筛形、命中标记与两颗按钮的灰态都停在
			// 敲字之前那一帧（旧立即模式每帧重读 v.Query，如今得有人报这一声）。
			box.OnChange(func() { a.redraw() })
			box.Style(style.MinWidth(0), style.Grow(1))
			// 全部展开与全部折回贴在搜索框右端：这一排管的是「这一棵怎么看」，与树同一件事，
			// 而第一排留给「整本要做的事」。搜索态里两颗都灰着——那时 Flatten 本来就把每一层
			// 当作摊着（否则看不见命中的东西挂在哪一层），写回名单只会让人一清空搜索框就发现
			// 「我什么时候展开了这么多层」。
			expand := iconBtn("chevrons-up-down", a.tr("Expand All"), iconPlain)
			overlay.RichTooltip(expand, "", a.tr("Open every folder in this list at once."))
			expand.Disabled(func() bool { return !a.noteReady || v.Query != "" })
			expand.OnClick(func() {
				nw.foldAll(true)
			})
			collapse := iconBtn("chevrons-down-up", a.tr("Collapse All"), iconPlain)
			overlay.RichTooltip(collapse, "", a.tr("Shut every folder in this list at once."))
			collapse.Disabled(func() bool { return !a.noteReady || v.Query != "" })
			collapse.OnClick(func() {
				nw.foldAll(false)
			})
			// 来源那一挡撤了：分区那一层（@app 行）本来就摆在树顶上，「谁写的」已经由
			// 行站在哪一档说清，再放一个下拉是同一句话问两遍，还多养一份能筛空整棵的
			// 状态。这一排剩下搜索框与右边那两颗。
		})
		nw.scopeRow()
	})
}

// scopeRow 是「全部笔记 / 这台机器」那一排。露面与筛人共用 Book.scopeShown 那一个判据
// （见 tree.go）：认不出机器或库里一篇没挂机时整排不画，画出来就一定是按得动的。
//
// 它单独占一排而不是挤进搜索那一排：那一列只有 noteTreeWidth 宽，搜索框加两颗展开按钮
// 已经到头了，再塞一个机器名就摸不到右边那几个。
func (nw *Window) scopeRow() {
	a := nw.a
	v := &nw.view
	if !a.scopeShown() {
		return
	}
	scope := 0
	if v.Scope == noteScopeHost {
		scope = 1
	}
	ui.Row().Key("note-scope-row").Style(style.NoShrink(true), style.Overflow(style.Clip), style.Align(style.Center), style.Gap(4)).Children(func() {
		segmented(&scope, func() {
			v.Scope = noteScopeAll
			if scope == 1 {
				v.Scope = noteScopeHost
			}
			nw.viewChanged()
		}, a.tr("All Notes"), a.tr("This Machine"))
		// 那一挡认的是「从哪儿进来的」那台机器，所以把名字标出来：一扇不属于任何
		// 台账行的窗口说「这台机器」，不说清楚是哪台就等于没说。
		if v.Scope == noteScopeHost {
			badge(a.host().DisplayName(), display.BadgeOptions{Variant: display.BadgeNeutral})
		}
	})
}

// noteBody 是正文那一格：标题、命令那一排、三态与内容。
func (nw *Window) noteBody(d *noteDraft) {
	a := nw.a
	v := &nw.view
	if _, ok := a.noteLib.NoteByID(v.Selected); !ok {
		// 一篇都没选中时这一排也得在：正文那一格此时只画空状态，折不折那一颗要是跟着它
		// 一起不画，目录折起来 + 没有选中的篇就是一扇单向门——连把目录叫回来的按钮都没了。
		ui.Row().Style(style.NoShrink(true), style.Overflow(style.Clip), style.Align(style.Center), style.Gap(4)).Children(func() {
			nw.asideToggle()
		})
		empty(emptyProps{
			icon:  "notebook-text",
			title: a.tr("No Note Selected"),
			desc:  a.tr("Pick one on the left, or write a new one."),
			page:  true,
		})
		return
	}
	// d 是 notesView 那一头取的，而它在这一帧里可能已经慢了一拍：左边那一排的按钮——
	// 新建一篇、树上点一篇——改 view.Selected 就发生在这一帧的闭包里，而那些闭包排在正文
	// 之前。重取一次并把那一列块跟着新草稿重算：正文画的是哪一篇，块手柄与斜杠就得指着
	// 哪一篇，否则「一篇都没选中时点新建」拿的是那份 nil 草稿，标题那一行直接踩空。
	if fresh := a.noteDraftOf(v.Selected); fresh != d {
		d = fresh
		nw.applyView(d)
	}
	// 把「编辑器又动了」这一声接上：块与它们的派生、与自动保存的节拍，都靠这一趟 Effect 跟随。
	nw.followText(d)
	// OnTask/OnLink 每次画都接一遍：回调拿的是「此刻选中的那一篇」，而指针是窗口
	// 这一份 md，重复赋同一个函数没有代价。
	nw.md.OnTask = nw.noteTaskToggle
	nw.md.OnLink = nw.noteOpenLink
	// Anchor 从 1.0 起是个取值函数：View 在链接被点的那一帧自己读它并把那一标题滚到顶，
	// 不必像旧版那样再告一个 AnchorVersion 让它重查。
	nw.md.Anchor = nw.noteAnchorValue
	// 双链在送进 markdown.View 的那一份文本里已经被改写成 iotgo-note:<id>，这里只接
	// 得住那两式：认得的那一篇切过去，认不得的说一句没有、并给「就这个名字新建一篇」。
	// Preview 是鼠标停在链接上时那一张小卡（标题 + 首行摘要 + 谁引用了它）。
	nw.md.Preview = nw.noteLinkPreview
	// @3 与 #40001 那两式，加上 `4x40001` 那一带区号的写法：解析器本来就把它们读成 mention
	// 与 reference（parser.Default 带着那两位），这里只是告诉它哪些能当链接。判词在宿主的
	// note_refs.go，落点在分支自己的 deeplink.go——一个 token 算不算从站在几个分支必须说的
	// 一样，跳到哪一页不必。没接就留 nil：markdown 看得起空值，那两式就当普通文字画。
	nw.md.Resolve = a.o.Refs.Resolve
	nw.md.CodeLink = a.o.Refs.CodeLink
	// 公式：本包没带 TeX 排版器（那是 KaTeX 那一档东西，得引一个 JS 侧或纯 Go 的渲染
	// 引擎），所以画原文加一层底。这不等于排版，界面上也不装成排版：那一句说明就写在
	// 提示里，让人知道这是没排版的公式原文。
	nw.md.Math = nw.noteMath
	nw.md.InlineMath = nw.noteInlineMath
	// 解析器默认那一份收的是 $$ 与 \( 两式，单 dollar 的 $P = UI$ 要 ExtDollarMath 才算公式
	//（它认得出「$5 与 $10」那种金额写法，不会把价钱读成式子），所以这里补上那一位。
	nw.md.Extensions = parser.Default | parser.ExtDollarMath
	// 正文里那些 ![](文件名_assets/img.png) 按**这一篇所在的那一层**解析：图与 .md 平级，
	// 而 .md 如今站在 notes/<分区>/<目录链>/ 下面，拿 notes/ 当基目录就等于每张图都指到
	// 空气里（越界路径 FileImages 自己拦）。没有库根（纯单测）就不挂，那一路本来也没有
	// 盘上的图可读。
	if dir := a.noteImageDir(v.Selected); dir != "" {
		nw.md.LoadImage = markdown.FileImages(dir)
	}
	// MinWidth(0) 不是可选项：正文那一格里有命令那一排（八颗加三颗），不给它归零
	// 就会拿内容的宽度撑过窗口，右边的按钮摸都摸不到。
	ui.Column().Key("note-body-"+v.Selected).Style(style.Overflow(style.Clip), style.Height(style.Fill), style.MinHeight(0), style.MinWidth(0), style.Grow(1), style.Gap(6)).
		Children(func() {
			nw.head(d)
			nw.restoreRow(d)
			nw.missingRow()
			nw.linkRow()
			nw.tools(d.state)
			nw.sizingRow()
			ui.Row().Style(style.MinHeight(0), style.Grow(1), style.Gap(6)).Children(func() {
				nw.panes(d)
				nw.outline(d)
			})
			ui.Row().Style(style.NoShrink(true), style.Overflow(style.Clip), style.Align(style.Center), style.Gap(6)).Children(func() {
				// 那两句说的都是整篇正文（几行几字、几条断链），而打字不推 rev：留在装配那一趟
				// 里就会停在「还没打这几个字」的那一版。挂上编辑器那一格，改一版说一句。
				ui.DynamicOn(kit.Hold(func() noteTextSeen { return noteTextNow(d.state) }), func(noteTextSeen) {
					nw.noteStatus()
					nw.linkCount()
				})
			})
		})
}

// head 是标题那一行：一个输入框与钉住、删除两颗，最左边是折不折目录那一颗。
//
// 折不折那一颗为什么不摆在正文那一排里：那一排已经挤——右边那几颗（块菜单、怎么看、三态与
// 保存）都不跟着滚，再从左边抽 36 DIP 给它们，中间那串可滚的就薄得摸不着按钮（上一批就坏在
// 这一条上：滚到末尾之后，倒数第二颗被裁在容器的左沿外）。标题那一行只有一个 Grow(1) 的输入框
// 会让出这一段宽度，它自己不会塌。
func (nw *Window) head(d *noteDraft) {
	a := nw.a
	v := &nw.view
	n, _ := a.noteLib.NoteByID(v.Selected)
	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(5)).Children(func() {
		nw.asideToggle()
		box := input.TextInput(&d.title, input.TextInputOptions{}).Key("note-title")
		box.Style(style.MinWidth(0), style.Grow(1))
		pinTip := a.tr("Pin Note")
		if n.Pinned {
			pinTip = a.tr("Unpin Note")
		}
		// 钉住与否原本靠一颗的颜色说：库的 Active 把那颗染上强调色，说的是同一句话。
		// 亮态与悬停那一句都是装配期读的：写回库之后自己推一格，否则按下去什么也不变。
		toggleBtn("pin", pinTip, n.Pinned).OnClick(func() {
			a.noteSetPinned(n.ID, !n.Pinned)
			a.redraw()
		})
		iconBtn("trash", a.tr("Delete Note"), iconPlain).OnClick(func() {
			// 删一篇的答句交给弹窗（rowDialogs）而不是在标题底下摆一行危言、等第二下：正文只有
			// 一份，删掉的篇连草稿一起没，所以这一句必须有明确应答；但「第二下才算数」在按钮
			// 换了一篇之后就会指错对象（那一行还说着上一篇的事）。弹窗自己带着篇名，危险那一颗
			// 仍然是实心 + 文字，不只靠颜色。
			nw.askNote, nw.askNoteOpen = n.ID, true
			a.redraw()
		})
	})
	if a.noteMissingFile(n.ID) {
		// 盘上那一支不在了（被网盘冲突吃掉、或人在文件管理器里删了）而索引里还留着这一
		// 篇：警告条那句是整本的数，他要点开一篇才知道是不是自己这一篇。话要说在标题底下
		// 而不是正文里：正文现在还是内存里那一份，能读能写，只是没落盘。
		typography.Text(a.tr("This note has no file in the notebook folder any more."), typography.TextOptions{Color: style.Palette.Warning,
			Size: 10.5}).Style(style.Shrink(0))
	}
}

// panes 按三态画内容：只编辑、编辑与预览并排、只预览。窗口够宽，所以并排那一态是
// 左右而不是上下；上下那种留给以后真要窄窗口时再说。
//
// 两半都是图片的落点（见 noteImageDrop）：从文件管理器拖一张图过来，指的始终是「这
// 一篇」，落在编辑那一半还是预览那一半不该改结果——只预览那一态下正文同样写得进去
// （state.Insert 自己补排版），所以那一半也收。
func (nw *Window) panes(d *noteDraft) {
	a := nw.a
	v := &nw.view
	editing := func() {
		col := ui.Column().Key("note-edit-col").Style(style.Radius(4), style.Height(style.Fill), style.MinHeight(0), style.MinWidth(0), style.Grow(1))
		nw.noteImageDrop("note-edit-col", col)
		col.Children(func() {
			editor.View(d.state).AutoFocus().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
		})
	}
	previewing := func() {
		col := ui.Column().Key("note-preview-col").Style(style.Radius(4), style.Height(style.Fill), style.MinHeight(0), style.MinWidth(0), style.Grow(1))
		nw.noteImageDrop("note-preview-col", col)
		col.Children(func() {
			// TrackScroll 把位置交给窗口持有：同步滚动要读的正是这一半「能滚多少」与
			// 「已经滚了多少」，而这两个数只有容器自己量得出来——交给 ScrollArea 的 State 就够。
			// 内容必须走闭包参数：链式 Children 只能填进它外层那个 Box，滚不进内层那一路。
			layout.ScrollArea(layout.ScrollAreaOptions{
				State: nw.mdScrollState(),
				Pad:   style.Pad(theme.InsetRow.Pad()),
			}, func() {
				// 这一份文本只给看，不落盘：RenderLinks 把能解析的 [[某篇]] 换成
				// [某篇](iotgo-note:<id>)，解析不到的换成 iotgo-missing:，总之不让 "[["
				// 漏成裸文本。编辑那一半喂的还是原文——buffer 里写的就是用户写的。
				markdown.View(notes.RenderLinks(d.state.Buffer.String(), a.noteLinks), &nw.md)
			}).Key("note-md-scroll").Style(style.Grow(1), style.MinHeight(0))
		})
	}
	switch v.Mode {
	case noteModeEdit:
		editing()
	case noteModePreview:
		previewing()
	default:
		// 先对位置再画：两半读的都是上一帧量出来的数，写回去要在这一帧排版之前，
		// 否则跟随的那一半永远慢一帧。
		nw.syncScroll(d)
		// FillHeight 不是可选项：SplitPercent 是那条 Row 的直接子元素，而 Row 把子元素
		// 竖向居中，不给它高度它就按内容撑开——编辑器会量到全文那么高的视口，预览干脆
		// 不溢出，同步滚动就没有可比的量（双栏那一态整块超出窗口也是这一条）。
		layout.SplitPanePercent(&v.Percent, editing, previewing).Style(style.Grow(1), style.MinHeight(0), style.Height(style.Fill))
	}
}
