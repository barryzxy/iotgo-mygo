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
	// Password、Confirm 与 Error 是调用方给的文案。
	Password, Confirm, Error string
}

// ConfirmPassword 比较两个掩码输入框，并画出一致标记。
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
		// 1.0 输入框的 Label 只是无障碍名，所以两行标题都得自己画，
		// 本包其他字段也是如此。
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
		// 两者是否一致是字段在动的状态，只能由显示标记的绑定去读，
		// 视图体读一次就定死了。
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
		// 在两者首次一致的那一瞬响一声——旧的每帧循环靠与上一轮比较来捕捉。
		// kit.WhenMoved 替我们干这活：装配字段那一趟读到的是应用留下的原值，
		// 只有后来「不一致→一致」才算数。
		kit.WhenMoved(matched, func(now, _ bool) {
			if now {
				sound.Play(sound.Success)
			}
		})
	})
}
