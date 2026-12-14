package input

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Autocomplete 是带着可过滤建议列表的文本输入框。
func Autocomplete(label string, value *string, suggestions []string) ui.Element {
	c := ui.Current()
	if value == nil || len(suggestions) == 0 {
		panic("input: Autocomplete needs a value and suggestions")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		sig_value := ptrString(value)
		// 1.0 的输入框自己在下头筛列表、随文字跟着走：弹层、消隐信号与匹配循环
		// 这三样本件都曾手写，现在不必了。
		in := ui.Autocomplete(sig_value, suggestions)
		in.Label(label)
		in.Placeholder(label)
		in.Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		// 用鼠标点一条建议会改文字但背后没有按键落下，这里就靠这一点把「选中」
		// 与「敲字」分开——旧的手写行是靠放一声提示音来分辨的。
		typing := false
		in.OnTextKey(func(k ui.TextKey) bool {
			typing = true
			return false
		})
		in.OnChange(func() {
			picked := !typing && slices.Contains(suggestions, sig_value.Get())
			typing = false
			root.SetChanged()
			sound.Play(sound.Tick)
			if picked {
				sound.Play(sound.Select)
				kit.Log("Autocomplete", "picked", "value", sig_value.Get())
				return
			}
			kit.Log("Autocomplete", "typed", "value", sig_value.Get())
		})
	})
}
