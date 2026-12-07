package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// YesNoOptions tune a YesNo.
type YesNoOptions struct {
	// Yes and No label the buttons; "Yes", "No".
	Yes, No string
}

// YesNo is joined buttons; -1 unanswered, 0 no, 1 yes.
func YesNo(label string, value *int, o YesNoOptions) ui.Element {
	c := ui.Current()
	if label == "" || value == nil || *value < -1 || *value > 1 {
		panic("choice: YesNo needs a label and a value from -1 to 1")
	}
	if o.Yes == "" {
		o.Yes = "Yes"
	}
	if o.No == "" {
		o.No = "No"
	}
	t := c.Theme()
	changed := false
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.RadioGroup(func() {
		for _, v := range []int{1, 0} {
			name, tint := o.Yes, s.Palette.Success
			if v == 0 {
				name, tint = o.No, s.Palette.Danger
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(v)
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Radius - t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.RadioBase(value, v).Label(name).Style(s.Padding(t.Space(1.5), t.Space(5)), s.Radius(t.Radius-t.Space(0.5)))
			bg, fg := s.Color{}, s.Palette.Text
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if *value == v {
				bg, fg = tint.Alpha(0.16), tint
			} else if b.Hovered() {
				bg = s.Palette.SurfaceHover
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Background(b.AnimateColor("bg", bg, quick)).TextColor(b.AnimateColor("fg", fg, quick))
			kit.Press(b).Children(func() { ui.Text(name).Style(s.FontWeight(s.Bold)) })
			changed = kit.Changed(b, sound.Select) || changed
		}
	}).Label(label).Style(s.Direction(s.Horizontal), s.AlignSelf(s.Start), s.Gap(t.Space(0.5)), s.Padding(t.Space(0.5)), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border))
	if changed {
		root.SetChanged()
		kit.Log("YesNo", "answered", "value", *value)
	}
	return root
}
