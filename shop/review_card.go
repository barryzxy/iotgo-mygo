package shop

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/theme"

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
	t := ui.Untrack(c.Theme)
	// helpful 住信号：票数、按钮脸与拇指抬起动画都随它变。
	helpfulSig := ptrBool(helpful)
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Role(ui.RoleGroup).Label(review.Author)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	count := ui.NewMemoFunc(func() int {
		if n := review.Helpful; helpfulSig.Get() && n < math.MaxInt {
			return n + 1
		}
		return review.Helpful
	}, func(a, b int) bool { return a == b })
	label := ui.NewMemoFunc(func() string { return fmt.Sprintf(o.Helpful, count.Get()) }, func(a, b string) bool { return a == b })
	var b ui.Element
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			display.Avatar(review.Author, nil).Style(s.Width(t.Space(9)), s.Height(t.Space(9))).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(review.Author).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				stars(float64(review.Rating), t.Space(3.5))
			})
		})
		if review.Title != "" {
			ui.Text(review.Title).Style(s.FontWeight(s.Bold))
		}
		ui.Text(review.Text).Style(s.FontSize(t.Rem(0.9)), s.LineHeight(1.5))
		b = kit.Press(ui.ButtonBase().Label(label.Get).Style(s.AlignSelf(s.Start), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999)).Checked(helpfulSig.Get)).
			Disabled(func() bool { return helpfulSig.Get() || review.Helpful == math.MaxInt }).Key("helpful")
		hov := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return t.Background.Mix(t.SurfaceHover, unit(hov.Get())).Mix(s.Palette.Accent.Alpha(0.12), unit(helpfulSig.Get()))
		}, ui.Snappy).Get))
		b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(helpfulSig.Get())) }, ui.Snappy).Get))
		b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(helpfulSig.Get())) }, ui.Snappy).Get))
		b.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				thumb := ui.Icon(icon.Must("thumbs-up")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
				// 拇指随 helpful 弹起：动画值一次建好，旋转与缩放绑 func 反应式读它。
				lift := ui.AnimateTo(func() float32 { return unit(helpfulSig.Get()) }, ui.Bouncy)
				thumb.Style(
					s.Rotate(func() float32 { return -12 * lift.Get() }),
					s.ScaleX(func() float32 { return 1 + 0.15*lift.Get()*(1-lift.Get())*4 }),
					s.ScaleY(func() float32 { return 1 + 0.15*lift.Get()*(1-lift.Get())*4 }),
				)
				ui.Text(label.Get).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
	})
	b.OnClick(func() {
		if !helpfulSig.Peek() && review.Helpful < math.MaxInt {
			helpfulSig.Set(true)
			sound.Play(sound.Pop)
			kit.Log("ReviewCard", "helpful")
		}
	})
	return root
}
