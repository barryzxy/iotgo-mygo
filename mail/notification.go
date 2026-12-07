package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Notice is one notification row; Detail and Icon are optional.
type Notice struct {
	ID, Text, Detail, Time, Icon string
}

// Notification opens a notification row; cue Tap.
func Notification(notice Notice, opened *bool) ui.Element {
	c := ui.Current()
	if notice.ID == "" || notice.Text == "" || notice.Time == "" || opened == nil {
		panic(fmt.Sprintf("mail: Notification %q needs text, time, and state", notice.ID))
	}
	if notice.Icon == "" {
		notice.Icon = "bell"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Press(ui.ButtonBase().Label(notice.Text).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return t.Background.Mix(t.SurfaceHover, unit(root.Hovered())).Mix(s.Palette.Accent.Alpha(0.05), unit(!*opened))
	}, ui.Snappy).Get))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start)).Children(func() {
			tile(notice.Icon, s.Palette.Accent)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				text := ui.Text(notice.Text).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill))
				if !*opened {
					// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
					text.Style(s.FontWeight(s.Bold))
				}
				if notice.Detail != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(notice.Detail).Style(s.FontSize(t.Rem(0.75)), s.Wrap(true), s.Width(s.Fill))
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(notice.Time).Style(s.FontSize(t.Rem(0.7)))
			})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.NoShrink(true), s.Padding(t.Space(1), 0, 0, 0)).Children(func() {
				dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(unit(!*opened)) }, ui.Snappy).Get))
			})
		})
	})
	// TODO(mygo 1.0): this handler changes *opened, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*opened = true
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("Notification", "opened")
	})
	return root
}
