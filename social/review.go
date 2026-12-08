package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReviewData is one review; Title and Time are optional.
type ReviewData struct {
	ID, Title, Time string
	Author          User
	Rating          int
	Text            string
	Photos          []ui.ImageSource
}

// Review shows a star review with photos.
func Review(review ReviewData) ui.Element {
	c := ui.Current()
	validUser("Review", review.Author)
	if review.ID == "" || review.Rating < 1 || review.Rating > 5 || review.Text == "" {
		panic(fmt.Sprintf("social: Review %q needs id, text and a 1-5 rating", review.ID))
	}
	for i, photo := range review.Photos {
		if photo == nil {
			panic(fmt.Sprintf("social: Review %q photo %d is nil", review.ID, i))
		}
	}
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(2.5)), s.Padding(t.Space(3.5)))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() { byline(review.Author, review.Time, t.Space(10)) })
			stars(review.Rating, t.Space(4))
		})
		if review.Title != "" {
			ui.Text(review.Title).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill))
		}
		ui.Text(review.Text).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill))
		if len(review.Photos) == 0 {
			return
		}
		strip := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Key("photos")
		strip.Children(func() {
			shown := min(len(review.Photos), 4)
			for i, photo := range review.Photos[:shown] {
				thumb := ui.Box().Style(s.Width(t.Space(18)), s.Height(t.Space(18))).Style(s.NoShrink(true), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover)).Key(i)
				kit.Stagger(strip, thumb, i).Children(func() {
					ui.Image(func() ui.ImageSource { return photo }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
					if i == shown-1 && len(review.Photos) > shown {
						ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Text.Alpha(0.5)), s.TextColor(s.Palette.Background)).Children(func() {
							ui.Textf("+%d", len(review.Photos)-shown).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.NoShrink(true))
						})
					}
				})
			}
		})
	})
	return root
}
