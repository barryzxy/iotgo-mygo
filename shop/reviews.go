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
	t := c.Theme()
	root := kit.Card().FillWidth().Role(ui.RoleGroup).Label(fmt.Sprintf("%.1f", mean))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(5)), s.Padding(t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				kit.Numeric(fmt.Sprintf("%.1f", mean)).FontSize(t.Rem(2.2)).Bold()
				stars(mean, t.Space(3.5))
				kit.Muted(fmt.Sprintf(o.Count, len(reviews))).FontSize(t.Rem(0.75))
			})
			g := root.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Justify(s.Center)).Children(func() {
				for n := 5; n >= 1; n-- {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(n)
					share := float32(counts[n-1]) / float32(len(reviews))
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						kit.Numeric(strconv.Itoa(n)).FontSize(t.Rem(0.75)).Width(t.Space(3)).Shrink(0)
						// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						bar := ui.Box().Style(s.Grow(1), s.Height(t.Space(2)), s.Radius(999), s.Background(s.Palette.Surface))
						// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
						w := bar.AnimateTo("share", share, ui.Smooth) * g
						bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
							if w > 0 {
								p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*w), H: r.H}, s.Palette.Warning, 999)
							}
						}))
						kit.Numeric(strconv.Itoa(counts[n-1])).FontSize(t.Rem(0.75)).TextColor(s.Palette.TextMuted).Width(t.Space(6)).Shrink(0).TextAlign(s.End)
					})
				}
			})
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3))).Children(func() {
			for i, r := range reviews {
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .BorderColor(s.Palette.Border.Alpha(unit(i < len(reviews)-1))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(2), 0), s.BorderColor(s.Palette.Border.Alpha(unit(i < len(reviews)-1))), s.BorderWidth(0, 0, 1, 0))
				kit.Stagger(root, row, i).Children(func() {
					display.Avatar(r.Author, nil).Size(t.Space(8), t.Space(8)).FontSize(t.Rem(0.7)).Shrink(0)
					// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.75))).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(r.Author).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							stars(float64(r.Rating), t.Space(3))
						})
						if r.Title != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(r.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)))
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(r.Text).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.TextMuted))
					})
				})
			}
		})
	})
	return root
}
