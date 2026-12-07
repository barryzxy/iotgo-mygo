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
	locale := localeNow()
	//// A poll answers while it is up, so what it shows cannot be
	//// read once: each choice's votes and the caller's voted are signals mirroring them
	//// back, and the time is a signal a timer moves. The rows themselves
	//// are made once over the choices the poll opened with - a choice
	//// appended after that shows no row.
	count := make([]*ui.Signal[int], len(*choices))
	for i := range *choices {
		count[i] = ptrInt(&(*choices)[i].Votes)
	}
	picked := ptrInt(voted)
	now := ui.NewSignal(c.Now())
	votes := func() uint64 {
		var n uint64
		for _, each := range count {
			n += uint64(each.Get())
		}
		return n
	}
	left := func() time.Duration { return max(0, ends.Sub(now.Get())) }
	// Full is the ceiling the counts cannot cross; over is whether results may show.
	full := func() bool { return votes() == ^uint64(0) }
	over := func() bool { return picked.Get() >= 0 || left() == 0 }
	// The timer runs once, so it re-arms itself each second and stops at the end,
	// which is also when it fires last: the closing needs no extra frame.
	var tick func()
	tick = func() {
		d := ends.Sub(c.Now())
		if d <= 0 {
			return
		}
		c.After(min(time.Second, d), func() {
			now.Set(c.Now())
			tick()
		})
	}
	tick()
	root := card().Role(ui.RoleGroup)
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
				for i := range *choices {
					text := texts[i]
					mine := func() bool { return picked.Get() == i }
					// share reads the counts, so the bar and its percent follow a vote.
					share := func() float32 {
						if n := votes(); n > 0 {
							return float32(float64(count[i].Get()) / float64(n))
						}
						return 0
					}
					b := kit.Press(ui.ButtonBase().Label(text).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Radius(t.Radius), s.Overflow(s.Clip)).Checked(mine).
						Disabled(func() bool { return over() || full() || count[i].Get() == math.MaxInt })).Key(text)
					hovered := ui.NewSignal(false)
					b.OnHover(hovered.Set)
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.Border, unit(over())) }, ui.Snappy).Get))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.Accent.Alpha(0.08), unit(hovered.Get() && !over())) }, ui.Snappy).Get))
					fill := ui.AnimateTo(func() float32 { return share() * unit(over()) }, ui.Smooth)
					ui.Watch(fill.Get, func(_, _ float32) { b.Repaint() })
					// The picked choice inks its bar darker. Draw follows nothing, but the
					// vote that picks it also starts the fill above, so the repaint the
					// spring asks for is when the ink is read again.
					ink := func() s.Color {
						if mine() {
							return s.Palette.Accent.Alpha(0.22)
						}
						return s.Palette.SurfaceHover
					}
					b.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill.Get(), H: r.H}, ink(), 0)
					}))
					kit.Stagger(list, b, i).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
							label := ui.Text(text).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							label.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.Text, unit(over())) }, ui.Snappy).Get))
							label.Style(s.FontWeight(func() s.Weight {
								if mine() || !over() {
									return s.Bold
								}
								return s.Regular
							}))
							// Show is what remounted the keyed check before; it arrives now.
							ui.Show(mine, func() {
								kit.Arrive(glyph("circle-check", 16).Style(s.TextColor(s.Palette.Accent)), s.Transform{Scale: 0.4}, 0)
							})
							ui.Show(over, func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Numeric(func() string { return fmt.Sprintf("%.0f%%", share()*100) }).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
							})
						})
					})
					b.OnClick(func() {
						if !over() && !full() && count[i].Get() < math.MaxInt {
							count[i].Set(count[i].Get() + 1)
							picked.Set(i)
							sound.Play(sound.Select)
							kit.Log("PollPost", "voted", "index", i, "count", count[i].Get())
						}
					})
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(func() string {
					word := o.Votes
					if votes() == 1 {
						word = o.Vote
					}
					return fmt.Sprintf(word, grouped(locale, votes()))
				}).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				ui.Box().Style(s.Width(t.Space(0.75)), s.Height(t.Space(0.75))).Style(s.NoShrink(true), s.Radius(999), s.Background(s.Palette.TextMuted))
				glyph("clock", 12)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(func() string {
					if d := left(); d > 0 {
						return fmt.Sprintf(o.Left, o.Remaining(d))
					}
					return o.Closed
				}).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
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
