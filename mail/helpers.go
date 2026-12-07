// Package mail holds mail and communication components.
package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mail is one message summary and body; Attached marks files.
type Mail struct {
	ID, Sender, Subject, Preview, Body, Time string
	Unread, Attached                         bool
}

// Contact is a person; Phone and Role are optional.
type Contact struct {
	ID, Name, Email, Phone, Role string
}

// Participant is one call participant.
type Participant struct {
	ID, Name        string
	Muted, Speaking bool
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

func validMail(component string, m Mail) {
	if m.ID == "" || m.Sender == "" || m.Subject == "" || m.Time == "" {
		panic(fmt.Sprintf("mail: %s message %q needs id, sender, subject, and time", component, m.ID))
	}
}

func validContact(component string, p Contact) {
	if p.ID == "" || p.Name == "" || p.Email == "" {
		panic(fmt.Sprintf("mail: %s contact %q needs id, name, and email", component, p.ID))
	}
}

// unique panics when names repeat or are empty.
func unique(component string, names []string) {
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || seen[name] {
			panic(fmt.Sprintf("mail: %s has an empty or repeated %q", component, name))
		}
		seen[name] = true
	}
}

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup), style.Transform{Y: t.Space(2)}, 0)
}

// glyph is a small icon in the current text color.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// tile is a tinted rounded icon square.
func tile(name string, ink style.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).Children(func() { glyph(name, 16) })
}

// avatar is a person's circle, units theme spaces wide.
func avatar(name string, units float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .FontSize(t.Rem(units * 0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return display.Avatar(name, nil).Style(style.Width(t.Space(units)), style.Height(t.Space(units))).Style(style.FontSize(t.Rem(units*0.08)), style.NoShrink(true), style.AlignSelf(style.Center))
}

// rowInk is a row's animated hover and selected tint.
func rowInk(t *ui.Theme, e ui.Element, on bool) ui.Element {
	return e.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.Background.Mix(t.SurfaceHover, unit(e.Hovered())).Mix(t.Accent.Alpha(0.1), unit(on))
	}, ui.Snappy).Get))
}

// row is a full-width pressable list row.
func row(label string, on bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(style.Fill), style.Align(style.Stretch), style.Padding(t.Space(2), t.Space(2.5)), style.Radius(t.Radius)).Checked(on))
	return rowInk(t, b, on)
}

// toggle is a labeled switch with a sliding knob.
func toggle(label string, on bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(t.Space(9)), style.Height(t.Space(5))).Style(style.NoShrink(true), style.Radius(999)).Checked(on))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	return track(b, on, b.Hovered())
}

// track paints e as a switch with a sliding knob.
func track(e ui.Element, on, hover bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	e.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.SurfaceHover.Mix(t.Border, 0.6*unit(hover)).Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
	x := e.AnimateTo("knob", unit(on), ui.Snappy)
	pad := t.Space(0.5)
	return e.Draw(func(p *ui.Painter, r ui.Rect) {
		d := r.H - 2*pad
		p.Fill(ui.Rect{X: r.X + pad + x*(r.W-r.H), Y: r.Y + pad, W: d, H: d}, style.Palette.Background, d/2)
	})
}

// roundAction is a round icon button captioned below.
func roundAction(label, mark string, bg, ink style.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Direction(style.Vertical), style.Align(style.Center), style.Gap(t.Space(1.5)), style.NoShrink(true)))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	hover := unit(b.Hovered())
	return b.Children(func() {
		circle := ui.Box().Style(style.Width(t.Space(12)), style.Height(t.Space(12))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.TextColor(ink))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		circle.Style(style.Background(ui.AnimateColorTo(func() style.Color { return bg.Mix(t.Text, 0.1*hover) }, ui.Snappy).Get)).Children(func() {
			kit.Arrive(glyph(mark, 18), style.Transform{Scale: 0.6}, 0).Key(mark)
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.FontSize(t.Rem(0.72)), style.NoShrink(true))
	})
}

// timeChoice is a row offering one time.
func timeChoice(label, mark, when string, on, off bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := row(label, on).Disabled(off)
	b.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
			glyph(mark, 16).Style(style.TextColor(style.Palette.Accent))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(when).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(on)
			if on {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(glyph("check", 14).Style(style.TextColor(style.Palette.Accent)), style.Transform{Scale: 0.5}, 0)
			}
		})
	})
	return b
}

func bytes(n int64) string {
	if n < 0 {
		panic("mail: attachment size must not be negative")
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	value := float64(n)
	for _, suffix := range []string{"KB", "MB", "GB", "TB"} {
		value /= unit
		if value < unit {
			return fmt.Sprintf("%.1f %s", value, suffix)
		}
	}
	return fmt.Sprintf("%.1f PB", value/unit)
}
