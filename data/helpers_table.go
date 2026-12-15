package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// columns 校验表格列：标题非空，宽度有限。
func columns(component, label string, cols []Column) {
	if label == "" || len(cols) == 0 {
		panic(fmt.Sprintf("data: %s %q needs columns", component, label))
	}
	seen := map[string]bool{}
	for _, col := range cols {
		if col.Title == "" || col.Width < 0 || !finite(col.Width) {
			panic(fmt.Sprintf("data: %s %q columns need titles and finite widths", component, label))
		}
		id := col.sortKey()
		if seen[id] {
			panic(fmt.Sprintf("data: %s %q columns need distinct sort keys", component, label))
		}
		seen[id] = true
	}
}

// line 在 lead 之后排布一行单元格；dens 非空时用其行高，否则用主题默认行内边距。
func line(e ui.Element, cols []Column, lead func(), cell func(col int), dens ...*Density) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	pad := theme.InsetRow.Pad()
	if len(dens) > 0 && dens[0] != nil {
		pad = dens[0].Pad(t)
	}
	return e.Style(style.Width(style.Fill)).Style(style.Gap(t.Space(3))).Style(style.Align(style.Center)).Style(style.Padding(pad)).Children(func() {
		if lead != nil {
			lead()
		}
		for i, col := range cols {
			box := ui.Row().Style(style.Align(style.Center)).Key(i)
			if col.Width > 0 {
				box.Style(style.Width(col.Width)).Style(style.Shrink(0))
			} else {
				box.Style(style.Grow(1))
			}
			if col.End {
				box.Style(style.Justify(style.End))
			}
			box.Children(func() { cell(i) })
		}
	})
}

// frame 是带边框的表格外壳。
func frame(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Role(ui.RoleGroup).Label(label)
}

// gridEdge 画一个单元格右缘的细线。线贴的是单元格的边而不是文字：内核给单元格
// 加了十 DIP 横向内衬，而绝对定位按父元素的 padding box 算（见 style.Position
// 的文档：from the parent's edges inside its border），所以线正好落在列与列的
// 交界上，不会缩进成一截悬空的短线。表头与正文共用同一套列几何，两边的竖线
// 因此接得上。装饰线不进无障碍树，与内核自己那根拖宽的边同口径。
func gridEdge() {
	ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Bottom(0),
		style.InsetEnd(0), style.Width(1), style.Background(style.Palette.Border)).AccessHidden(true)
}

// gridFloor 画一个单元格底缘的细线，同 gridEdge 贴着边而不是贴着字。表头下的
// 通栏线由内核画（tableLineStyle），所以只在行上补这一条；要不要给最后一行画
// 得看表的底边归谁管，见 GridTableOptions.Grid。
func gridFloor() {
	ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Right(0),
		style.Bottom(0), style.Height(1), style.Background(style.Palette.Border)).AccessHidden(true)
}

// hovered 悬停着色；lit 在选中时点亮。lit 每帧再读，因 1.0 视图只装配一次。
// nil 表示只靠悬停。
func hovered(lit func() bool) ui.Element {
	r := ui.Row()
	rHot := kit.
		Hover(r)

	tint := ui.AnimateColorTo(func() style.Color {
		if lit != nil && lit() {
			return style.Palette.Accent.Alpha(0.1)
		}
		return style.Palette.SurfaceHover.Alpha(unit(rHot.Get()))
	}, ui.Snappy)
	return r.Style(style.Background(tint.Get))
}

// head 画列标题；sort 非空时可点排序。onSorted 在写入新顺序后回调（可 nil）。
func head(root ui.Element, component string, cols []Column, sort *ui.SortOrder, lead func(), onSorted func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 排序住在宿主的指针里，而视图只装配一轮：把它映成信号，表头的箭头才跟得上
	// 换列与转向（host 每帧轮询宿主那一头，点击写的也回落到指针）。
	var so *ui.Signal[ui.SortOrder]
	if sort != nil {
		so = host(sort)
	}
	line(ui.Row().Style(style.Background(style.Palette.Surface)), cols, lead, func(i int) {
		col := cols[i]
		title := col.Title
		key := col.sortKey()
		if so == nil || !col.canSort() {
			kit.Muted(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.8)), style.SingleLine(true))
			return
		}
		// on 在绘制箭头时再读当前排序列。
		on := func() bool { return so.Get().Column == key }
		b := kit.Press(ui.ButtonBase().Label(title).Style(style.Gap(t.Space(1)), style.Align(style.Center), style.Radius(t.Radius)))
		b.Children(func() {
			ui.Text(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
			arrow := ui.Icon(icon.Must("arrow-up")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted))
			// 转向与淡入交给绘制期动画：两个读数闭包现问 so，换列与转向都会重新补间。
			arrow.Style(style.Rotate(ui.AnimateTo(func() float32 { return 180 * unit(on() && so.Get().Descending) }, ui.Snappy).Get)).
				Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return 0.25 + 0.75*unit(on()) }, ui.Snappy)))
		})
		b.OnClick(func() {
			*sort = ui.SortOrder{Column: key, Descending: sort.Column == key && !sort.Descending}
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log(component, "sorted", "column", i, "descending", sort.Descending)
			if onSorted != nil {
				onSorted()
			}
		})
	})
}

