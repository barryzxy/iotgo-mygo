package notebook

import (
	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// noteToolRuns 是笔记正文上面那一排摊开的命令。为什么不是远端文件那一排：那一排讲的是
// 「读别人的配置」（行注释、跳转行），笔记讲的是「整理自己写的字」——排序、去重、
// 清行尾空白这三条在记主机清单与命令笔记时是真会按的，而行注释对 markdown 没意义。
// 键位仍从内核自己的默认键表反查（editorKeyHint），不抄字面量。
// noteTool 是笔记本自带工具条上那一个命令按钮：不借 issh 远端文件编辑器那一套
// editorTool（那一头属于 SSH 文件编辑，本项目没有），这里只记内核编辑器已有的一条命令。
type noteTool struct {
	id    string
	icon  string
	cmd   editor.Command
	label string // i18n key：按钮的名
	note  string // i18n key：提示里说这一步在做什么
}

func noteToolRuns() []noteTool {
	return []noteTool{
		{"find", "search", editor.Find, "Find in the Note", "Look through what is written here"},
		{"replace", "replace", editor.FindReplace, "Replace in the Note", "Look through it and write over what is found"},
		{"wrap", "text-wrap", editor.ToggleSoftWrap, "Toggle Soft Wrap", "Bend a long line at the edge instead of scrolling sideways"},
		{"sort", "arrow-up-a-z", editor.SortLines, "Sort Lines", "Put the chosen lines in order"},
		{"unique", "copy-x", editor.UniqueLines, "Unique Lines", "Drop the lines the selection already has"},
		{"trim", "eraser", editor.TrimTrailingWhitespace, "Trim Trailing Space", "Take the spaces off the ends of lines"},
		{"undo", "undo", editor.Undo, "Undo", "Take back what was typed"},
		{"redo", "redo", editor.Redo, "Redo", "Put it back"},
	}
}

// noteSegmented 是自带的一小段分段选择：不借 issh 的 segmentedRow（那是那一版顶栏与
// 远程编辑器共用的封装，本项目没有）。按项目硬规矩包进自己的 ui.Row，选中那颗用
// Primary、其余用 Ghost；点了哪颗就写回 *sel 并把变更交给 changed——1.0 的视图只
// 装配一轮，「这一帧被切了」那个 bool 等不到人回头看。重画由 changed 约到下一轮，
// 否则包着这一行的块会在回调还在跑时就拆掉自己。
func noteSegmented(key string, sel *int, changed func(), labels ...string) {
	ui.Row().Key(key).Style(style.NoShrink(true), style.Overflow(style.Clip), style.Align(style.Center), style.Gap(4)).Children(func() {
		for i, one := range labels {
			variant := button.ButtonGhost
			if *sel == i {
				variant = button.ButtonSolid
			}
			idx := i
			textBtn(one, variant).OnClick(func() {
				if *sel == idx {
					return
				}
				*sel = idx
				if changed != nil {
					changed()
				}
			})
		}
	})
}

// tools 是正文上面那一排：格式与命令在左边那一段（宽不够就横向滚），块菜单、怎么看、
// 三态与保存在右端。
//
// 为什么右端那几颗不跟着一起滚：三态与保存是「这一篇现在怎么样」，它们在窗口窄的时候
// 也得在原地——上一批坏过的那一条就是单向门：撤掉一排人就再也切不回编辑那一态。
//
// 只预览那一态把命令整排灰掉而不是撤掉：三态与保存就贴在这一排的右端，撤掉整排就又
// 成了一次单向门；而 Run 在没画出来的编辑器上什么也不做，灰掉的按钮比看不见的按钮说得清。
func (nw *Window) tools(st *editor.State) {
	// 自带的那一排命令：不借 issh 远端文件编辑器那一套 editorToolRow（那一头属于 SSH
	// 文件编辑，本项目没有），按同一形状把命令一颗颗摆出来，右端贴三态与保存。
	a := nw.a
	p := nw.ink()
	disabled := nw.view.Mode == noteModePreview
	// 这一排取 InsetChip 而不是工具条惯用的 InsetBar：按钮的脸就是这一排的全部高度，
	// 上下各再多三 DIP 就把右边的三态与保存顶出窗口（.Clip() 会把越界的那颗裁到看不见，
	// 实测「Code Block 点不着」）。
	ui.Row().Key("notes-tools").Style(style.Padding(theme.InsetChip.Pad()), style.Background(p.sidebar), style.BorderColor(p.hairline), style.BorderWidth(1), style.NoShrink(true), style.Overflow(style.Clip), style.Align(style.Center), style.Gap(4)).Children(func() {
		// 左边这一大串是「对这一篇写什么」：格式那一排与命令那一排合成了一条，两条之
		// 间不再隔一行正文。宽不够就整串横向滚，而不是裁掉右边那几个：被裁掉的按钮看上去
		// 像没这功能，而滚一下就到（左边那棵目录折起来还能多要两百多 DIP，见 toolbar）。
		// 横向滚动交给 layout.ScrollArea：它除了把偏移存进宿主持有的 State，还把
		// 滚轮那一竖拨到横向上（窄窗口里鼠标在这排上滚滚轮本应滑得动），并在两端
		// 渐出一层边阴影提示还有得滚。内容必须走第三个参数，链式 .Children 只会填
		// 进它返回的外层 Box（见 outline 那一段）。按钮脸就是这一排的高度，
		// 居中对齐与不居中同一个位置，因此不再补 AlignItems。
		layout.ScrollArea(layout.ScrollAreaOptions{
			Horizontal: true,
			Gap:        4,
			State:      nw.toolsScrollState(),
		}, func() {
			nw.formatGroup(st, disabled)
			formatGap(p, "tools")
			for _, one := range noteToolRuns() {
				if one.id == "undo" || one.id == "redo" {
					continue // 格式那一串开头已经有这两颗，一条里不出现两次
				}
				btn := iconBtn(one.icon, a.tr(one.label), iconCompact)
				btn.Disabled(disabled)
				overlay.RichTooltip(btn, "", a.tr(one.note))
				btn.OnClick(func() {
					if st != nil {
						st.Run(one.cmd)
					}
				})
			}
		}).Key("notes-tool-scroll").Style(style.Grow(1), style.MinWidth(0))
		nw.blockMenu(st, nw.blocks)
		nw.viewToggles()
		nw.modeSwitch()
		nw.saveButton()
	})
}

// viewToggles 是那一排右端那三颗：大纲开关、专注开关、字号行宽那一挡。它们改的都是「这一
// 格怎么看」，与旁边的三态同一类，所以贴在一起而不是另起一行；而除了开关，它们都进
// settings（View）——一台机器上改了字号，下一次开窗口还是那一个。
func (nw *Window) viewToggles() {
	a := nw.a
	v := &nw.view
	// 一颗开关亮不亮交给 appToggleIcon：它把「已开」画成强调色，不必再自己算颜色——
	// 旧写法先算色再建按钮，为的是同一个 key 在一帧里只能给一个元素。
	outline := toggleBtn("list-tree", a.tr("Outline"), v.outline())
	overlay.RichTooltip(outline, "", a.tr("Show the headings of this note on the right, and jump with one click."))
	outline.OnClick(func() {
		v.NoOutline = !v.NoOutline
		nw.viewChanged()
	})
	focus := toggleBtn("scan-eye", a.tr("Focus Mode"), v.Focus)
	overlay.RichTooltip(focus, "", a.tr("Light up only the block you are writing."))
	focus.OnClick(func() {
		v.Focus = !v.Focus
		nw.viewChanged()
	})
	sizing := toggleBtn("zoom-in", a.tr("Font Size"), nw.sizing)
	overlay.RichTooltip(sizing, "", a.tr("Set how large the text is and how long a line it may make."))
	sizing.OnClick(func() {
		nw.sizing = !nw.sizing
		a.redraw()
	})
}

// sizingRow 是那一颗开关开出来的矮排：字号与行宽两个下拉。
//
// 为什么不在命令那一排里直接摆两个下拉：那一排已经有八颗命令、三态与保存，900 DIP 宽
// 的窗口里实测会把最右边那几颗挤到窗口外面去（插图那两颗就摸不到了）。而这一挡一周调
// 不了一次，藏一颗按钮后面比常年占着两百 DIP 合适。
//
// 用 chooseFixed 而不是拖栏：一挡一档能写进 settings、也能在另一种语言里说得清，而一个
// 拖栏拖出来的任意数只会让人调不到自己习惯的那一档。
func (nw *Window) sizingRow() {
	if !nw.sizing {
		return
	}
	a := nw.a
	v := &nw.view
	p := nw.ink()
	// 与 tools 同一排形状，也就同一档：这一排浮在正文下面，抬高半档就吃掉编辑器两行。
	ui.Row().Key("note-sizing").Style(style.Padding(theme.InsetChip.Pad()), style.Background(p.sidebar), style.BorderColor(p.hairline), style.BorderWidth(1), style.NoShrink(true), style.Overflow(style.Clip), style.Align(style.Center), style.Gap(8)).Children(func() {
		sizes := []int{-2, -1, 0, 1, 2, 3, 4}
		delta := v.FontDelta
		chooseFixed(a.tr("Font Size"), 110, &delta, sizes, func(one int) string {
			switch {
			case one < 0:
				return a.trf("%d smaller", -one)
			case one > 0:
				return a.trf("%d larger", one)
			default:
				return a.tr("Default")
			}
		}, func() {
			v.FontDelta = delta
			nw.viewChanged()
		})
		widths := []int{0, 60, 80, 100, 120}
		width := v.Width
		chooseFixed(a.tr("Reading Width"), 120, &width, widths, func(one int) string {
			if one == 0 {
				return a.tr("Any width")
			}
			return a.trf("%d characters", one)
		}, func() {
			v.Width = width
			nw.viewChanged()
		})
		typography.Text(a.tr("Only the width of the text, not of the window."), typography.TextOptions{Color: p.faint,
			Size: 10.5}).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis(dash))
	})
}

