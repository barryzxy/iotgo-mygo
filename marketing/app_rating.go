package marketing

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AppRatingOptions word the summary; Ratings and One take the total.
type AppRatingOptions struct{ Store, Icon, Ratings, One string }

// AppRating is a store rating summary; counts[0] holds five stars.
func AppRating(score float64, counts [5]int, o AppRatingOptions) ui.Element {
	c := ui.Current()
	def(&o.Store, "App Store")
	def(&o.Icon, "smartphone")
	def(&o.Ratings, "%s ratings")
	def(&o.One, "%s rating")
	if !(score >= 0 && score <= 5) {
		panic(fmt.Sprintf("marketing: AppRating %q needs a score of 0 to 5, got %v", o.Store, score))
	}
	total, most := 0, 0
	for _, n := range counts {
		if n < 0 || n > math.MaxInt-total {
			panic(fmt.Sprintf("marketing: AppRating %q needs counts of 0 or more that sum without overflow", o.Store))
		}
		total += n
		most = max(most, n)
	}
	t := c.Theme()
	label := o.Ratings
	if total == 1 {
		label = o.One
	}
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			tile(o.Icon, s.Palette.Accent, t.Space(9))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Store).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		})
		// TODO(mygo 1.0): .Gap(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(5)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(2.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(decimal(score, 1)).Style(s.FontSize(t.Rem(2.6)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
				rating(score, 16)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(label, number(total))).Style(s.FontSize(t.Rem(0.74)), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
			})
			// TODO(mygo 1.0): .Basis(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bars := ui.Column().Style(s.Grow(1), s.Basis(t.Space(40)), s.MinWidth(0), s.Gap(t.Space(1.5)))
			bars.Children(func() {
				for i, n := range counts {
					share := float32(0)
					if most > 0 {
						share = float32(n) / float32(most)
					}
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Width(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(strconv.Itoa(5-i)).Style(s.FontSize(t.Rem(0.72)), s.Width(t.Space(2.5)), s.NoShrink(true), s.TextAlign(s.End))
						// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						bar := ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(t.Space(2)), s.Radius(999), s.Background(s.Palette.SurfaceHover))
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
						grow := bar.Keyframes("grow", []ui.Keyframe{{Value: 0},
							{At: time.Duration(i)*80*time.Millisecond + 500*time.Millisecond, Value: 1, Ease: ui.EaseOut}})
						// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
						fill := bar.AnimateTo("share", share, ui.Smooth) * grow
						bar.Draw(func(p *ui.Painter, r ui.Rect) {
							if fill > 0 {
								p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*fill), H: r.H}, s.Palette.Warning, r.H/2)
							}
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Width(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(number(n)).Style(s.FontSize(t.Rem(0.7)), s.Width(t.Space(12)), s.NoShrink(true), s.TextAlign(s.End), s.MinWidth(0), s.SingleLine(true))
					})
				}
			})
		})
	})
	return root
}
