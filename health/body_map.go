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
		figure := ui.Box().Size(44*u, 70*u).Style(style.NoShrink(true)).Role(ui.RoleRadioGroup)
		figure.Children(func() {
			for i, s := range shapes {
				on := *region == i
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Left(s[0] * u) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Top(s[1] * u) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Radius(min(s[4]*u, 999)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(o.Names[i]).Role(ui.RoleRadio).Checked(on).Style(style.Position(style.Absolute), style.Left(s[0]*u), style.Top(s[1]*u), style.Radius(min(s[4]*u, 999))).Size(s[2]*u, s[3]*u))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.SurfaceHover.Mix(t.Border, unit(b.Hovered())).Mix(style.Palette.Danger.Alpha(0.75), unit(on)), ui.Snappy))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				b.Border(1, b.AnimateColor("line", t.Border.Mix(t.Danger, unit(on)), ui.Snappy))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(b, style.Transform{Scale: 0.8}, 0)
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*region = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("BodyMap", "picked", "region", i)
				}
			}
		})
		c.Key(*region)
		if *region >= 0 {
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(kit.Chip(o.Names[*region], style.Palette.Danger), style.Transform{Scale: 0.7}, 0)
		} else {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Prompt).Style(style.FontSize(t.Rem(0.78)), style.NoShrink(true))
		}
	})
	return root
}
