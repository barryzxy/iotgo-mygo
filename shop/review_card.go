package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReviewCardOptions word the helpful vote, "%d" taking the count.
type ReviewCardOptions struct{ Helpful string }

// ReviewCard shows a review and a helpful vote; cue Pop.
func ReviewCard(review Review, helpful *bool, o ReviewCardOptions) ui.Element {
	c := ui.Current()
	validReview("ReviewCard", review)
	if helpful == nil {
		panic(fmt.Sprintf("shop: ReviewCard by %q needs bound state", review.Author))
	}
	def(&o.Helpful, "Helpful (%d)")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Role(ui.RoleGroup).Label(review.Author)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	count := review.Helpful
	if *helpful && count < math.MaxInt {
		count++
	}
	var b ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			display.Avatar(review.Author, nil).Size(t.Space(9), t.Space(9)).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(review.Author).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				stars(float64(review.Rating), t.Space(3.5))
			})
		})
		if review.Title != "" {
			ui.Text(review.Title).Style(s.FontWeight(s.Bold))
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(review.Text).Style(s.FontSize(t.Rem(0.9)), s.LineHeight(1.5))
		label := fmt.Sprintf(o.Helpful, count)
		// Keyed: an optional title above must not move its focus.
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("helpful")
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b = kit.Press(ui.ButtonBase().Label(label).Style(s.AlignSelf(s.Start), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999)).Checked(*helpful)).
			Disabled(*helpful || review.Helpful == math.MaxInt)
		b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(*helpful)), ui.Snappy))
		b.Border(1, b.AnimateColor("line", t.Border.Mix(t.Accent, unit(*helpful)), ui.Snappy))
		b.TextColor(b.AnimateColor("ink", t.Text.Mix(t.Accent, unit(*helpful)), ui.Snappy))
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				thumb := ui.Icon(icon.Must("thumbs-up")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx)
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				lift := thumb.AnimateTo("lift", unit(*helpful), ui.Bouncy)
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				thumb.Rotate(-12*lift).Scale(1+0.15*lift*(1-lift)*4, 1+0.15*lift*(1-lift)*4)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
	})
	if b.Clicked() && !*helpful && review.Helpful < math.MaxInt {
		*helpful = true
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("ReviewCard", "helpful")
	}
	return root
}
