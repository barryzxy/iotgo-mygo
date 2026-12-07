package input

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PasswordFieldOptions tune a PasswordField.
type PasswordFieldOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// PasswordField masks input, reveals it and shows strength.
func PasswordField(label string, value *string, o PasswordFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: PasswordField needs a value")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	visible := ui.Local(root, "visible", func() bool { return false })
	return root.Children(func() {
		ui.Text(label).Style(style.FontWeight(500))
		row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		row.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextInputBase(value).Placeholder(o.Placeholder).Style(style.Grow(1), style.Padding(t.Space(2), t.Space(3)))
			if !*visible {
				in.Password()
			}
			changed(root, in)
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			button := ui.ButtonBase().Label("Reveal "+label).Style(style.Padding(t.Space(2)), style.TextColor(style.Palette.TextMuted))
			kit.Press(button).Children(func() {
				name := "eye"
				if *visible {
					name = "eye-off"
				}
				ui.Icon(icon.Must(name)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			})
			kit.Click(button, sound.Toggle, func() {
				*visible = !*visible
				root.SetChanged()
				kit.Log("PasswordField", "toggled", "visible", *visible)
			})
		})
		score := passwordStrength(*value)
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(t.Space(1))).Children(func() {
			for i := range 4 {
				// TODO(mygo 1.0): .Height(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				bar := ui.Box().Key(i).Style(style.Grow(1), style.Basis(0), style.Height(t.Space(1)), style.Radius(999))
				color := style.Palette.Border
				if i < score {
					color = style.Palette.Success
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				bar.Style(style.Background(ui.AnimateColorTo(func() style.Color { return color }, ui.Snappy).Get))
			}
		})
	})
}

// passwordStrength scores length and character classes.
func passwordStrength(s string) int {
	score := 0
	if len([]rune(s)) >= 8 {
		score++
	}
	var lower, upper, digit, symbol bool
	for _, r := range s {
		lower = lower || unicode.IsLower(r)
		upper = upper || unicode.IsUpper(r)
		digit = digit || unicode.IsDigit(r)
		symbol = symbol || !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}
	for _, on := range []bool{lower, upper, digit, symbol} {
		if on {
			score++
		}
	}
	return min(score, 4)
}
