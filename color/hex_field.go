package color

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HexFieldOptions tune a HexField.
type HexFieldOptions struct {
	// Invalid shows under text that is no hex color.
	Invalid string
}

// HexField edits a color as hex beside its swatch.
func HexField(label string, value *s.Color, o HexFieldOptions) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("color: HexField needs a label and a color")
	}
	def(&o.Invalid, "Use #RGB, #RRGGBB or #RRGGBBAA")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.End))
	// 文本是唯一状态：输入合法就写回调用方的颜色，不合法就把提示挂出来。
	text := ui.NewSignal(hexOf(*value))
	// 只在宿主真的换色时替换草稿；自己的合法写回不规范化文本，非法草稿也不被轮询抹掉。
	last := *value
	kit.EveryTick(func() {
		if now := *value; now != last {
			last = now
			text.Set(hexOf(now))
		}
	})
	// 读 text 就算订阅：调用它的绑定跟着输入走，不必再包一层 memo。
	parsed := func() (s.Color, bool) { return parseHex(text.Get()) }
	return root.Children(func() {
		swatchOf(func() s.Color {
			if col, ok := parsed(); ok {
				return col
			}
			return *value
		}, hexOf(*value), t.Space(9), t.Space(9))
		ui.Field(label, func() {
			in := ui.TextInput(text).Style(s.Width(t.Space(36)))
			in.OnChange(func() {
				col, ok := parseHex(text.Peek())
				if !ok || col == *value {
					return
				}
				*value = col
				last = col
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("HexField", "changed")
			})
		}).Error(func() string {
			if _, ok := parsed(); ok {
				return ""
			}
			return o.Invalid
		})
	})
}
