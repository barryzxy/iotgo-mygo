package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TurntableOptions tune a Turntable.
type TurntableOptions struct {
	// Size is the record's width; zero gives the default.
	Size float32
}

// Turntable spins a record while playing; the arm swings on.
func Turntable(label string, art *ui.Bitmap, playing bool, o TurntableOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic(fmt.Sprintf("media: Turntable %q needs a label", label))
	}
	t := c.Theme()
	size("Turntable", label, &o.Size, t.Space(48))
	d, pad := o.Size, t.Space(4)
	ink := style.Palette.Background
	if t.Dark {
		ink = style.Palette.Text
	}
	root := ui.Box().Style(style.Width(d+2*pad+t.Space(12)), style.Height(d+2*pad)).Style(style.Radius(t.Radius), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).
		Role(ui.RoleImage).Label(label)
	return root.Children(func() {
		// TODO(mygo 1.0): .Left(pad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Top(pad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		disc := ui.Box().Style(style.Position(style.Absolute), style.Left(pad), style.Top(pad), style.Radius(999), style.Background(kit.Shade(0.88)), style.Align(style.Center), style.Justify(style.Center)).Style(style.Width(d), style.Height(d))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		disc.Style(style.Rotate(360 * spin(disc, playing, 0.55))).Draw(kit.Inside(d/2, func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			for k := range 6 {
				var ring ui.Path
				ring.Circle(cx, cy, r.W*(0.24+0.04*float32(k)))
				p.StrokePath(&ring, 1, ink.Alpha(0.1))
			}
			s := t.Space(1.5)
			p.Fill(ui.Rect{X: cx - s/2, Y: r.Y + r.H*0.06, W: s, H: s}, ink.Alpha(0.35), s/2)
		})).Children(func() {
			cover(art, d*0.36).Style(style.Radius(999))
		})
		// TODO(mygo 1.0): .Right(pad - t.Space(1.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Top(pad - t.Space(1.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(style.Position(style.Absolute), style.Right(pad-t.Space(1.75)), style.Top(pad-t.Space(1.75)), style.Radius(999), style.Background(style.Palette.
			Border)).Style(style.Width(t.Space(5.5)), style.Height(t.Space(5.5)))

		// TODO(mygo 1.0): .Right(pad + t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Top(pad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Width(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Height(d * 0.72) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
		arm := ui.Box().Style(style.Position(style.Absolute), style.Right(pad+t.Space(1)), style.Top(pad), style.Width(t.Space(1.5)), style.Height(d*0.72), style.Radius(999), style.Background(style.Palette.
			TextMuted)).Style(style.Origin(0.5, 0))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		arm.AnimatePose(style.Transform{Rotate: 26 * unit(playing)}, ui.Bouncy).Children(func() {
			// TODO(mygo 1.0): .Left(-t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(style.Position(style.Absolute), style.Bottom(0), style.Left(-t.Space(1)), style.Radius(t.Space(0.75)), style.Background(style.Palette.Text)).Style(style.Width(t.Space(3.5)), style.Height(t.Space(5)))
		})
	})
}
