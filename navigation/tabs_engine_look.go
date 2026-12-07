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

// tabPaintItem reads state during the build round.
func tabPaintItem(tab ui.Element, active bool, cfg tabsConfig) {
	c := ui.Current()
	t := c.Theme()
	color := s.Palette.TextMuted
	background := s.Color{}
	if active {
		color = s.Palette.Text
		if cfg.look == lookLine || cfg.look == lookBar {
			color = s.Palette.Accent
		}
	}
	if tab.Hovered() {
		background = s.Palette.Text.Alpha(.05)
	}
	if tab.Pressed() {
		background = s.Palette.Text.Alpha(.1)
	}
	if cfg.look == lookCard {
		tab.Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		if active {
			background = s.Palette.Surface
			tab.Style(s.BorderWidth(1), s.BorderColor(s.Palette.Accent))
		}
	}
	if active && (cfg.noSlide || cfg.flow == flowWrap) {
		switch cfg.look {
		case lookSegment:
			background = s.Palette.Surface
		case lookHighlight:
			background = s.Palette.Text.Alpha(.08)
		}
	}
	tab.Style(s.Background(background)).Style(s.TextColor(color))
	if active && (cfg.noSlide || cfg.flow == flowWrap) && (cfg.look == lookLine || cfg.look == lookBar) {
		thickness := t.Space(.5)
		tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(tabEdge(r, cfg.axis, thickness), s.Palette.Accent, thickness/2)
		})
	}
}

// tabPaintEdge slides the indicator between items.
func tabPaintEdge(list, active ui.Element, cfg tabsConfig) {
	c := ui.Current()
	if cfg.look == lookCard || cfg.noSlide || cfg.flow == flowWrap {
		return
	}
	lr, ar := list.LayoutBounds(), active.LayoutBounds()
	if ar.W <= 0 || ar.H <= 0 || lr.W <= 0 || lr.H <= 0 {
		return
	}
	d := 180 * time.Millisecond
	x := list.Animate("indicator-x", ar.X-lr.X, d)
	y := list.Animate("indicator-y", ar.Y-lr.Y, d)
	w := list.Animate("indicator-w", ar.W, d)
	h := list.Animate("indicator-h", ar.H, d)
	t := c.Theme()
	ink, radius := s.Palette.Text.Alpha(.08), t.Radius
	if cfg.look == lookSegment {
		ink = s.Palette.Surface
	}
	if cfg.look == lookLine || cfg.look == lookBar {
		ink = s.Palette.Accent
		thickness, inset := t.Space(.5), float32(0)
		if cfg.look == lookBar {
			inset = t.Space(2)
		}
		list.DrawOver(func(p *ui.Painter, r ui.Rect) {
			bar := tabEdge(ui.Rect{X: r.X + x, Y: r.Y + y, W: w, H: h}, cfg.axis, thickness)
			if cfg.axis == axisLeft || cfg.axis == axisRight {
				bar.Y += inset
				bar.H = max(0, bar.H-2*inset)
			} else {
				bar.X += inset
				bar.W = max(0, bar.W-2*inset)
			}
			p.Fill(bar, ink, thickness/2)
		})
		return
	}
	list.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X + x, Y: r.Y + y, W: w, H: h}, ink, radius)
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

// tabPlaceClose parks a button over its slot this round.
func tabPlaceClose(button, slot, list ui.Element) {
	c := ui.Current()
	r, parent, previous := slot.LayoutBounds(), list.LayoutBounds(), button.LayoutBounds()
	button.Style(s.Position(s.Absolute)).Style(s.Left(r.X - parent.X)).Style(s.Top(r.Y - parent.Y)).Hidden(r.W <= 0 || r.H <= 0)
	if r != previous {
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	}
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
	return c.Theme().Space(6) * cfg.scale()
}

// tabOperation keeps native button behavior and glyphs.
func tabOperation(button ui.Element, sym tabSymbol, label string, cfg tabsConfig) {
	c := ui.Current()
	t := c.Theme()
	size, ink := tabOperationSize(cfg), s.Palette.TextMuted
	button.Style(s.Width(size), s.Height(size)).Style(s.Shrink(0)).Style(s.Radius(t.Radius)).Label(label).Tooltip(label)
	if button.Hovered() {
		button.Style(s.Background(s.Palette.Text.Alpha(.08)))
	}
	if button.Pressed() {
		button.Style(s.Background(s.Palette.Text.Alpha(.15)))
	}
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