// modeSwitch 是「这一格怎么看」那一挡。它贴在命令那一排的右端而不是另起一行：它改的
// 是旁边两半的画法，与那一排同属「对正文做什么」，而另起一行就要多占一行的垂直高度。
func (nw *Window) modeSwitch() {
	a := nw.a
	mode := nw.view.Mode
	noteSegmented("note-mode", &mode, func() {
		// 切态先过闸门。三种里只有「只预览」不再画编辑器，而 debounce 那一条路是靠
		// 帧时钟走的：那一态没人打字，版本号不再变，于是最后几句可能一直停在草稿里。
		// 存不进去就不切，否则人以为这一篇已经落了盘。
		if mode != nw.view.Mode && !a.noteFlush(nw.view.Selected) {
			return
		}
		nw.view.Mode = mode
		nw.viewChanged()
	}, a.tr("Edit"), a.tr("Split"), a.tr("Preview"))
}

// saveButton 是「现在就存」那一颗：打字时走 debounce，切走与关窗前走闸门，这一颗负
// 责的是人不想等的那一下。存不进去的话术由 notesWrite 说（就是树上面那条警告），
// 这里只管按下去。没东西可存时灰掉，与连接设置里那颗保存同一个规矩。
func (nw *Window) saveButton() {
	a := nw.a
	sv := iconBtn("save", a.tr("Save Note"), iconPlain)
	sv.Disabled(!a.noteDraftDirty(nw.view.Selected))
	sv.OnClick(func() {
		a.noteFlush(nw.view.Selected)
		a.redraw()
	})
}

// create 新建一篇并选中它。先过闸门：切走这一篇要先把它的正文落下去，
// 存不进去就不新建——两个 surface 各留一份没存的草稿是这个功能最不能坏的地方。
func (nw *Window) create() {
	a := nw.a
	v := &nw.view
	if !a.noteFlush(v.Selected) {
		return
	}
	id := a.noteNew(v)
	if id == "" {
		return
	}
	// 这里不清 askNote：删哪一篇的答句在弹窗里，弹窗是整幅蒙层，答完之前到不了这一颗按钮。
	nw.viewChanged()
}
