package input

import (
	"strconv"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CountedFieldOptions tune a CountedField.
type CountedFieldOptions struct {
	// Placeholder is caller copy; Max is the character limit.
	Placeholder string
	Max         int
}

// CountedField counts characters and warns near the limit.
func CountedField(label string, value *string, o CountedFieldOptions) ui.Element {
	c := ui.Current()
	if o.Max == 0 {
		o.Max = 280
	}
	if value == nil || o.Max < 0 {
		panic("input: CountedField needs a value and positive limit")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sig_value := ptrString(value)
		in := ui.TextInput(sig_value).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		wireChanged(root, in, nil)
		// The count, its colour and the warning are bindings over the value: the
		// view runs once, so reading the text here would freeze at zero.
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
