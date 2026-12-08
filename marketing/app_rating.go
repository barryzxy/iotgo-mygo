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
	t := theme()
	label := o.Ratings
	if total == 1 {
		label = o.One
	}
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			tile(o.Icon, s.Palette.Accent, t.Space(9))
			ui.Text(o.Store).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(5)), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				kit.Numeric(decimal(score, 1)).Style(s.FontSize(t.Rem(2.6)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
				rating(score, 16)
				kit.Muted(fmt.Sprintf(label, number(total))).Style(s.FontSize(t.Rem(0.74)), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
			})
			bars := ui.Column().Style(s.Grow(1), s.Basis(t.Space(40)), s.MinWidth(0), s.Gap(t.Space(1.5)))
			bars.Children(func() {
				for i, n := range counts {
					share := float32(0)
					if most > 0 {
						share = float32(n) / float32(most)
					}
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						kit.Muted(strconv.Itoa(5-i)).Style(s.FontSize(t.Rem(0.72)), s.Width(t.Space(2.5)), s.NoShrink(true), s.TextAlign(s.End))
						bar := ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(t.Space(2)), s.Radius(999), s.Background(s.Palette.SurfaceHover))
						// The bar slides out to its share while a once-made
						// keyframe staggers the five rows in.
						grow := ui.Keyframes([]ui.Keyframe{{Value: 0},
							{At: time.Duration(i)*80*time.Millisecond + 500*time.Millisecond, Value: 1, Ease: ui.EaseOut}})
						fill := ui.AnimateTo(func() float32 { return share }, ui.Smooth)
						// Paint only sees what it draws: read both movers in
						// an effect so each frame they change asks for a repaint.
						ui.Effect(func() {
							fill.Get()
							grow.Get()
							bar.Repaint()
						})
						bar.Draw(func(p *ui.Painter, r ui.Rect) {
							if v := fill.Peek() * grow.Peek(); v > 0 {
								p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*v), H: r.H}, s.Palette.Warning, r.H/2)
							}
						})
						kit.Muted(number(n)).Style(s.FontSize(t.Rem(0.7)), s.Width(t.Space(12)), s.NoShrink(true), s.TextAlign(s.End), s.MinWidth(0), s.SingleLine(true))
					})
				}
			})
		})
	})
	return root
}
