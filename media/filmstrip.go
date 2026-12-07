package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilmstripOptions tune a Filmstrip.
type FilmstripOptions struct {
	// Height of a frame; zero gives the default.
	Height float32
}

// Filmstrip shows frames on film under a playhead at pos.
func Filmstrip(label string, frames []*ui.Bitmap, pos, total time.Duration, o FilmstripOptions) ui.Element {
	c := ui.Current()
	pictures("Filmstrip", label, frames)
	if total <= 0 || pos < 0 || pos > total {
		panic(fmt.Sprintf("media: Filmstrip %q needs a total above 0 and pos within it", label))
	}
	t := c.Theme()
	size("Filmstrip", label, &o.Height, t.Space(16))
	hole := t.Space(1.5)
	band := hole + t.Space(1.5)
	ink := s.Palette.Background
	if t.Dark {
		ink = s.Palette.Text
	}
	// TODO(mygo 1.0): .Height(o.Height + 2*band) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(band) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	strip := ui.Row().Style(s.Width(s.Fill), s.Height(o.Height+2*band), s.Gap(t.Space(1)), s.Padding(band, t.Space(1)), s.Radius(t.Radius), s.Background(kit.Shade(0.86))).Role(ui.RoleImage).Label(label)
	strip.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		for x := r.X + hole; x+hole <= r.X+r.W; x += hole * 2.5 {
			p.Fill(ui.Rect{X: x, Y: r.Y + (band-hole)/2, W: hole, H: hole}, ink.Alpha(0.6), hole*0.3)
			p.Fill(ui.Rect{X: x, Y: r.Y + r.H - band + (band-hole)/2, W: hole, H: hole}, ink.Alpha(0.6), hole*0.3)
		}
	}))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	f := strip.AnimateTo("head", float32(pos.Seconds()/total.Seconds()), ui.Snappy)
	return strip.Children(func() {
		for i, img := range frames {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			fr := ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(o.Height), s.Radius(t.Space(0.5)), s.Overflow(s.Clip)).Children(func() {
				ui.Image(img).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(fr, s.Transform{X: t.Space(2)}, time.Duration(i)*30*time.Millisecond)
		}
		c.Key("head")
		w := t.Space(0.5)
		dx := -w / 2
		if c.Direction() == ui.RightToLeft {
			dx = w / 2
		}
		// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .StartPercent(100 * f) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.StartPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(w), s.InsetStart(s.Percent(100*f)), s.Background(s.Palette.Accent)).Translate(dx, 0)
	})
}
