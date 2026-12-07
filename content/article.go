package content

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ArticleOptions dress an article; zero Date or Minutes hides it.
type ArticleOptions struct {
	Author, Role, Tag string
	Photo, Cover      *ui.Bitmap
	Date              time.Time
	Minutes           int
	// DateFormat is a layout; Read formats minutes.
	DateFormat, Read string
}

// Article is a title, a byline and paragraphs.
func Article(title string, body []string, o ArticleOptions) ui.Element {
	c := ui.Current()
	def(&o.DateFormat, "Jan 2, 2006")
	def(&o.Read, "%d min read")
	if strings.TrimSpace(title) == "" || strings.TrimSpace(o.Author) == "" || len(body) == 0 || o.Minutes < 0 || o.Minutes > 600 {
		panic(fmt.Sprintf("content: Article %q needs an author, paragraphs and 0 to 600 minutes", title))
	}
	for _, p := range body {
		if strings.TrimSpace(p) == "" {
			panic(fmt.Sprintf("content: Article %q has a blank paragraph", title))
		}
	}
	t := c.Theme()
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup)
	root.Children(func() {
		if o.Cover != nil {
			cover := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/5), s.Overflow(s.Clip))
			cover.Children(func() {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(ui.Image(o.Cover).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)), s.Transform{Scale: 1.06}, 0)
			})
		}
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Padding(theme.InsetSection.Pad())).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				if o.Tag != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Tag).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(ui.Text(title).Style(s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold), s.Width(s.Fill)), s.Transform{Y: t.Space(2)}, 0)
			})
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
				avatar(o.Author, o.Photo, 9)
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Author).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					date, read := "", ""
					if !o.Date.IsZero() {
						date = o.Date.Format(o.DateFormat)
					}
					if o.Minutes > 0 {
						read = fmt.Sprintf(o.Read, o.Minutes)
					}
					meta(o.Role, date, read)
				})
			})
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
			list.Children(func() {
				for i, p := range body {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					size, ink := t.Rem(0.9), s.Palette.Text.Alpha(0.86)
					if i == 0 {
						size, ink = t.Rem(1.02), s.Palette.Text
					}
					// TODO(mygo 1.0): .FontSize(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Stagger(list, ui.Text(p).Style(s.FontSize(size), s.TextColor(ink), s.LineHeight(1.65), s.Width(s.Fill)), i)
				}
			})
		})
	})
	return root
}
