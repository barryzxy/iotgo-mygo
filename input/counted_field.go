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
		in := ui.TextInput(value).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		changed(root, in)
		n := utf8.RuneCountInString(*value)
		color := s.Palette.TextMuted
		if n >= int(float64(o.Max)*0.9) {
			color = s.Palette.Warning
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		counter := kit.Muted(strconv.Itoa(n)+"/"+strconv.Itoa(o.Max)).Style(s.AlignSelf(s.End), s.FontSize(t.Rem(0.85)))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		counter.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return color }, ui.Snappy).Get))
	})
}
