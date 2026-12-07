package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReadMoreOptions tune a ReadMore.
type ReadMoreOptions struct {
	// Label names the expand action.
	Label string
}

// ReadMore fades a clamped tail and expands on click.
func ReadMore(text string, lines int, open *bool, o ReadMoreOptions) ui.Element {
	c := ui.Current()
	if lines <= 0 || open == nil {
		panic("typography: ReadMore needs lines and open state")
	}
	if o.Label == "" {
		o.Label = "Read more"
	}
	t := c.Theme()
	spring := ui.Snappy
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), ui.Animate(&ui.Transition{Animation: spring, Size: true}))
	return root.Children(func() {
		body := ui.Box().Style(s.Width(s.Fill))
		body.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !*open {
				h := min(t.Rem(2), r.H)
				g := ui.LinearGradient{From: s.Palette.Background.Alpha(0), To: s.Palette.Background, Angle: 180}
				p.FillGradient(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, g, 0)
			}
		})
		body.Children(func() {
			e := ui.Text(text).Style(s.Width(s.Fill))
			if !*open {
				// TODO(mygo 1.0): .MaxLines is an attribute now: put s.MaxLines(…) in the element's Style, given a signal or a function of the state
				e.Style(s.MaxLines(lines))
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if !*open {
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			button := ui.ButtonBase().Key("more").Style(s.AlignSelf(s.Start), s.Padding(t.Space(1), 0), s.TextColor(s.Palette.Accent)).
				Transition(ui.ElementTransition{Exit: &ui.Motion{}})
			kit.Press(button).Children(func() { ui.Text(o.Label) })
			kit.Click(button, sound.Tap, func() {
				*open = true
				root.SetChanged()
				kit.Log("ReadMore", "expanded")
			})
		}
	})
}
