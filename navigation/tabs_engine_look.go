package navigation

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// scale 映射tabSize to a theme spacing factor。
func (cfg tabsConfig) scale() float32 {
	switch cfg.size {
	case sizeSmall:
		return .85
	case sizeLarge:
		return 1.2
	default:
		return 1
	}
}

// tabPaintItem 样式化one tab. The mark, colour and card border all read the。
// shadow signal, so the look follows a selection without 标签条 rebuilding。
// hot 由 drawTabs 接好传进来：OnHover 只有一个槽位，关闭叉叉的显隐也读它。
func tabPaintItem(tab ui.Element, i int, st *tabsState, cfg tabsConfig, hot *ui.Signal[bool]) {
	t := ui.Untrack(ui.Current().Theme)
	on := func() bool { return st.shadow.Get() == i }
	color := func() s.Color {
		if on() {
			if cfg.look == lookLine || cfg.look == lookBar {
				return s.Palette.Accent
			}
			return s.Palette.Text
		}
		return s.Palette.TextMuted
	}
	background := func() s.Color {
		if !on() {
			return s.Color{}
		}
		if cfg.look == lookCard {
			return s.Palette.Surface
		}
		if cfg.noSlide || cfg.flow == flowWrap {
			switch cfg.look {
			case lookSegment:
				return s.Palette.Surface
			case lookHighlight:
				return s.Palette.Text.Alpha(.08)
			}
		}
		return s.Color{}
	}
	// 非当前标签悬停仍会略抬起底色。
	lift := func() s.Color {
		if hot.Get() && !on() {
			return s.Palette.Text.Alpha(.05)
		}
		return background()
	}
	tab.Style(s.Background(lift), s.TextColor(color), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
	if cfg.look == lookCard {
		border := func() s.Color {
			if on() {
				return s.Palette.Accent
			}
			return s.Palette.Border
		}
		tab.Style(s.BorderWidth(1), s.BorderColor(border))
	}
	if (cfg.noSlide || cfg.flow == flowWrap) && (cfg.look == lookLine || cfg.look == lookBar) {
		thickness := t.Space(.5)
		tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if on() {
				p.Fill(tabEdge(r, cfg.axis, thickness), s.Palette.Accent, thickness/2)
			}
		})
	}
	if cfg.tabStyle != nil {
		cfg.tabStyle(tab, i, i == st.shadow.Peek())
	}
}

// tabPaintEdge slides the indicator between items. It 只跑一趟 but paints from。
// a DrawOver that 跟随 shadow signal, easing the box toward the tab now。
// chosen with a handful of 动画标量。
func tabPaintEdge(list ui.Element, tabs []ui.Element, st *tabsState, cfg tabsConfig) {
	c := ui.Current()
	if cfg.look == lookCard || cfg.noSlide || cfg.flow == flowWrap {
		return
	}
	a := ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}
	xa, ya, wa, ha := ui.NewAnimated(0, a), ui.NewAnimated(0, a), ui.NewAnimated(0, a), ui.NewAnimated(0, a)
	// 首帧有布局后 Jump 到位：标量从 0 起再 Set 会从左上角飞进选中项，
	// 页签条被 DynamicOn 拆掉重装时尤其明显（宿主换传输/换页 bump 就会撞上）。
	seeded := false
	t := ui.Untrack(c.Theme)
	ink, radius := s.Palette.Text.Alpha(.08), t.Radius
	if cfg.look == lookSegment {
		ink = s.Palette.Surface
	}
	line := cfg.look == lookLine || cfg.look == lookBar
	if line {
		ink = s.Palette.Accent
	}
	thickness, inset := t.Space(.5), float32(0)
	if cfg.look == lookBar {
		inset = t.Space(2)
	}
	// target 是the chosen tab's box relative to the list, or false before it has。
	// a layout; the 动画标量 hold the box while it glides。
	target := func() (ui.Rect, bool) {
		at := st.shadow.Peek()
		if at < 0 || at >= len(tabs) {
			return ui.Rect{}, false
		}
		lr, ar := list.LayoutBounds(), tabs[at].LayoutBounds()
		if ar.W <= 0 || ar.H <= 0 || lr.W <= 0 || lr.H <= 0 {
			return ui.Rect{}, false
		}
		return ui.Rect{X: ar.X - lr.X, Y: ar.Y - lr.Y, W: ar.W, H: ar.H}, true
	}
	chase := func(tr ui.Rect) {
		if !seeded {
			xa.Jump(tr.X)
			ya.Jump(tr.Y)
			wa.Jump(tr.W)
			ha.Jump(tr.H)
			seeded = true
			return
		}
		xa.Set(tr.X)
		ya.Set(tr.Y)
		wa.Set(tr.W)
		ha.Set(tr.H)
	}
	// 标签条 eases on four animated scalars, and a Draw does not follow。
	// what it 读取: this effect 读取 the 所选 标签 and the 标量 and。
	// 说明：asks for the repaint that paints the box where they have it。
	ui.Effect(func() {
		st.shadow.Get()
		xa.Get()
		ya.Get()
		wa.Get()
		ha.Get()
		list.Repaint()
	})
	if !line {
		list.Draw(func(p *ui.Painter, r ui.Rect) {
			tr, ok := target()
			if !ok {
				return
			}
			chase(tr)
			p.Fill(ui.Rect{X: r.X + xa.Peek(), Y: r.Y + ya.Peek(), W: wa.Peek(), H: ha.Peek()}, ink, radius)
		})
		return
	}
	list.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tr, ok := target()
		if !ok {
			return
		}
		chase(tr)
		bar := tabEdge(ui.Rect{X: r.X + xa.Peek(), Y: r.Y + ya.Peek(), W: wa.Peek(), H: ha.Peek()}, cfg.axis, thickness)
		if cfg.axis == axisLeft || cfg.axis == axisRight {
			bar.Y += inset
			bar.H = max(0, bar.H-2*inset)
		} else {
			bar.X += inset
			bar.W = max(0, bar.W-2*inset)
		}
		p.Fill(bar, ink, thickness/2)
	})
}

