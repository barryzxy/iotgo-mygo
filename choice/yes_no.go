package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// YesNoOptions tune a YesNo.
type YesNoOptions struct {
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
	t := ui.Untrack(c.Theme)
	sel := ptrInt(value)
	var group ui.Element
	group = ui.RadioGroup(func() {
		for _, v := range []int{1, 0} {
			v := v
			name, tint := o.Yes, s.Palette.Success
			if v == 0 {
				name, tint = o.No, s.Palette.Danger
			}
			b := ui.RadioBase(sel, v).Label(name).Style(s.Padding(t.Space(1.5), t.Space(5)), s.Radius(theme.Inner(t.Radius, t.Space(0.5)))).Key(v)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				if sel.Get() == v {
					return tint.Alpha(0.16)
				}
				return s.Color{}
			}, quick).Get), s.TextColor(ui.AnimateColorTo(func() s.Color {
				if sel.Get() == v {
					return tint
				}
				return s.Palette.Text
			}, quick).Get), s.Hover(s.Background(s.Palette.SurfaceHover)), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
			kit.Press(b).Children(func() { ui.Text(name).Style(s.FontWeight(s.Bold)) })
			kit.Change(b, sound.Select, func() {
				group.SetChanged()
				kit.Log("YesNo", "answered", "value", sel.Get())
			})
		}
	})
	return group.Label(label).Style(s.Direction(s.Horizontal), s.AlignSelf(s.Start), s.Gap(t.Space(0.5)), s.Padding(t.Space(0.5)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
}
