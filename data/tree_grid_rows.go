package data

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// cellPad 是内核单元格的横向内衬（tableCellStyle 的 Padding(6, 10)）。引导线与
// 缩进都从内容起点往外量，不把它算进去，整根线就会往左偏出一截。
const cellPad = 10

// treeGridView 是装配那一轮的手：它只在画一格时被叫到，跨帧的账都在模型与信号里。
// offset 是勾选列占掉的那一格，cols 是含勾选列的完整列表，两者合起来把宿主的
// cell 下标平移回它自己认得的顺序。
type treeGridView[Item any, Key comparable] struct {
	m    *treeGridModel[Item, Key]
	o    *TreeGridOptions[Item, Key]
	c    *ui.Context
	t    *ui.Theme
	cell func(item Item, col int, ctx TreeGridCell)
	root ui.Element
	cur  *ui.Signal[treeGridSpot[Key]]
	// indent 是每深一层的缩进，slot 是箭头那一格的边长，mid 是一行的中线。
	indent, slot, mid float32
	cols              []ui.TableColumn
	offset            int
	filled, grid      bool
}

// paint 画一格。内核把显示位换成声明列序再回调，所以宿主的 cell 收到的 col
// 就是它自己 cols 里的下标；勾选列不在 cols 里，那一格由件自己填。
func (v *treeGridView[Item, Key]) paint(l treeGridLine[Item, Key], col int) {
	if v.grid {
		// 线画在内容之前：后画的字压在线之上，悬停与选中的底色也不会把字盖住。
		gridEdge()
		// 撑满高度的表要封底，随行收拢的表把底边留给外框，免得叠成两道。
		if v.filled || !v.m.last(l) {
			gridFloor()
		}
	}
	switch {
	case col == 0 && v.offset > 0:
		if l.kind == treeGridRow {
			v.checkBox(l)
		}
	case col == v.offset:
		if l.kind == treeGridRow {
			v.treeCell(l)
		} else {
			v.ghost(l)
		}
	default:
		v.cell(l.item, col-v.offset, v.m.cell(l.key))
	}
}

// treeCell 画带层级的那一列：先铺引导线，再按层深垫一段空，然后是箭头与宿主的字。
// 层级本身由行的缩进与内核给的行标签说，线只是给眼睛一条走法。
func (v *treeGridView[Item, Key]) treeCell(l treeGridLine[Item, Key]) {
	if l.depth > 0 {
		v.guides(l)
		ui.Box().Style(style.Width(v.indent*float32(l.depth)), style.NoShrink(true))
	}
	if v.m.branch(l.key) {
		v.arrow(l)
	} else {
		// 叶子也占一格：不占的话，同层有枝与无枝的文字会错开半个箭头。
		ui.Box().Style(style.Width(v.slot), style.NoShrink(true))
	}
	// 深一层的标签最容易被列宽挤掉：把宿主那一格包进一根能吃剩余宽度、可以缩到零、
	// 并且单行省略的行里。文本属性按 CSS 的口径被里面的文字继承，所以不必要求
	// 宿主自己在 Text 上补一句；只管树这一列，别的列的换行归宿主定。
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Overflow(style.Clip),
		style.SingleLine(true), style.Ellipsis("…")).Children(func() {
		v.cell(l.item, 0, v.m.cell(l.key))
	})
}

// arrow 是那支随展开转过去的箭头。它只动 Expanded 与折叠账，不动光标：
// 上下与「进子行」归列表，跟 Tree 同一口径——光标移动不是折叠的事。
func (v *treeGridView[Item, Key]) arrow(l treeGridLine[Item, Key]) {
	open := func() bool { return v.o.Expanded.Has(l.key) }
	// 名字跟着开合走：同一个箭头两个时候做的是两件事，标签不能只写一侧。
	name := func() string {
		if open() {
			return fmt.Sprintf(v.o.Collapse, v.o.RowLabel(l.item))
		}
		return fmt.Sprintf(v.o.Expand, v.o.RowLabel(l.item))
	}
	b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).
		Style(style.Width(v.slot), style.Height(v.slot), style.NoShrink(true),
			style.Align(style.Center), style.Justify(style.Center), style.Radius(v.t.Radius))).Expanded(open)
	b.Children(func() { chevron(open) })
	b.OnClick(func() {
		want := !open()
		if !v.m.fold(l.key, want) {
			return
		}
		v.root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("TreeGrid", "folded", "key", l.key, "open", want)
	})
}

