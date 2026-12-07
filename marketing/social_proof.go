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

// Face is one customer avatar.
type Face struct {
	Name  string
	Photo *ui.Bitmap
}

// SocialProofOptions: Text takes the count, zero Rating hides stars.
type SocialProofOptions struct {
	Text   string
	Rating float64
}

// SocialProof is overlapping avatars and a loved-by count.
func SocialProof(faces []Face, count int, o SocialProofOptions) ui.Element {
	c := ui.Current()
	def(&o.Text, "Loved by %s studios")
	if len(faces) == 0 || len(faces) > 8 || count < len(faces) || !(o.Rating >= 0 && o.Rating <= 5) || math.IsNaN(o.Rating) {
		panic(fmt.Sprintf("marketing: SocialProof needs 1 to 8 faces, a count of at least %d and a rating of 0 to 5", len(faces)))
	}
	names := make([]string, len(faces))
	for i, f := range faces {
		names[i] = f.Name
	}
	unique("SocialProof", names)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Justify(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(func() {
			for i, f := range faces {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(f.Name))
				// TODO(mygo 1.0): .Border(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				a := avatar(f.Name, f.Photo, 9).Style(s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.Background))
				if i > 0 {
					// TODO(mygo 1.0): .MarginStart is an attribute now: put s.MarginStart(…) in the element's Style, given a signal or a function of the state
					a.MarginStart(-t.Space(2.5))
				}
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(a, s.Transform{Scale: 0.5}, time.Duration(i)*70*time.Millisecond)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			if o.Rating > 0 {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					rating(o.Rating, 14)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(decimal(o.Rating, 1)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(70)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(o.Text, number(count))).Style(s.FontSize(t.Rem(0.84)), s.NoShrink(true), s.MaxWidth(t.Space(70)), s.Wrap(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
	return root
}
