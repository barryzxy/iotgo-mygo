package navigation

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// scale maps tabSize to a theme spacing factor.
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

// tabPaintItem styles one tab. The mark, colour and card border all read the
// shadow signal, so the look follows a selection without the bar rebuilding.
func tabPaintItem(tab ui.Element, i int, st *tabsState, cfg tabsConfig) {
	t := ui.Untrack(ui.Current().Theme)
	on := func() bool { return st.shadow.Get() == i }
	hot := wireHover(tab)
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
	// A pointer over an inactive tab still lifts its ground a touch.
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

// tabPaintEdge slides the indicator between items. It runs once but paints from
// a DrawOver that follows the shadow signal, easing the box toward the tab now
// chosen with a handful of animated scalars.
func tabPaintEdge(list ui.Element, tabs []ui.Element, st *tabsState, cfg tabsConfig) {
	c := ui.Current()
	if cfg.look == lookCard || cfg.noSlide || cfg.flow == flowWrap {
		return
	}
	a := ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}
	xa, ya, wa, ha := ui.NewAnimated(0, a), ui.NewAnimated(0, a), ui.NewAnimated(0, a), ui.NewAnimated(0, a)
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
	// target is the chosen tab's box relative to the list, or false before it has
	// a layout; the animated scalars hold the box while it glides.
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
	// The bar eases on four animated scalars, and a Draw does not follow
	// what it reads: this effect reads the chosen tab and the scalars and
	// asks for the repaint that paints the box where they have it.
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
			xa.Set(tr.X)
			ya.Set(tr.Y)
			wa.Set(tr.W)
			ha.Set(tr.H)
			p.Fill(ui.Rect{X: r.X + xa.Peek(), Y: r.Y + ya.Peek(), W: wa.Peek(), H: ha.Peek()}, ink, radius)
		})
		return
	}
	list.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tr, ok := target()
		if !ok {
			return
		}
		xa.Set(tr.X)
		ya.Set(tr.Y)
		wa.Set(tr.W)
		ha.Set(tr.H)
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

// tabEdge places the bar on the content-facing edge.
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

// tabPlaceClose parks a button over its slot. A reactive style func re-runs only
// when a signal it reads moves, and LayoutBounds is not a signal — read
// cold it is the empty pre-layout box, which hid the button forever.
// slot.Size() is the one signal that fires once the slot has been laid out,
// and the scroll state fires as the strip slides; subscribing to both makes
// the offset read live bounds and un-hide the button the frame the slot
// gains size.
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

// tabSymbol picks a self-drawn operation glyph.
type tabSymbol uint8

const (
	tabCloseSym tabSymbol = iota
	tabAddSym
	tabMoreSym
)

// tabOperationSize is a scaled square hit target.
func tabOperationSize(cfg tabsConfig) float32 {
	c := ui.Current()
	return ui.Untrack(c.Theme).Space(6) * cfg.scale()
}

// tabOperation keeps native button behavior and glyphs.
func tabOperation(button ui.Element, sym tabSymbol, label string, cfg tabsConfig) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	size, ink := tabOperationSize(cfg), s.Palette.TextMuted
	button.Style(s.Width(size), s.Height(size), s.Shrink(0), s.Radius(t.Radius), s.Hover(s.Background(s.Palette.Text.Alpha(.08)))).Label(label).Tooltip(label)
	button.Draw(func(p *ui.Painter, r ui.Rect) {
		x, y := r.X+r.W/2, r.Y+r.H/2
		d, stroke := min(r.W, r.H)*.25, max(1, size/16)
		switch sym {
		case tabCloseSym:
			// The rotated cross needs sqrt2 to match the plus.
			d = d*math.Sqrt2 - stroke/2
			// Line draws axial segments, so rotate 45 degrees.
			p.Transform(ui.Rotation(45).Around(x, y), func() {
				p.Line(x-d, y, x+d, y, stroke, ink)
				p.Line(x, y-d, x, y+d, stroke, ink)
			})
		case tabAddSym:
			p.Line(x-d, y, x+d, y, stroke, ink)
			p.Line(x, y-d, x, y+d, stroke, ink)
		case tabMoreSym:
			for i := -1; i <= 1; i++ {
				p.Fill(ui.Rect{X: x + float32(i)*d - stroke/2, Y: y - stroke/2, W: stroke, H: stroke}, ink, stroke/2)
			}
		}
	})
}
