package input

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConfirmPasswordOptions 调整 ConfirmPassword。
type ConfirmPasswordOptions struct {
	// Password, Confirm and Error 是调用方文案。
	Password, Confirm, Error string
}

// ConfirmPassword 比较two masked fields and draws a match mark。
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
	t := ui.Untrack(c.Theme)
	root := ui.Column()
	root.Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		// 说明：A 1.0 input's Label is the accessibility name only, so both captions are。
		// 绘制, as 每 other 字段 in this package draws its own。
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
		// Whether the two agree is state 字段s move, so it is read by the。
		// 绑定s that show the mark, never once by the view body。
		matched := func() bool {
			return sig_password.Get() != "" && sig_password.Get() == sig_confirm.Get()
		}
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			ui.Show(matched, func() {
				kit.Arrive(ui.Icon(icon.Must("check-circle")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Success)), s.Transform{Scale: 0.5}, 0)
			}, func() {
				ui.Show(func() bool { return sig_confirm.Get() != "" }, func() {
					ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85)))
				})
			})
		})
		// 说明：A chime the moment the two first agree, which is what the old frame。
		// 说明：loop caught by comparing against last time. kit.WhenMoved does that。
		// job for us: the pass that assembled 字段 reads the pair as the。
		// 说明：app left it, and only a later disagreement→agreement counts。
		kit.WhenMoved(matched, func(now, _ bool) {
			if now {
				sound.Play(sound.Success)
			}
		})
	})
}
