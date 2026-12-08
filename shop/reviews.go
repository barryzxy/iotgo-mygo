package shop

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Review is one customer review; Title is optional.
type Review struct {
	Rating        int
	Author, Title string
	Text          string
	Helpful       int
}

// ReviewsOptions word the summary; Count takes the number of reviews.
type ReviewsOptions struct{ Count string }

func validReview(component string, r Review) {
	if r.Rating < 1 || r.Rating > 5 || r.Author == "" || r.Text == "" || r.Helpful < 0 {
		panic(fmt.Sprintf("shop: %s review by %q needs a rating 1..5, text and helpful votes", component, r.Author))
	}
}

// Reviews shows the average, bars per star and the reviews.
func Reviews(reviews []Review, o ReviewsOptions) ui.Element {
	c := ui.Current()
	if len(reviews) == 0 {
		panic("shop: Reviews needs reviews")
	}
	total, counts := 0, [5]int{}
	for _, r := range reviews {
		validReview("Reviews", r)
		total += r.Rating
		counts[r.Rating-1]++
	}
	def(&o.Count, "%d reviews")
	mean := float64(total) / float64(len(reviews))
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(fmt.Sprintf("%.1f", mean))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(5)), s.Padding(t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				kit.Numeric(fmt.Sprintf("%.1f", mean)).Style(s.FontSize(t.Rem(2.2)), s.FontWeight(s.Bold))
				stars(mean, t.Space(3.5))
				kit.Muted(fmt.Sprintf(o.Count, len(reviews))).Style(s.FontSize(t.Rem(0.75)))
			})
			// 生长驱动 0→1：ui.Keyframes 建一次即播，柱条宽度乘以它做由零铺开。
			g := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Justify(s.Center)).Children(func() {
				for n := 5; n >= 1; n-- {
					share := float32(counts[n-1]) / float32(len(reviews))
					ui.Row().Key(n).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						kit.Numeric(strconv.Itoa(n)).Style(s.FontSize(t.Rem(0.75)), s.Width(t.Space(3)), s.NoShrink(true))
						bar := ui.Box().Style(s.Grow(1), s.Height(t.Space(2)), s.Radius(999), s.Background(s.Palette.Surface))
						bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
							w := share * g.Get()
							if w > 0 {
								p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*w), H: r.H}, s.Palette.Warning, 999)
							}
						}))
						kit.Numeric(strconv.Itoa(counts[n-1])).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.Width(t.Space(6)), s.NoShrink(true), s.TextAlign(s.End))
					})
				}
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3))).Children(func() {
			for i, r := range reviews {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(2), 0), s.BorderColor(s.Palette.Border.Alpha(unit(i < len(reviews)-1))), s.BorderWidth(0, 0, 1, 0)).Key(i)
				kit.Stagger(root, row, i).Children(func() {
					display.Avatar(r.Author, nil).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.75))).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Text(r.Author).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							stars(float64(r.Rating), t.Space(3))
						})
						if r.Title != "" {
							ui.Text(r.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)))
						}
						ui.Text(r.Text).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.TextMuted))
					})
				})
			}
		})
	})
	return root
}
