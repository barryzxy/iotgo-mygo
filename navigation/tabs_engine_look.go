package navigation

import (
	"math"
	"time"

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
func tabPaintItem(c *ui.Context, tab ui.Element, active bool, cfg tabsConfig) {
	t := c.Theme()
	color := t.TextMuted
	background := ui.Color{}
	if active {
		color = t.Text
		if cfg.look == lookLine || cfg.look == lookBar {
			color = t.Accent
		}
	}
	if tab.Hovered() {
		background = t.Text.Alpha(.05)
	}
	if tab.Pressed() {
		background = t.Text.Alpha(.1)
	}
	if cfg.look == lookCard {
		tab.Border(1, t.Border)
		if active {
			background = t.Surface
			tab.Border(1, t.Accent)
		}
	}
	if active && (cfg.noSlide || cfg.flow == flowWrap) {
		switch cfg.look {
		case lookSegment:
			background = t.Surface
		case lookHighlight:
			background = t.Text.Alpha(.08)
		}
	}
	tab.Background(background).TextColor(color)
	if active && (cfg.noSlide || cfg.flow == flowWrap) && (cfg.look == lookLine || cfg.look == lookBar) {
		thickness := t.Space(.5)
		tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(tabEdge(r, cfg.axis, thickness), t.Accent, thickness/2)
		})
	}
}

// tabPaintEdge slides the indicator between items.
func tabPaintEdge(c *ui.Context, list, active ui.Element, cfg tabsConfig) {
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
	ink, radius := t.Text.Alpha(.08), t.Radius
	if cfg.look == lookSegment {
		ink = t.Surface
	}
	if cfg.look == lookLine || cfg.look == lookBar {
		ink = t.Accent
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
func tabPlaceClose(c *ui.Context, button, slot, list ui.Element) {
	r, parent, previous := slot.LayoutBounds(), list.LayoutBounds(), button.LayoutBounds()
	button.Absolute().Left(r.X - parent.X).Top(r.Y - parent.Y).Hidden(r.W <= 0 || r.H <= 0)
	if r != previous {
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
func tabOperationSize(c *ui.Context, cfg tabsConfig) float32 { return c.Theme().Space(6) * cfg.scale() }

// tabOperation keeps native button behavior and glyphs.
func tabOperation(c *ui.Context, button ui.Element, sym tabSymbol, label string, cfg tabsConfig) {
	t := c.Theme()
	size, ink := tabOperationSize(c, cfg), t.TextMuted
	button.Size(size, size).Shrink(0).Radius(t.Radius).Label(label).Tooltip(label)
	if button.Hovered() {
		button.Background(t.Text.Alpha(.08))
	}
	if button.Pressed() {
		button.Background(t.Text.Alpha(.15))
	}
	button.Draw(func(p *ui.Painter, r ui.Rect) {
		x, y := r.X+r.W/2, r.Y+r.H/2
		d, stroke := min(r.W, r.H)*.25, max(1, size/16)
		switch sym {
		case tabCloseSym:
			// The rotated cross needs sqrt2 to match the plus.
			d = d*math.Sqrt2 - stroke/2
			// Line draws axial segments, so rotate 45 degrees.
			p.Transform(ui.Rotation(45), x, y, func() {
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
