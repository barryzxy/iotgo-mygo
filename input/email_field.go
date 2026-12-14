package input

import (
	"regexp"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// EmailFieldOptions 调整 EmailField。
type EmailFieldOptions struct {
	// Placeholder 与 Error 是调用方给的文案。
	Placeholder, Error string
}

// EmailField 在焦点离开时校验邮箱地址。
func EmailField(label string, value *string, o EmailFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: EmailField needs a value")
	}
	if o.Error == "" {
		o.Error = "Enter a valid email address."
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	errText := ui.NewSignal[string]("")
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		sig_value := ptrString(value)
		in := ui.TextInput(sig_value).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		wireChanged(root, in, nil)
		// 离开字段在 1.0 里是个事件：在只跑一趟的视图体里做校验，
		// 永远抓不到第二次失焦。
		in.OnFocus(func(on bool) {
			if on {
				errText.Set("")
				return
			}
			if text := sig_value.Get(); text != "" && !emailPattern.MatchString(text) {
				errText.Set(o.Error)
			}
		})
		// 错误提示只在字段还留着错误时才站着。
		ui.Show(func() bool { return errText.Get() != "" }, func() {
			kit.Arrive(ui.Text(errText.Get).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
		})
	})
}