// tabEdge places 标签条 on the content-facing edge。
func tabEdge(r ui.Rect, axis tabAxis, thickness float32) ui.Rect {
	switch axis {
	case axisBottom:
		r.H = thickness
	case axisLeft:
		r.X += r.W - thickness
		r.W = thickness
	case axisRight:
		r.W = thickness
	default:
		r.Y += r.H - thickness
		r.H = thickness
	}
	return r
}

// 说明：tabPlaceClose parks a button over its slot. A reactive style func re-runs only。
// when a signal it 读取 移动, and LayoutBounds is not a signal — 读取。
// cold it is the 空 pre-布局 box, which hid the 按钮 forever。
// slot.Size() is the one signal that 触发 once the slot has been laid out,。
// and the 滚动状态 fires as the strip slides; subscribing to both makes。
// 说明：the offset read live bounds and un-hide the button the frame the slot。
// 说明：gains size。
func tabPlaceClose(button, slot, list ui.Element, scroll *ui.ScrollState) {
	size := slot.Size()
	offset := func() ui.Rect {
		size.Get()
		if scroll != nil {
			scroll.X()
			scroll.Y()
		}
		return slot.LayoutBounds()
	}
	button.Style(
		s.Position(s.Absolute),
		s.Left(func() float32 { return offset().X - list.LayoutBounds().X }),
		s.Top(func() float32 { return offset().Y - list.LayoutBounds().Y }),
	).Hidden(func() bool {
		r := size.Get()
		return r.Width <= 0 || r.Height <= 0
	})
}

// tabSymbol 选择a operation glyph。
type tabSymbol uint8

const (
	tabCloseSym tabSymbol = iota
	tabAddSym
	tabMoreSym
)

// icon 是字形对应的 lucide kebab 名，与设计系统其余按钮同源。
func (sym tabSymbol) icon() string {
	switch sym {
	case tabAddSym:
		return "plus"
	case tabMoreSym:
		return "ellipsis"
	default:
		return "x"
	}
}

// tabOperationSize 是a scaled square hit target。
func tabOperationSize(cfg tabsConfig) float32 {
	c := ui.Current()
	return ui.Untrack(c.Theme).Space(6) * cfg.scale()
}

// tabOperation 保持native button behavior；字形交给 lucide 图标，自绘十字
// 的笔画随尺寸缩放不稳，图标库的 x/plus/ellipsis 观感与其余按钮一致。
// 墨色走按钮的 TextColor，图标随悬停态一起抬亮。
func tabOperation(button ui.Element, sym tabSymbol, label string, cfg tabsConfig) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	size := tabOperationSize(cfg)
	button.Style(s.Width(size), s.Height(size), s.Shrink(0), s.Radius(t.Radius),
		s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.Text.Alpha(.08)), s.TextColor(s.Palette.Text))).Label(label).Tooltip(label)
	glyph := size * .55
	button.Children(func() {
		ui.Icon(icon.Must(sym.icon())).Style(s.Width(glyph), s.Height(glyph))
	})
}
