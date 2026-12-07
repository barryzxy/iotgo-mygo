package input

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConfirmPasswordOptions tune a ConfirmPassword.
type ConfirmPasswordOptions struct {
	// Password, Confirm and Error are caller copy.
	Password, Confirm, Error string
}

// ConfirmPassword compares two masked fields and draws a match mark.
func ConfirmPassword(password, confirm *string, o ConfirmPasswordOptions) ui.Element {
	c := ui.Current()
	if password == nil || confirm == nil {
		panic("input: ConfirmPassword needs both values")
	}
	if o.Password == "" {
		o.Password = "Password"
	}
	if o.Confirm == "" {
		o.Confirm = "Confirm password"
	}
	if o.Error == "" {
		o.Error = "Passwords do not match."
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	wasMatch := ui.Local(root, "match", func() bool { return false })
	return root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		first := ui.TextInput(password).Placeholder(o.Password).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Label(o.Password)
		first.Password()
		changedFirst := changed(root, first)
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		second := ui.TextInput(confirm).Placeholder(o.Confirm).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Label(o.Confirm)
		second.Password()
		changedSecond := changed(root, second)
		changedNow := changedFirst || changedSecond
		match := *password != "" && *password == *confirm
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if match {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(ui.Icon(icon.Must("check-circle")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Success)), s.Transform{Scale: 0.5}, 0)
			} else if *confirm != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85)))
			}
		})
		if match != *wasMatch {
			*wasMatch = match
			if match && changedNow {
				sound.Play(sound.Success)
			}
		}
	})
}
