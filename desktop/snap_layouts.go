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
	def(&o.Zone, "Layout %d, area %d")
	if picked == nil || picked.Layout < -1 || picked.Layout >= len(snapZones) ||
		(picked.Layout >= 0 && (picked.Zone < 0 || picked.Zone >= len(snapZones[picked.Layout]))) {
		panic(fmt.Sprintf("desktop: SnapLayouts needs a known layout and area, got %v", picked))
	}
	t := theme()
	// 选中的区域同样两头写：点一处写进调用者的字段，外部换值也回到界面。
	// 若在装配时算一次 on，第二次点同一区域仍会当作新选择、再响一次。
	cur := host(picked)
	w, h, gap := t.Space(26), t.Space(16), t.Space(0.75)
	root := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Radius(t.Radius*2), s.Background(t.SurfaceHover), s.BorderWidth(1), s.BorderColor(t.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.12)})).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Scale: 0.95}, 0)
	return root.Children(func() {
		for li, zones := range snapZones {
			frame := ui.Box().Style(s.Width(w), s.Height(h)).Style(s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(t.Background), s.BorderWidth(1), s.BorderColor(t.Border)).Key(li)
			kit.Stagger(root, frame, li).Children(func() {
				in, ih := w-2*t.Space(1), h-2*t.Space(1)
				for zi, z := range zones {
					on := func() bool { return cur.Get() == (Snap{li, zi}) }
					b := ui.ButtonBase().Label(fmt.Sprintf(o.Zone, li+1, zi+1)).Checked(on).Style(s.Position(s.Absolute), s.Left(t.Space(1)+z[0]*in+gap/2), s.Top(t.Space(1)+z[1]*ih+gap/2), s.Radius(t.Radius*0.5)).Style(s.Width(z[2]*in-gap), s.Height(z[3]*ih-gap)).Key(zi)
					bHot := kit.Hover(

						b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Border.Mix(t.Accent.Alpha(0.5), unit(bHot.Get())).Mix(t.Accent, unit(on()))
					}, ui.Snappy).Get))
					b.OnClick(func() {
						if !on() {
							cur.Set(Snap{li, zi})
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("SnapLayouts", "picked", "layout", li, "zone", zi)
						}
					})
				}
			})
		}
	})
}
