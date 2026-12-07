package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CompareOptions tune a Compare.
type CompareOptions struct {
	Before, After string
}

// Compare splits before and after at a dragged divider.
func Compare(label string, before, after *ui.Bitmap, split *float64, o CompareOptions) ui.Element {
	c := ui.Current()
	pictures("Compare", label, []*ui.Bitmap{before, after})
	if split == nil || !(*split >= 0 && *split <= 1) {
		panic(fmt.Sprintf("media: Compare %q needs a split from 0 to 1", label))
	}
	def(&o.Before, "Before")
	def(&o.After, "After")
	t := c.Theme()
	w, h := before.Size()
	// TODO(mygo 1.0): .AspectRatio(float32(w) / float32(h)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.AspectRatio(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	s := ui.SliderBase(split, 0, 1, ui.SliderOptions{Step: 0.01}).Label(label).Style(style.Width(style.Fill), style.AspectRatio(float32(w)/float32(h)), style.Radius(t.Radius), style.Overflow(style.Clip))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	f := s.AnimateTo("split", float32(*split), ui.Snappy)
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	_, _, held := s.Dragged()
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	grip := s.AnimateTo("grip", unit(held || s.Hovered()), ui.Snappy)
	rtl := c.Direction() == ui.RightToLeft
	s.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		x := r.X + r.W*f
		cut := ui.Rect{X: x, Y: r.Y, W: r.X + r.W - x, H: r.H}
		if rtl {
			x = r.X + r.W*(1-f)
			cut = ui.Rect{X: r.X, Y: r.Y, W: x - r.X, H: r.H}
		}
		p.Image(before, r, ui.Cover)
		p.Clip(cut, 0, func() { p.Image(after, r, ui.Cover) })
		line := t.Space(0.5)
		p.Fill(ui.Rect{X: x - line/2, Y: r.Y, W: line, H: r.H}, style.Palette.Background, 0)
		d := t.Space(8) * (1 + 0.15*grip)
		p.Fill(ui.Rect{X: x - d/2, Y: r.Y + r.H/2 - d/2, W: d, H: d}, style.Palette.Border, d/2)
		p.Fill(ui.Rect{X: x - d/2 + 1, Y: r.Y + r.H/2 - d/2 + 1, W: d - 2, H: d - 2}, style.Palette.Background, d/2-1)
	}))
	s.Children(func() {
		for k, name := range []string{o.Before, o.After} {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(k)
			// TODO(mygo 1.0): .Top(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(style.Palette.Background.Alpha(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tag := ui.Text(name).Style(style.SingleLine(true), style.Position(style.Absolute), style.Top(t.Space(2)), style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.Padding(t.Space(0.5), t.Space(2)), style.Radius(999), style.Background(style.Palette.
				Background.Alpha(0.85)), style.TextColor(style.Palette.
				Text))
			if k == 0 {
				// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Start is an attribute now: put s.Start(…) in the element's Style, given a signal or a function of the state
				tag.Start(t.Space(2)).Style(ui.LiveOpacity(tag.AnimateTo("seen", unit(*split > 0.15), ui.Snappy)))
			} else {
				// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .End is an attribute now: put s.End(…) in the element's Style, given a signal or a function of the state
				tag.End(t.Space(2)).Style(ui.LiveOpacity(tag.AnimateTo("seen", unit(*split < 0.85), ui.Snappy)))
			}
		}
	})
	released(s, "Compare", *split)
	return s
}
