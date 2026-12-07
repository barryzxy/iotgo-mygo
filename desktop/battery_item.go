package desktop

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BatteryItemOptions mark charging and format the percent.
type BatteryItemOptions struct {
	Charging bool
	Percent  string
}

// BatteryItem is a menu bar battery with its charge.
func BatteryItem(level float32, o BatteryItemOptions) ui.Element {
	c := ui.Current()
	def(&o.Percent, "%d%%")
	share("BatteryItem", o.Percent, level)
	// Never 100 before full, never 0 above empty.
	p := int(math.Round(float64(level) * 100))
	if level < 1 {
		p = min(p, 99)
	}
	if level > 0 {
		p = max(p, 1)
	}
	t := c.Theme()
	ink := s.Palette.Text
	switch {
	case o.Charging:
		ink = s.Palette.Success
	case level < 0.2:
		ink = s.Palette.Danger
	}
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)).Role(ui.RoleMeter)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: -t.Space(1)}, 0)
	return root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf(o.Percent, p).Style(s.FontSize(t.Rem(0.76)), s.NoShrink(true), s.MaxWidth(t.Space(20)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
		cell := ui.Box().Style(s.Width(t.Space(7)), s.Height(t.Space(3.5))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		fill := cell.AnimateTo("fill", level, ui.Smooth)
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		paint := cell.AnimateColor("ink", ink, ui.Snappy)
		cell.Draw(func(pt *ui.Painter, r ui.Rect) {
			body := ui.Rect{X: r.X, Y: r.Y, W: r.W - t.Space(0.75), H: r.H}
			pt.Fill(body, s.Palette.TextMuted.Alpha(0.5), t.Space(0.75))
			pt.Fill(ui.Rect{X: body.X + 1, Y: body.Y + 1, W: body.W - 2, H: body.H - 2}, s.Palette.Background, t.Space(0.5))
			pt.Fill(ui.Rect{X: body.X + 2, Y: body.Y + 2, W: (body.W - 4) * fill, H: body.H - 4}, paint, t.Space(0.25))
			pt.Fill(ui.Rect{X: r.X + r.W - t.Space(0.5), Y: r.Y + r.H*0.3, W: t.Space(0.5), H: r.H * 0.4}, s.Palette.TextMuted.Alpha(0.5), t.Space(0.25))
		})
		cell.Children(func() {
			if o.Charging {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(glyph("zap", t.Space(2.5)).Style(s.TextColor(s.Palette.Text)), s.Transform{Scale: 0.5}, 0)
			}
		})
	})
}
