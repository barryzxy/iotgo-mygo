package navigation

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// scale 把 tabSize 换算成 theme 的间距系数。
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

// tabPaintItem 给一个标签上样式。标记、墨色与卡片边框全都读影子信号，
// 于是选中一变外观就跟着变，不必把标签条重画一轮。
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

// tabPaintEdge 把指示条在条目之间滑动。它只跑一趟，但画在一个跟随影子信号的
// DrawOver 上，用几个动画标量把方框缓动到当下选中那个标签那里。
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
	// target 是所选标签相对于列表的方框；它还没拿到布局时回 false。
	// 滑行途中是那几个动画标量把方框托住。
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
	// 标签条靠四个动画标量缓动，而一次 Draw 并不跟进它所读的东西：这个 effect
	// 读所选标签与那几个标量，然后去要一次重绘——重绘才会照着标量当下把方框放到的
	// 位置把它画出来。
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

// tabEdge 把条放在朝着内容的那条边上。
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

// tabPlaceClose 把一颗按钮停在它的槽位上。响应式的 style 函数只在它读到的信号
// 移动时才重跑，而 LayoutBounds 不是信号——冷读它拿到的是布局之前那个空方框，
// 按钮此后就永远藏着。slot.Size() 是槽位布局完成时会响的那一支信号，
// 滚动状态则随条带滑动而响；两样都订上，偏移量才读到实时的边界，
// 槽位一拿到尺寸的那一帧就把按钮显出来。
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

// tabSymbol 挑一个自绘的操作字形。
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

// tabOperationSize 是缩放后的方形点击目标。
func tabOperationSize(cfg tabsConfig) float32 {
	c := ui.Current()
	return ui.Untrack(c.Theme).Space(6) * cfg.scale()
}

// tabOperation 保留原生按钮的行为；字形交给 lucide 图标，自绘十字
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
