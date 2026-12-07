package schedule

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScheduleSendOptions are the send-later labels.
type ScheduleSendOptions struct{ Label, DateFormat string }

// ScheduleSend selects send-later choices; cue Select.
func ScheduleSend(choice *time.Time, options []time.Time, o ScheduleSendOptions) ui.Element {
	c := ui.Current()
	if choice == nil || len(options) == 0 {
		panic("schedule: ScheduleSend needs choices")
	}
	for i, option := range options {
		if option.IsZero() {
			panic("schedule: ScheduleSend option must not be zero")
		}
		for _, prior := range options[:i] {
			if prior.Equal(option) {
				panic(fmt.Sprintf("schedule: ScheduleSend option %v repeats", option))
			}
		}
	}
	def(&o.Label, "Schedule send")
	def(&o.DateFormat, "Jan 02 15:04")
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("send", o.Label, nil)
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)))
		list.Children(func() {
			for i, option := range options {
				text, on := option.Format(o.DateFormat), choice.Equal(option)
				name, ink := "moon", s.Palette.Accent
				switch h := option.Hour(); {
				case h < 12:
					name, ink = "sunrise", s.Palette.Warning
				case h < 18:
					name, ink = "sun", s.Palette.Warning
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(instant(option))
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(text).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.7*unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(on)), ui.Snappy))
				kit.Stagger(list, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
						tile(name, ink)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(text).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						if on {
							c.Key("check")
							// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
							kit.Arrive(glyph("circle-check", 16).Style(s.TextColor(s.Palette.Accent)), s.Transform{Scale: 0.4}, 0)
						}
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*choice = option
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("ScheduleSend", "selected", "index", i)
				}
			}
		})
	})
	return root
}
