package input

import (
	"strconv"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CountedFieldOptions 调整 CountedField。
type CountedFieldOptions struct {
	// Placeholder 是调用方给的文案；Max 是字数上限。
	Placeholder string
	Max         int
}

// CountedField 统计字数，并在逼近上限时提醒。
func CountedField(label string, value *string, o CountedFieldOptions) ui.Element {
	c := ui.Current()
	if o.Max == 0 {
		o.Max = 280
	}
	if value == nil || o.Max < 0 {
		panic("input: CountedField needs a value and positive limit")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		sig_value := ptrString(value)
		in := ui.TextInput(sig_value).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		wireChanged(root, in, nil)
		// 字数、它的颜色和那句提醒都是绑在值上的：视图只跑一趟，
		// 在这里直读文字会冻在零上。
		count := ui.NewMemo(func() int { return utf8.RuneCountInString(sig_value.Get()) })
		counter := kit.Muted(func() string { return strconv.Itoa(count.Get()) + "/" + strconv.Itoa(o.Max) })
		counter.Style(s.AlignSelf(s.End), s.FontSize(t.Rem(0.85)))
		counter.Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
			if count.Get() >= int(float64(o.Max)*0.9) {
				return s.Palette.Warning
			}
			return s.Palette.TextMuted
		}, ui.Snappy).Get))
	})
}