// height 取 h；零则用默认高度。
func height(h float32) float32 {
	c := ui.Current()
	if h < 0 || !finite(h) {
		panic("data: Height must be finite and not negative")
	}
	if h == 0 {
		// 默认高在装配那一眼量一次就用，包进 Untrack 是说清这里不打算订阅主题。
		return ui.Untrack(c.Theme).Space(80)
	}
	return h
}

// letters 把列下标写成 A、B、…、AA。
func letters(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}

// bar 是按 frac 填充的进度条，带入场生长。
func bar(label string, frac float32, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	rad := t.Space(0.75)
	track := ui.Box().Style(style.Grow(1), style.Height(t.Space(1.5)), style.Radius(rad), style.Background(style.Palette.Border), style.Overflow(style.Clip)).
		Role(ui.RoleProgress).Label(label).Range(0, 1, float64(frac))
	return track.Children(func() {
		fill := ui.Box().Style(style.Position(style.Absolute), style.InsetStart(0), style.Top(0), style.Bottom(0), style.Radius(rad))
		// 1.0 的关键帧属于值不属于元素：做一次，读出来的每一帧都跟着走，
		// 宽度按它和目标的补间合成，栏就从空长到 frac。frac 与 ink 都是按值递进来的，
		// 所以留着 grow 那条入场就够：再套一层常数目标的补间，每帧只重造一个终值。
		grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		fill.Style(style.Background(ink)).
			Style(style.Width(func() style.Length { return style.Percent(100 * grow.Get() * frac) }))
	})
}

// body 建 n 行：h>0 定高滚动，h<0 吃满父布局虚拟化，h==0 全部展开。
// p 是列表回传的选行/激活；普通列可不传选行。
func body(root ui.Element, n int, h float32, p picks, row func(i int)) {
	if h != 0 {
		if h > 0 {
			root.Style(style.Height(h))
		}
		// 列表只建视口内的行；选行与按键由列表自己管。
		l := ui.List(index(n), func(i int) int { return i }, func(i int, _ ui.ListRow) { row(i) }).Style(style.Width(style.Fill), style.Grow(1))
		if h < 0 {
			l.Style(style.MinHeight(0))
		}
		if p.chosen != nil {
			l.Select(p.chosen)
		}
		if p.activate != nil {
			l.OnActivate(p.activate)
		}
		return
	}
	// 不定高时整列画出每一行，避免未测高被裁切。
	ui.Column().Style(style.Width(style.Fill)).Children(func() {
		for i := range n {
			ui.Column().Key(i).Style(style.Width(style.Fill)).Children(func() { row(i) })
		}
	})
}

// rowsIn 与 body 类似，但行由组件自己算出；键跟着行走，折叠/挪位不丢位置。
func rowsIn[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, h float32, row func(T)) {
	if h != 0 {
		l := ui.List(items, key, func(it T, _ ui.ListRow) { row(it) })
		if h > 0 {
			l.Style(style.Height(h))
		} else {
			l.Style(style.Grow(1), style.MinHeight(0))
		}
		return
	}
	ui.Column().Style(style.Width(style.Fill)).Children(func() {
		ui.For(items, key, func(it T) {
			ui.Column().Style(style.Width(style.Fill)).Children(func() { row(it) })
		})
	})
}

// index 按行数生成列表键（下标即身份）。
func index(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// tableHeight 把 Height/Fill 收成 body 用的 h：Fill 且 Height 为零时为 -1。
func tableHeight(height float32, fill bool) float32 {
	if fill && height == 0 {
		return -1
	}
	return height
}