// guides 画这一行往上每一层的引导线：竖线走满整行，只有「这根枝到本行为止」的
// 那一段收到中线，再补一横接进箭头那一格。亮不亮看光标是不是走在同一枝下面。
func (v *treeGridView[Item, Key]) guides(l treeGridLine[Item, Key]) {
	chain := v.chain(l.key)
	next := v.m.below(l)
	for d := range chain {
		x := cellPad + v.indent*float32(d) + v.slot/2
		// 墨色读在绑定里：视口里的行是布局那一轮建出来的，不在响应式范围内，
		// 在这里直接 Get 光标既是裸读，线也不会随光标换枝而亮。
		ink := style.Dynamic(func() style.Attr { return style.Background(v.lineInk(chain, d)) })
		line := ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Left(x),
			style.Width(1), ink).AccessHidden(true)
		if next > d {
			line.Style(style.Bottom(0))
		} else {
			// 下面没有同一枝了，线就在这行的中线收口，不然它会挂进下一段去。
			line.Style(style.Height(v.mid))
		}
		if d < len(chain)-1 {
			continue
		}
		// 只有父亲那一层补一横：从竖线走到本行箭头那格的中心，正好是一个缩进位。
		ui.Box().Style(style.Position(style.Absolute), style.Left(x), style.Top(v.mid),
			style.Height(1), style.Width(v.indent), ink).AccessHidden(true)
	}
}

// lineInk 问第 d 层那根线该用哪种墨：光标走在同一枝下面才把它提成强调色。
func (v *treeGridView[Item, Key]) lineInk(chain []Key, d int) style.Color {
	spot := v.cur.Get()
	if spot.kind != treeGridRow {
		return style.Palette.Border
	}
	hot := v.chain(spot.key)
	if d < len(hot) && hot[d] == chain[d] {
		return style.Palette.Accent
	}
	return style.Palette.Border
}

// chain 从根往下数到 k 的父亲：引导线按层问「这根线是不是光标那一枝的」，
// 本行自己那一格不归线管，归箭头。表是摊平时记的，这里只顺着父亲往上爬。
func (v *treeGridView[Item, Key]) chain(k Key) []Key {
	var out []Key
	for {
		p, ok := v.m.parent[k]
		if !ok {
			break
		}
		out = append(out, p)
		k = p
	}
	slices.Reverse(out)
	return out
}

// checkBox 是一行的三态框。状态住在宿主的集合里，所以框那份是镜像出来的：
// 别人勾了它的孩子，它的减号与父行的勾选都得自己长回来。
func (v *treeGridView[Item, Key]) checkBox(l treeGridLine[Item, Key]) {
	on := mirror(func() bool { return v.o.Selected.Has(l.key) })
	triBox(v.o.RowLabel(l.item), on, func() bool { return v.m.mixed(l.key) }).OnChange(func() {
		v.m.pick(l.key, on.Get())
		v.root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("TreeGrid", "checked", "key", l.key, "on", on.Get())
		if v.o.Checked != nil {
			v.o.Checked()
		}
	})
}

