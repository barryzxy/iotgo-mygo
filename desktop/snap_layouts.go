package desktop

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SnapLayoutsOptions word areas: layout, then area number.
type Snap struct{ Layout, Zone int }

// SnapLayoutsOptions word the areas; Zone formats layout and area.
type SnapLayoutsOptions struct{ Zone string }

// snapZones are areas as fractions: x, y, w, h.
var snapZones = [][][4]float32{
	{{0, 0, 0.5, 1}, {0.5, 0, 0.5, 1}},
	{{0, 0, 0.66, 1}, {0.66, 0, 0.34, 1}},
	{{0, 0, 1.0 / 3, 1}, {1.0 / 3, 0, 1.0 / 3, 1}, {2.0 / 3, 0, 1.0 / 3, 1}},
	{{0, 0, 0.5, 0.5}, {0.5, 0, 0.5, 0.5}, {0, 0.5, 0.5, 0.5}, {0.5, 0.5, 0.5, 0.5}},
}

// SnapLayouts picks an area of a window layout; cue Select.
func SnapLayouts(picked *Snap, o SnapLayoutsOptions) ui.Element {
	c := ui.Current()
	def(&o.Zone, "Layout %d, area %d")
	if picked == nil || picked.Layout < -1 || picked.Layout >= len(snapZones) ||
		(picked.Layout >= 0 && (picked.Zone < 0 || picked.Zone >= len(snapZones[picked.Layout]))) {
		panic(fmt.Sprintf("desktop: SnapLayouts needs a known layout and area, got %v", picked))
	}
	t := c.Theme()
	w, h, gap := t.Space(26), t.Space(16), t.Space(0.75)
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Radius(t.Radius*2), s.Background(s.Palette.SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.12)})).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.95}, 0)
	return root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for li, zones := range snapZones {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(li)
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			frame := ui.Box().Size(w, h).Style(s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			kit.Stagger(root, frame, li).Children(func() {
				in, ih := w-2*t.Space(1), h-2*t.Space(1)
				for zi, z := range zones {
					c.Key(zi)
					on := picked.Layout == li && picked.Zone == zi
					// TODO(mygo 1.0): .Left(t.Space(1) + z[0]*in + gap/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Top(t.Space(1) + z[1]*ih + gap/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := ui.ButtonBase().Label(fmt.Sprintf(o.Zone, li+1, zi+1)).Checked(on).Style(s.Position(s.Absolute), s.Left(t.Space(1)+z[0]*in+gap/2), s.Top(t.Space(1)+z[1]*ih+gap/2), s.Radius(t.Radius*0.5)).Size(z[2]*in-gap, z[3]*ih-gap)
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", t.Border.Mix(s.Palette.Accent.Alpha(0.5), unit(b.Hovered())).Mix(t.Accent, unit(on)), ui.Snappy))
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if b.Clicked() && !on {
						*picked = Snap{li, zi}
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("SnapLayouts", "picked", "layout", li, "zone", zi)
					}
				}
			})
		}
	})
}
