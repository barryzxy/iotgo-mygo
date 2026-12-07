package social

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VoteArrowsOptions are the vote labels.
type VoteArrowsOptions struct{ Up, Down string }

// VoteArrows changes scores; cue Tick.
func VoteArrows(score, vote *int, o VoteArrowsOptions) ui.Element {
	c := ui.Current()
	if score == nil || vote == nil || *vote < -1 || *vote > 1 {
		panic("social: VoteArrows needs score and valid vote")
	}
	def(&o.Up, "Upvote")
	def(&o.Down, "Downvote")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(0.5)), s.Align(s.Center), s.AlignSelf(s.Start), s.Padding(t.Space(1)), s.Radius(999), s.NoShrink(true)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return t.Surface.Mix(s.Palette.Accent.Alpha(0.1), unit(*vote == 1)).Mix(s.Palette.Danger.Alpha(0.1), unit(*vote == -1))
	}, ui.Snappy).Get))
	arrow := func(delta int, label, mark string, ink s.Color) {
		next := delta
		if *vote == delta {
			next = 0
		}
		value, ok := votedScore(*score, *vote, next)
		on := *vote == delta
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Radius(999)).Checked(on).Disabled(!ok)).Key(delta)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0).Mix(ink.Alpha(0.14), unit(b.Hovered())) }, ui.Snappy).Get))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(ink, max(unit(on), unit(b.Hovered())*0.7)) }, ui.Snappy).Get))
		b.Children(func() {
			c.Key(on)
			icon := glyph(mark, 20)
			if on {
				kit.Arrive(icon, s.Transform{Y: float32(delta) * t.Space(2), Scale: 1.3}, 0)
			}
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		b.OnClick(func() {
			if ok {
				*score, *vote = value, next
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("VoteArrows", "voted", "vote", next, "score", value)
			}
		})
	}
	root.Children(func() {
		arrow(1, o.Up, "arrow-big-up", s.Palette.Accent)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		count := kit.Numeric(number(*score)).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.NoShrink(true))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		count.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(*vote == 1)).Mix(t.Danger, unit(*vote == -1)) }, ui.Snappy).Get))
		arrow(-1, o.Down, "arrow-big-down", s.Palette.Danger)
	})
	return root
}

func votedScore(score, current, next int) (int, bool) {
	value, ok := checkedAdd(score, -current)
	if !ok || next == 0 {
		return value, ok
	}
	return checkedAdd(value, next)
}

func checkedAdd(a, b int) (int, bool) {
	if b > 0 && a > math.MaxInt-b || b < 0 && a < math.MinInt-b {
		return a, false
	}
	return a + b, true
}
