// Package social holds social networking components.
package social

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// User is one social profile.
type User struct {
	ID, Name, Handle, Bio string
	Avatar, Cover         ui.ImageSource
}

// PostData is a post; Likes excludes the viewer.
type PostData struct {
	ID, Text, Time          string
	Author                  User
	Media                   ui.ImageSource
	Likes, Comments, Shares int
}

// PostState is one post's interaction state.
type PostState struct {
	Liked, Saved bool
	Action       string
}

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func validUser(component string, u User) {
	if u.ID == "" || u.Name == "" {
		panic(fmt.Sprintf("social: %s user %q (%q) needs id and name", component, u.Name, u.ID))
	}
}

func validPost(component string, p PostData) {
	validUser(component, p.Author)
	if p.ID == "" || p.Text == "" || p.Likes < 0 || p.Comments < 0 || p.Shares < 0 {
		panic(fmt.Sprintf("social: %s post %q needs id, text and counts", component, p.ID))
	}
}

// unique panics on an empty or repeated id.
func unique(component string, ids []string) {
	seen := map[string]bool{}
	for _, id := range ids {
		if id == "" || seen[id] {
			panic(fmt.Sprintf("social: %s has an empty or repeated %q", component, id))
		}
		seen[id] = true
	}
}

// avatar is a photo or colored initials, size DIP wide.
func avatar(u User, size float32) ui.Element {
	if u.Avatar == nil {
		return display.Avatar(u.Name, nil).Style(style.Width(size), style.Height(size)).Style(style.FontSize(size*0.36), style.NoShrink(true), style.AlignSelf(style.Center))
	}
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Radius(999), style.Overflow(style.Clip), style.Background(style.Palette.SurfaceHover), style.AlignSelf(style.Center))
	box.Children(func() { ui.Image(u.Avatar).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill)) })
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(box, style.Transform{}, 0)
}

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	t := c.Theme()
	root := ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Overflow(style.Clip))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
}

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// ring is a circle starting at the top, clockwise.
func ring(cx, cy, r float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-r)
	p.CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubeTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubeTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	return p.Close()
}

// number groups an integer for the current locale.
func number(n any) string {
	c := ui.Current()
	return i18n.FormatNumber(c.Region().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
}

// follow is a filled pill, outlined and checked once on.
func follow(label, text, mark string, on bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1), t.Space(3)), style.Radius(999), style.NoShrink(true)).Checked(on))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	hover := unit(b.Hovered())
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.Accent.Mix(t.AccentHover, hover).Mix(t.Background.Mix(t.SurfaceHover, hover), unit(on))
	}, ui.Snappy).Get))
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	b.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.AccentText.Mix(t.Text, unit(on)) }, ui.Snappy).Get))
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.Border, unit(on)) }, ui.Snappy).Get))
	return b.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(on)
			if on {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(glyph("check", 14), style.Transform{Scale: 0.4}, 0)
			} else {
				glyph(mark, 14)
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.NoShrink(true))
		})
	})
}

// byline is an author's avatar, name, handle and time.
func byline(u User, when string, size float32) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
		avatar(u, size)
		// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.25))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(u.Name).Style(style.FontSize(t.Rem(0.88)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center), style.TextColor(style.Palette.TextMuted)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(u.Handle).Style(style.FontSize(t.Rem(0.75)), style.MinWidth(0), style.SingleLine(true))
				if when != "" {
					ui.Box().Style(style.Width(t.Space(0.75)), style.Height(t.Space(0.75))).Style(style.NoShrink(true), style.Radius(999), style.Background(style.Palette.TextMuted))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(when).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
				}
			})
		})
	})
}

// star is a five-pointed star path inside r.
func star(r ui.Rect) *ui.Path {
	var p ui.Path
	cx, cy, outer := r.X+r.W/2, r.Y+r.H*0.53, r.W/2
	for i := range 10 {
		rad := outer
		if i%2 == 1 {
			rad = outer * 0.45
		}
		a := float64(i)*math.Pi/5 - math.Pi/2
		x, y := cx+rad*float32(math.Cos(a)), cy+rad*float32(math.Sin(a))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p.Close()
}

// stars draws five stars, rating of them filled.
func stars(rating int, size float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Gap(t.Space(0.5)), style.NoShrink(true))
	return row.Children(func() {
		for i := range 5 {
			box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true)).Key(i)
			ink := style.Palette.Border
			if i < rating {
				ink = style.Palette.Warning
			}
			box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) { p.FillPath(star(r), ink) }))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(box, style.Transform{Scale: 0.4}, time.Duration(i)*50*time.Millisecond)
		}
	})
}
