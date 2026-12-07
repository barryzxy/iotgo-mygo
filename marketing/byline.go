package marketing

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BylineOptions word the byline; zero Minutes hides read time.
type BylineOptions struct {
	Role    string
	Minutes int
	PostWords
}

// Byline is an author with the date and read time.
func Byline(author string, photo *ui.Bitmap, date time.Time, o BylineOptions) ui.Element {
	c := ui.Current()
	o.fill()
	if strings.TrimSpace(author) == "" || date.IsZero() || o.Minutes < 0 || o.Minutes > 600 {
		panic(fmt.Sprintf("marketing: Byline %q needs a date and 0 to 600 minutes", author))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1.5)}, 0).Children(func() {
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(avatar(author, photo, 10), s.Transform{Scale: 0.7}, 80*time.Millisecond)
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(author).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(44)), s.SingleLine(true))
				if o.Role != "" {
					dot()
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Role).Style(s.FontSize(t.Rem(0.78)), s.MinWidth(0), s.SingleLine(true))
				}
			})
			meta(Post{Date: date, Minutes: o.Minutes}, o.PostWords)
		})
	})
	return root
}
