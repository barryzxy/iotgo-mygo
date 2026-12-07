package agent

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RateAnswerOptions name the question, actions and thanks.
type RateAnswerOptions struct {
	Question, Like, Dislike, Send, Thanks string
}

// RateAnswer takes a thumb, then a reason, then sends.
func RateAnswer(rating *int, reasons []string, reason *int, sent *bool, o RateAnswerOptions) (root, send ui.Element) {
	c := ui.Current()
	if rating == nil || *rating < -1 || *rating > 1 || reason == nil || *reason < -1 || *reason >= len(reasons) || sent == nil {
		panic("agent: RateAnswer needs a rating from -1 to 1, a reason or -1 and sent")
	}
	seen := map[string]bool{}
	for _, r := range reasons {
		if r == "" || seen[r] {
			panic("agent: RateAnswer reasons must be unique and not empty")
		}
		seen[r] = true
	}
	def(&o.Question, "Was this answer helpful?")
	def(&o.Like, "Helpful")
	def(&o.Dislike, "Not helpful")
	def(&o.Send, "Send feedback")
	def(&o.Thanks, "Thanks for the feedback")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Role(ui.RoleGroup).Label(o.Question)
	root.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *sent {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			done := ui.Row().Key("sent").Style(s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.Success))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(done, s.Transform{Scale: 0.9}, 0).Children(func() {
				ui.Icon(icon.Must("circle-check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(o.Thanks).Style(s.FontWeight(s.Bold))
			})
			return
		}
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Question).Style(s.FontSize(t.Rem(0.9)), s.Grow(1), s.MinWidth(0))
			up := round(o.Like, "thumbs-up").Checked(*rating == 1)
			down := round(o.Dislike, "thumbs-down").Checked(*rating == -1)
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			up.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(*rating == 1)) }, ui.Snappy).Get)
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			down.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(*rating == -1)) }, ui.Snappy).Get)
			v := 0
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			switch {
			case up.Clicked():
				v = 1
			case down.Clicked():
				v = -1
			}
			if v != 0 {
				vote(rating, v)
				*reason = -1
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("RateAnswer", "rating", *rating)
			}
		})
		if *rating == 0 {
			return
		}
		if len(reasons) > 0 {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chips := ui.Row().Key(*rating).Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).FocusGroup(ui.Horizontal)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(chips, s.Transform{Y: t.Space(1)}, 0).Children(func() {
				for i, r := range reasons {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(r)
					on := i == *reason
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(r).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999)).Checked(on))
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(s.Palette.Accent.Alpha(0.12), unit(on)).Mix(t.SurfaceHover, 0.5*unit(b.Hovered() && !on))
					}, ui.Snappy).Get))
					b.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(r).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true), s.MaxWidth(t.Space(60)))
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					b.OnClick(func() {
						if !on {
							*reason = i
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("RateAnswer", "reason", "index", i)
						}
					})
				}
			})
		}
		ready := len(reasons) == 0 || *reason >= 0
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		send = kit.Press(ui.ButtonBase().Label(o.Send).Style(s.AlignSelf(s.End), s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius))).Disabled(!ready)
		send.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return t.SurfaceHover.Mix(t.Accent.Mix(t.AccentHover, unit(send.Hovered())), unit(ready))
		}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.AccentText, unit(ready)) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("send")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(o.Send).Style(s.FontWeight(s.Bold), s.NoShrink(true))
		})
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(send, s.Transform{Y: t.Space(1)}, 0)
	})
	send.OnClick(func() {
		if !*sent && *rating != 0 && (len(reasons) == 0 || *reason >= 0) {
			*sent = true
			root.SetChanged()
			sound.Play(sound.Send)
			kit.Log("RateAnswer", "sent", "rating", *rating)
		}
	})
	return root, send
}

// vote sets or clears a rating.
func vote(rating *int, v int) {
	if *rating == v {
		*rating = 0
	} else {
		*rating = v
	}
}
