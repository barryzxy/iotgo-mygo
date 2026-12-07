package kit

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stagger arrives a row, staggered while its list is young.
func Stagger(list, row ui.Element, i int) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	born := ui.Local(list, "crychic.born", func() time.Time { return c.Now() })
	delay := ui.Local(row, "crychic.delay", func() time.Duration {
		if c.Now().Sub(*born) < time.Second {
			return time.Duration(min(i, 8)) * 40 * time.Millisecond
		}
		return 0
	})
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return Arrive(row, s.Transform{Y: c.Theme().Space(1)}, *delay)
}

// CardHead is a card's title row: icon, title, then trailing.
func CardHead(glyph, title string, trailing func()) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.BorderColor(s.Palette.
		Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Icon(icon.Must(glyph)).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		if trailing != nil {
			trailing()
		}
	})
}

// Chip is a small tinted pill; new text cross-fades.
func Chip(text string, ink s.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(theme.InsetChip.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	pill := ui.Row().Style(s.NoShrink(true), s.Padding(theme.InsetChip.Pad()), s.Radius(999), s.Background(ink.Alpha(0.12)))
	return pill.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
	})
}
