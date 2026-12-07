package social

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PollChoice is one poll answer and vote count.
type PollChoice struct {
	Text  string
	Votes int
}

// PollPostOptions word the poll; Vote, Votes take the total.
type PollPostOptions struct {
	Left, Closed, Vote, Votes string
	Remaining                 func(time.Duration) string
}

// PollPost collects votes with time left; cue Select.
func PollPost(question string, choices *[]PollChoice, ends time.Time, voted *int, o PollPostOptions) ui.Element {
	c := ui.Current()
	if question == "" || choices == nil || len(*choices) < 2 || ends.IsZero() || voted == nil || *voted < -1 || *voted >= len(*choices) {
		panic(fmt.Sprintf("social: PollPost %q needs choices, an end and a vote", question))
	}
	def(&o.Left, "%s left")
	def(&o.Closed, "Final results")
	def(&o.Vote, "%s vote")
	def(&o.Votes, "%s votes")
	if o.Remaining == nil {
		o.Remaining = shortRemaining
	}
	total := uint64(0)
	texts := make([]string, len(*choices))
	for i, choice := range *choices {
		votes := uint64(choice.Votes)
		if choice.Text == "" || choice.Votes < 0 || votes > ^uint64(0)-total {
			panic(fmt.Sprintf("social: PollPost %q has an invalid choice %q", question, choice.Text))
		}
		total += votes
		texts[i] = choice.Text
	}
	unique("PollPost", texts)
	t := c.Theme()
	root := card().Role(ui.RoleGroup)
	remaining := max(0, ends.Sub(c.Now()))
	if remaining > 0 {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(time.Second)
	}
	atCapacity := total == ^uint64(0)
	results := *voted >= 0 || remaining == 0
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Children(func() {
				glyph("chart-bar", 16).Style(s.TextColor(s.Palette.Accent))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(question).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
			})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
			list.Children(func() {
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for i, choice := range *choices {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(choice.Text)
					share := float32(0)
					if total > 0 {
						share = float32(float64(choice.Votes) / float64(total))
					}
					mine := *voted == i
					b := kit.Press(ui.ButtonBase().Label(choice.Text).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Radius(t.Radius), s.Overflow(s.Clip)).Checked(mine).
						Disabled(results || atCapacity || choice.Votes == math.MaxInt))
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.Border, unit(results)) }, ui.Snappy).Get))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.Accent.Alpha(0.08), unit(b.Hovered() && !results)) }, ui.Snappy).Get))
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					fill := b.AnimateTo("votes", share*unit(results), ui.Smooth)
					ink := s.Palette.Accent.Alpha(0.22)
					if !mine {
						ink = s.Palette.SurfaceHover
					}
					b.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill, H: r.H}, ink, 0)
					}))
					kit.Stagger(list, b, i).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .TextColor(t.Accent.Mix(t.Text, unit(results))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							label := ui.Text(choice.Text).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.TextColor(t.Accent.Mix(t.Text, unit(results))))
							if mine || !results {
								// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
								label.Style(s.FontWeight(s.Bold))
							}
							c.Key(mine)
							if mine {
								// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
								kit.Arrive(glyph("circle-check", 16).Style(s.TextColor(s.Palette.Accent)), s.Transform{Scale: 0.4}, 0)
							}
							if results {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Numeric(fmt.Sprintf("%.0f%%", share*100)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
							}
						})
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					b.OnClick(func() {
						if !results && !atCapacity && choice.Votes < math.MaxInt {
							(*choices)[i].Votes++
							*voted = i
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("PollPost", "voted", "index", i, "count", (*choices)[i].Votes)
						}
					})
				}
			})
			votes := o.Votes
			if total == 1 {
				votes = o.Vote
			}
			left := o.Closed
			if remaining > 0 {
				left = fmt.Sprintf(o.Left, o.Remaining(remaining))
			}
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(votes, number(total))).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				ui.Box().Style(s.Width(t.Space(0.75)), s.Height(t.Space(0.75))).Style(s.NoShrink(true), s.Radius(999), s.Background(s.Palette.TextMuted))
				glyph("clock", 12)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(left).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
			})
		})
	})
	return root
}

// shortRemaining is a duration in its largest whole unit.
func shortRemaining(d time.Duration) string {
	switch {
	case d >= 24*time.Hour:
		return fmt.Sprintf("%dd", int64(d/(24*time.Hour)))
	case d >= time.Hour:
		return fmt.Sprintf("%dh", int64(d/time.Hour))
	case d >= time.Minute:
		return fmt.Sprintf("%dm", int64(d/time.Minute))
	}
	return fmt.Sprintf("%ds", int64((d+time.Second-1)/time.Second))
}
