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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(2.5)), s.Padding(t.Space(3.5)))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() { byline(review.Author, review.Time, t.Space(10)) })
			stars(review.Rating, t.Space(4))
		})
		if review.Title != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(review.Title).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill))
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(review.Text).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill))
		if len(review.Photos) == 0 {
			return
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("photos")
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		strip := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
		strip.Children(func() {
			shown := min(len(review.Photos), 4)
			for i, photo := range review.Photos[:shown] {
				c.Key(i)
				thumb := ui.Box().Size(t.Space(18), t.Space(18)).Style(s.NoShrink(true), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover))
				kit.Stagger(strip, thumb, i).Children(func() {
					ui.Image(photo).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
					if i == shown-1 && len(review.Photos) > shown {
						// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Text.Alpha(0.5)), s.TextColor(s.Palette.Background)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Textf("+%d", len(review.Photos)-shown).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.NoShrink(true))
						})
					}
				})
			}
		})
	})
	return root
}