// ghost 是挂在父行下面的那两条：正在取子给一只旋转框，取失败给一句说明加一个
// 重试。它们占的也是树那一列，所以缩进照行，好让人看出这是谁的子。
func (v *treeGridView[Item, Key]) ghost(l treeGridLine[Item, Key]) {
	if l.depth > 0 {
		ui.Box().Style(style.Width(v.indent*float32(l.depth)), style.NoShrink(true))
	}
	slot := ui.Box().Style(style.Width(v.slot), style.NoShrink(true),
		style.Align(style.Center), style.Justify(style.Center))
	slot.Children(func() {
		if l.kind == treeGridBusy {
			feedback.Spinner(v.o.Loading, feedback.SpinnerOptions{Size: feedback.SpinSmall})
			return
		}
		// 图标是装饰：紧挨着的就是那句失败说明，屏幕阅读器读它，读不到第二份。
		ui.Icon(icon.Must("triangle-alert")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).
			Style(style.TextColor(style.Palette.Warning)).AccessHidden(true)
	})
	if l.kind == treeGridBusy {
		kit.Muted(v.o.Loading)
		return
	}
	kit.Muted(v.o.Failed)
	b := kit.Press(ui.ButtonBase().Label(v.o.Retry).Tooltip(v.o.Retry).
		Style(style.Gap(v.t.Space(1)), style.Align(style.Center), style.Radius(v.t.Radius)))
	b.Children(func() {
		ui.Icon(icon.Must("rotate-ccw")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).
			Style(style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
		ui.Text(v.o.Retry).Style(style.FontSize(v.t.Rem(0.8)))
	})
	b.OnClick(func() {
		v.m.retry(l.key)
		v.root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("TreeGrid", "retrying", "key", l.key)
	})
}

// header 往内核建好的表头格里添东西：勾选列那一格放全选，树那一列放折叠全部。
// 它只能往已经建好的格子里加，所以必须紧跟在 ui.Table 之后调；col 是声明列序。
func (v *treeGridView[Item, Key]) header(cell ui.Element, col int) {
	if v.grid {
		// 表头的竖线得单独补：正文的线是 paint 画的，表头却由内核装配。
		gridEdge()
	}
	switch {
	case col == 0 && v.offset > 0:
		v.selectAll()
	case col == v.offset:
		v.foldAll()
	}
}

// selectAll 是表头那颗全选框：每一根都在集合里才算勾，集合非空又没全就半勾。
func (v *treeGridView[Item, Key]) selectAll() {
	every := func() bool {
		// 现读根行而不是翻上一趟摊平的那一份：根换了一轮，表头那颗得认得新根，
		// 否则它按旧账说「全勾了」，而屏幕上已经不是那几行。
		roots := v.m.read()
		if len(roots) == 0 {
			return false
		}
		for _, root := range roots {
			if !v.o.Selected.Has(v.m.key(root)) {
				return false
			}
		}
		return true
	}
	on := mirror(every)
	triBox(v.o.SelectAll, on, func() bool { return !every() && v.o.Selected.Len() > 0 }).OnChange(func() {
		v.m.toggleAll()
		v.root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("TreeGrid", "checked all", "on", on.Get())
		if v.o.Checked != nil {
			v.o.Checked()
		}
	})
}

// foldAll 一次摊开或合上每一枝。图标问的是「是不是全都开了」，所以它既跟着
// Expanded 走，也跟着取子回来的那些新枝走——那些是账本变了，不是开合变了。
func (v *treeGridView[Item, Key]) foldAll() {
	open := func() bool {
		_ = v.m.ver.Get()
		return v.m.everyOpen()
	}
	b := kit.Press(ui.ButtonBase().Label(v.o.ExpandAll).Tooltip(v.o.ExpandAll).
		Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(v.t.Radius)))
	b.Children(func() {
		ui.Icon(func() *ui.SVG {
			if open() {
				return icon.Must("chevrons-down-up")
			}
			return icon.Must("chevrons-up-down")
		}).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).
			Style(style.TextColor(style.Palette.TextMuted))
	})
	b.OnClick(func() {
		want := v.m.toggleOpenAll()
		v.root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("TreeGrid", "folded all", "open", want)
	})
}

// footer 是行区下面那一条：勾着的行由宿主的 Summary 说成一句话，右边一颗清空。
// 两句都在绑定里——勾选住在宿主的集合里，装配时读一次的话，勾完那句汇总不会动。
func (v *treeGridView[Item, Key]) footer() {
	ui.Row().Style(style.Gap(v.t.Space(3)), style.Align(style.Center),
		style.BorderWidth(1, 0, 0, 0), style.BorderColor(style.Palette.Border),
		style.Padding(theme.InsetBar.Pad())).Children(func() {
		ui.Text(func() string { return v.o.Summary(v.m.shown()) }).
			Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
				style.TextColor(style.Palette.TextMuted), style.FontSize(v.t.Rem(0.8)))
		// 橡皮擦而不是垃圾桶：这一颗只把当前的勾选撤掉，不删宿主存的任何东西。
		b := button.Button(v.o.Reset, button.ButtonOptions{
			Variant:  button.ButtonQuiet,
			Icon:     "eraser",
			Dense:    true,
			Disabled: func() bool { return v.o.Selected.Len() == 0 },
		})
		b.OnClick(func() {
			if v.o.Selected.PeekLen() == 0 {
				return
			}
			v.o.Selected.Clear()
			v.root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("TreeGrid", "selection reset")
			if v.o.Checked != nil {
				v.o.Checked()
			}
		})
	})
}

// name 是一行的无障碍名：加载与失败那两条报自己的状态，其余交给宿主的 RowLabel。
func (v *treeGridView[Item, Key]) name(l treeGridLine[Item, Key]) string {
	switch l.kind {
	case treeGridBusy:
		return v.o.Loading
	case treeGridFault:
		return v.o.Failed
	}
	return v.o.RowLabel(l.item)
}
