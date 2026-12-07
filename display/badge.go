package display

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BadgeVariant is a Badge's semantic color.
type BadgeVariant int

// Badge variants.
const (
	BadgeNeutral BadgeVariant = iota
	BadgeAccent
	BadgeSuccess
	BadgeWarning
	BadgeDanger
)

// BadgeOptions tune a Badge.
type BadgeOptions struct {
	// Variant chooses the badge color.
	Variant BadgeVariant
	// Icon is a kebab icon name before the text.
	Icon string
}

// Badge is a small semantic pill popping in.
func Badge(text string, o BadgeOptions) ui.Element {
	c := ui.Current()
	if o.Variant < BadgeNeutral || o.Variant > BadgeDanger {
		panic("display: Badge variant out of range")
	}
	t := c.Theme()
	bg, fg, border := s.Palette.Surface, s.Palette.Text, s.Palette.Border
	switch o.Variant {
	case BadgeAccent:
		bg, fg, border = s.Palette.Accent, s.Palette.AccentText, s.Palette.Accent
	case BadgeSuccess:
		bg, fg, border = s.Palette.Success, s.Palette.AccentText, s.Palette.Success
	case BadgeWarning:
		bg, fg, border = s.Palette.Warning, s.Palette.AccentText, s.Palette.Warning
	case BadgeDanger:
		bg, fg, border = s.Palette.Danger, s.Palette.AccentText, s.Palette.Danger
	}
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetChip.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Padding(theme.InsetChip.Pad()), s.Radius(999), s.Background(bg), s.TextColor(fg), s.BorderWidth(1), s.BorderColor(border)).Children(func() {
		if o.Icon != "" {
			ui.Icon(icon.Must(o.Icon)).Style(s.Width(12), s.Height(12)).Style(s.TextColor(fg), s.NoShrink(true))
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(t.Rem(0.85)))
	})
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, s.Transform{Scale: 0.8}, 0)
}
