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
	t := ui.Untrack(c.Theme)
	// Both numbers are mirrored in signals: the arrows, the ink and the count all
	// have to move when a vote lands, and the view is assembled only once.
	cast := ptrInt(vote)
	total := ptrInt(score)
	locale := localeNow()
	root := ui.Column().Style(s.Gap(t.Space(0.5)), s.Align(s.Center), s.AlignSelf(s.Start), s.Padding(t.Space(1)), s.Radius(999), s.NoShrink(true)).Role(ui.RoleGroup)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return t.Surface.Mix(s.Palette.Accent.Alpha(0.1), unit(cast.Get() == 1)).Mix(s.Palette.Danger.Alpha(0.1), unit(cast.Get() == -1))
	}, ui.Snappy).Get))
	arrow := func(delta int, label, mark string, ink s.Color) {
		hovered := ui.NewSignal(false)
		// Pressing the arrow already cast clears the vote, and the score it writes
		// undoes the old one first, so both follow the signal rather than the value
		// read while the view was made.
		next := func() int {
			if cast.Get() == delta {
				return 0
			}
			return delta
		}
		on := func() bool { return cast.Get() == delta }
		result := func() (int, bool) { return votedScore(total.Get(), cast.Get(), next()) }
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Radius(999)).Checked(on).
			Disabled(func() bool { _, ok := result(); return !ok })).Key(delta)
		b.OnHover(hovered.Set)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0).Mix(ink.Alpha(0.14), unit(hovered.Get())) }, ui.Snappy).Get))
		b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(ink, max(unit(on()), unit(hovered.Get())*0.7)) }, ui.Snappy).Get))
		b.Children(func() {
			// Show remounts the glyph as the vote turns, which is what keyed the icon
			// before: the mark arrives when it becomes the cast arrow.
			ui.Show(on, func() {
				kit.Arrive(glyph(mark, 20), s.Transform{Y: float32(delta) * t.Space(2), Scale: 1.3}, 0)
			}, func() {
				glyph(mark, 20)
			})
		})
		b.OnClick(func() {
			want, ok := result()
			if !ok {
				return
			}
			n := next()
			total.Set(want)
			cast.Set(n)
			sound.Play(sound.Tick)
			kit.Log("VoteArrows", "voted", "vote", n, "score", want)
		})
	}
	root.Children(func() {
		arrow(1, o.Up, "arrow-big-up", s.Palette.Accent)
		count := kit.Numeric(func() string { return grouped(locale, total.Get()) }).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.NoShrink(true))
		count.Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
			return t.Text.Mix(t.Accent, unit(cast.Get() == 1)).Mix(t.Danger, unit(cast.Get() == -1))
		}, ui.Snappy).Get))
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
