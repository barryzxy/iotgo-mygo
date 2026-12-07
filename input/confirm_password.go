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
	root := ui.Column()
	root.Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		// A 1.0 input's Label is the accessibility name only, so both captions are
		// drawn, as every other field in this package draws its own.
		ui.Text(o.Password).Style(s.FontWeight(500))
		sig_password := ptrString(password)
		first := ui.TextInput(sig_password)
		first.Placeholder(o.Password)
		first.Password(true)
		first.Label(o.Password)
		first.Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		wireChanged(root, first, nil)
		ui.Text(o.Confirm).Style(s.FontWeight(500))
		sig_confirm := ptrString(confirm)
		second := ui.TextInput(sig_confirm)
		second.Placeholder(o.Confirm)
		second.Password(true)
		second.Label(o.Confirm)
		second.Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		wireChanged(root, second, nil)
		// Whether the two agree is state the fields move, so it is read by the
		// bindings that show the mark, never once by the view body.
		matched := func() bool {
			return sig_password.Get() != "" && sig_password.Get() == sig_confirm.Get()
		}
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			ui.Show(matched, func() {
				kit.Arrive(ui.Icon(icon.Must("check-circle")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Success)), s.Transform{Scale: 0.5}, 0)
			}, func() {
				ui.Show(func() bool { return sig_confirm.Get() != "" }, func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85)))
				})
			})
		})
		// A chime the moment the two first agree, which is what the old frame
		// loop caught by comparing against last time. Watch runs its apply once at
		// first with the zero value before, so that pass is skipped: passwords the
		// app already matched are not a change the user made.
		fresh := true
		ui.Watch(matched, func(now, before bool) {
			if fresh {
				fresh = false
				return
			}
			if now && !before {
				sound.Play(sound.Success)
			}
		})
	})
}
