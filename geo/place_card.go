package geo

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Place is a spot; zero Rating hides the stars.
type Place struct {
	Name, Address, Icon, Hours string
	At                         Point
	Rating                     float64
	Reviews                    int
	Open                       bool
	Photo                      *ui.Bitmap
}

// checkPlace panics unless p is a named, real place.
func checkPlace(component string, p Place) {
	if strings.TrimSpace(p.Name) == "" || !(p.Rating >= 0 && p.Rating <= 5) || p.Reviews < 0 {
		panic(fmt.Sprintf("geo: %s place %q needs a name, rating 0 to 5 and reviews >= 0", component, p.Name))
	}
	valid(component, p.Name, p.At)
}

// PlaceCardOptions word the card; Reviews formats the count.
type PlaceCardOptions struct{ Open, Closed, Reviews string }

// PlaceCard shows a place with its photo, rating and hours.
func PlaceCard(p Place, o PlaceCardOptions) ui.Element {
	c := ui.Current()
	def(&o.Open, "Open")
	def(&o.Closed, "Closed")
	def(&o.Reviews, "(%s)")
	def(&p.Icon, "map-pin")
	checkPlace("PlaceCard", p)
	t := c.Theme()
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup)
	return root.Children(func() {
		if p.Photo != nil {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("photo")
			ui.Box().Style(s.Width(s.Fill), s.AspectRatio(2.4), s.Overflow(s.Clip)).Children(func() {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(ui.Image(p.Photo).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)), s.Transform{Scale: 1.08}, 0)
			})
		}
		c.Key("body")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(4))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Start)).Children(func() {
				tile(p.Icon, s.Palette.Accent, t.Space(10))
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill))
					if p.Address != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(p.Address).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.Wrap(true))
					}
				})
			})
			if p.Rating > 0 {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(strconv.FormatFloat(p.Rating, 'f', 1, 64)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true), s.SingleLine(true))
					rating(p.Rating, t.Space(3.5))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprintf(o.Reviews, number(p.Reviews))).Style(s.FontSize(t.Rem(0.74)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				})
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				state, ink := o.Closed, s.Palette.Danger
				if p.Open {
					state, ink = o.Open, s.Palette.Success
				}
				c.Key(p.Open)
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(ink.Alpha(0.12))),
					s.Transform{Scale: 0.9}, 0).Children(func() {
					ui.Box().Size(t.Space(1.5), t.Space(1.5)).Style(s.Radius(999), s.Background(ink))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(state).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
				})
				if p.Hours != "" {
					glyph("clock", 12).Style(s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(p.Hours).Style(s.FontSize(t.Rem(0.74)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				}
			})
		})
	})
}
