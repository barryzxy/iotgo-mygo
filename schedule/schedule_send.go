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
	// The chosen moment is mirrored, so the row that becomes picked and the one it
	// replaced both read the answer on the frame they draw.
	chosen := ptrTime(choice)
	root := card()
	root.Children(func() {
		kit.CardHead("send", o.Label, nil)
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)))
		list.Children(func() {
			for i, option := range options {
				text := option.Format(o.DateFormat)
				on := func() bool { return chosen.Get().Equal(option) }
				name, ink := "moon", s.Palette.Accent
				switch h := option.Hour(); {
				case h < 12:
					name, ink = "sunrise", s.Palette.Warning
				case h < 18:
					name, ink = "sun", s.Palette.Warning
				}
				b := kit.Press(ui.ButtonBase().Label(text).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(instant(option))
				hovered := hover(b)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(0.7*unit(hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(on()))
				}, ui.Snappy).Get))
				kit.Stagger(list, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
						tile(name, ink)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(text).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						ui.Show(on, func() {
							kit.Arrive(glyph("circle-check", 16).Style(s.TextColor(s.Palette.Accent)), s.Transform{Scale: 0.4}, 0).Key("check")
						})
					})
				})
				b.OnClick(func() {
					if !chosen.Get().Equal(option) {
						chosen.Set(option)
						sound.Play(sound.Select)
						kit.Log("ScheduleSend", "selected", "index", i)
					}
				})
			}
		})
	})
	return root
}
