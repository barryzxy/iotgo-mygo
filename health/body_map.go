package health

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BodyMapOptions word the figure; Names run head to left leg.
type BodyMapOptions struct {
	Title, Prompt string
	Names         [7]string
}

// BodyMap picks a region on a front-facing figure; cue Select.
func BodyMap(region *int, o BodyMapOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Where does it hurt?")
	if region == nil || *region < -1 || *region > 6 {
		panic(fmt.Sprintf("health: BodyMap %q needs a region of -1 to 6", o.Title))
	}
	def(&o.Prompt, "Tap an area")
	for i, n := range [...]string{"Head", "Chest", "Abdomen", "Right arm", "Left arm", "Right leg", "Left leg"} {
		def(&o.Names[i], n)
	}
	sel := ptrInt(region)
	t := c.Theme()
	u := t.Space(1)
	// Front view: the person's right is the viewer's left.
	shapes := [7][5]float32{
		{17, 0, 10, 10, 999}, {12, 12, 20, 14, 3}, {13, 27, 18, 13, 3},
		{4, 12, 7, 26, 3}, {33, 12, 7, 26, 3}, {13, 41, 8.5, 28, 3}, {22.5, 41, 8.5, 28, 3},
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4)), style.Align(style.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Title).Style(style.FontSize(t.Rem(0.9)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
		figure := ui.Box().Style(style.Width(44*u), style.Height(70*u)).Style(style.NoShrink(true)).Role(ui.RoleRadioGroup)
		figure.Children(func() {
			for i, s := range shapes {
				b := kit.Press(ui.ButtonBase().Label(o.Names[i]).Role(ui.RoleRadio).Checked(func() bool { return sel.Get() == i }).Style(style.Position(style.Absolute), style.Left(s[0]*u), style.Top(s[1]*u), style.Radius(min(s[4]*u, 999))).Style(style.Width(s[2]*u), style.Height(s[3]*u))).Key(i)
				hot := wireHover(b)
				b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
					return t.SurfaceHover.Mix(t.Border, unit(hot.Get())).Mix(style.Palette.Danger.Alpha(0.75), unit(sel.Get() == i))
				}, ui.Snappy).Get))
				b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Danger, unit(sel.Get() == i)) }, ui.Snappy).Get))
				kit.Arrive(b, style.Transform{Scale: 0.8}, 0)
				b.OnClick(func() {
					if sel.Get() != i {
						sel.Set(i)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("BodyMap", "picked", "region", i)
					}
				})
			}
		})
		// 选中的区名要跟着换，芯片又是纯文本参数，所以按 sel 重建整块，
		// 而不是像旧写法那样靠 c.Key(*region) 让上层重装配。
		ui.DynamicOn(sel.Get, func(r int) {
			if r >= 0 {
				kit.Arrive(kit.Chip(o.Names[r], style.Palette.Danger), style.Transform{Scale: 0.7}, 0).Key(r)
			} else {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Prompt).Style(style.FontSize(t.Rem(0.78)), style.NoShrink(true))
			}
		})
	})
	return root
}
