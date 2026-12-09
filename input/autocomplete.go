package input

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Autocomplete 是text input with filtering styled suggestions。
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
		// 1.0's own 字段 筛选 the 列表 under the input and 跟随 it as the。
		// 说明：text changes, which is the popover, dismissal signal and match loop。
		// this component used to keep by 手。
		in := ui.Autocomplete(sig_value, suggestions)
		in.Label(label)
		in.Placeholder(label)
		in.Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		// 说明：A suggestion taken with the pointer changes the text without a key behind。
		// it, which is how the 提示音 the old 手-made 行 played is told from。
		// 输入 here。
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
