package overlay

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BottomSheetOptions tune a BottomSheet.
type BottomSheetOptions struct {
	// Heights are snap heights, rising; nil gives two.
	Heights []float32
}

// BottomSheet is dragged between snap heights, or down to close.
func BottomSheet(title string, open *bool, snap *int, o BottomSheetOptions, content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	hs := o.Heights
	if hs == nil {
		hs = []float32{t.Space(50), t.Space(100)}
	}
	if title == "" || open == nil || snap == nil || content == nil || !valid(*snap, len(hs)) {
		panic(fmt.Sprintf("overlay: BottomSheet %q needs open, a snap and content", title))
	}
	for i, h := range hs {
		if h <= 0 || math.IsInf(float64(h), 0) || math.IsNaN(float64(h)) || (i > 0 && h <= hs[i-1]) {
			panic(fmt.Sprintf("overlay: BottomSheet %q heights must be finite, positive and rising", title))
		}
	}
	top := hs[len(hs)-1]
	root := ui.Box()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	drag := ui.Local(root, "drag", func() ui.Point { return ui.Point{Y: top - hs[*snap]} })
	last := ui.Local(root, "snap", func() int { return *snap })
	if *snap != *last || !*open {
		*last, *drag = *snap, ui.Point{Y: top - hs[*snap]}
	}
	// Rest at a snap height, or fully down to close.
	nearest := func(p ui.Point) ui.Point {
		best := top
		for _, h := range hs {
			if math.Abs(float64(top-h-p.Y)) < math.Abs(float64(best-p.Y)) {
				best = top - h
			}
		}
		return ui.Point{Y: best}
	}
	shut := func() {
		*open = false
		root.SetChanged()
	}
	settle := func(to int) {
		*snap, *last = to, to
		*drag = ui.Point{Y: top - hs[to]}
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("BottomSheet", "snapped", "index", to)
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if *open {
		ui.Overlay(func() {
			back := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Justify(s.End)).Modal()
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			kit.Arrive(back.Style(s.Background(kit.Shade(0.3))), s.Transform{}, 0)
			back.Children(func() {
				// TODO(mygo 1.0): .Height(top) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				sheet := ui.Column().Style(s.Width(s.Fill), s.Height(top), s.Padding(theme.InsetSection.Pad()), s.Gap(t.Space(3)), s.Radius(t.Radius*2), s.Background(s.Palette.
					Background), s.Shadow(s.BoxShadow{X: 0, Y: -4, Blur: 24, Spread: 0, Color: kit.Shade(0.2)})).Role(ui.RoleDialog).Label(title).
					Draggable(drag, ui.DraggableOptions{Axis: ui.Vertical, Snap: nearest, Animation: ui.Snappy, Bounds: &ui.Rect{H: top}})
				kit.Arrive(sheet, s.Transform{Y: top}, 0).Children(func() {
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					grip := kit.Press(ui.ButtonBase().Label(title).Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(t.Space(1))))
					grip.Children(func() {
						ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(1))).Style(s.Radius(999), s.Background(s.Palette.Border))
					})
					// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
					switch {
					case grip.Shortcut(0, ui.KeyUp) && *snap < len(hs)-1:
						settle(*snap + 1)
					case grip.Shortcut(0, ui.KeyDown) && *snap > 0:
						settle(*snap - 1)
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
					content()
				})
				if kit.Resting(sheet) && drag.Y != top-hs[*snap] {
					if drag.Y >= top {
						sound.Play(sound.Swipe)
						shut()
					} else {
						for i, h := range hs {
							if drag.Y == top-h {
								settle(i)
							}
						}
					}
				}
				// TODO(mygo 1.0): PressedOutside() is gone: run the code in .OnPressOutside(func() { … })
				if sheet.PressedOutside() || back.OverlayShortcut(0, ui.KeyEscape) {
					shut()
				}
			})
		})
	}
	moved(root, *open, "BottomSheet")
	return root
}
