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
	// Image follows a function of its source in 1.0, not an ImageSource value.
	box.Children(func() {
		ui.Image(func() ui.ImageSource { return u.Avatar }).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
	})
	return kit.Arrive(box, style.Transform{}, 0)
}

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	t := c.Theme()
	root := ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Overflow(style.Clip))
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

// localeNow is the format numbers use. Read it while the view is made, and once:
// a binding runs outside that pass, where ui.Current panics, so components capture
// the locale here and hand it to grouped (display.Metric does the same).
func localeNow() string {
	c := ui.Current()
	// Region is a Reader in 1.0; Peek reads it without subscribing the build pass.
	return c.Region().Peek().FormatLocale(c.Locale())
}

// number groups an integer for the current locale.
func number(n any) string { return grouped(localeNow(), n) }

// grouped formats an integer for a locale captured during render, so it is safe to
// call from a binding.
func grouped(locale string, n any) string {
	return i18n.FormatNumber(locale, n, i18n.NumberOptions{Integer: true})
}

// ptrBool mirrors *ptr in a signal for reactive UI: the view is assembled once,
// so the face follows the signal while the signal writes the host pointer back,
// leaving callers' *bool API untouched.
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("social: nil bool state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ bool) { *ptr = v })
	return sig
}

// ptrInt mirrors *ptr in a signal, as ptrBool does for bools.
func ptrInt(ptr *int) *ui.Signal[int] {
	if ptr == nil {
		panic("social: nil int state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ int) { *ptr = v })
	return sig
}

// ptrString mirrors *ptr in a signal, as ptrBool does for bools.
func ptrString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("social: nil string state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ string) { *ptr = v })
	return sig
}

// // ptrMap mirrors one key of a host map in a signal: a map
// // is not comparable, so it cannot be a signal's value, while a key
// // of it can.
func ptrMap(m map[string]bool, id string) *ui.Signal[bool] {
	if m == nil {
		panic("social: nil map state")
	}
	sig := ui.NewSignal(m[id])
	ui.Watch(sig.Get, func(v, _ bool) { m[id] = v })
	return sig
}

// follow is a filled pill, outlined and checked once on.
//
// off and onText are the two faces' words; labelFmt words the accessibility name
// from the shown text and the person's name ("%s %s" gives "Follow Ana"), and an
// empty name leaves the text alone as the label. on is the caller's mirrored
// state: the view is assembled once, so text, icon and fill all follow the signal
// rather than a bool read at build time.
func follow(labelFmt, name, off, onText, mark string, on *ui.Signal[bool]) ui.Element {
	c := ui.Current()
	t := c.Theme()
	hovered := ui.NewSignal(false)
	// The shown word is a binding, so the same pill reads Follow then Following.
	text := func() string {
		if on.Get() {
			return onText
		}
		return off
	}
	label := text
	if name != "" {
		label = func() string { return fmt.Sprintf(labelFmt, text(), name) }
	}
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1), t.Space(3)), style.Radius(999), style.NoShrink(true)).Checked(on))
	b.OnHover(hovered.Set)
	// Hover and the filled state both move the face, so one animated color reads
	// the two signals each frame instead of mixing values frozen at build time.
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		hover := unit(hovered.Get())
		return t.Accent.Mix(t.AccentHover, hover).Mix(t.Background.Mix(t.SurfaceHover, hover), unit(on.Get()))
	}, ui.Snappy).Get))
	b.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.AccentText.Mix(t.Text, unit(on.Get())) }, ui.Snappy).Get))
	b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.Border, unit(on.Get())) }, ui.Snappy).Get))
	return b.Children(func() {
		ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center)).Children(func() {
			// Show swaps the branch as the signal turns, which is what remounted
			// the keyed glyph before: the check arrives instead of appearing.
			ui.Show(on, func() {
				kit.Arrive(glyph("check", 14), style.Transform{Scale: 0.4}, 0)
			}, func() {
				glyph(mark, 14)
			})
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
			kit.Arrive(box, style.Transform{Scale: 0.4}, time.Duration(i)*50*time.Millisecond)
		}
	})
}
