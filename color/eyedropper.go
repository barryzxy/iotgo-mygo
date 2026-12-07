package color

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Eyedropper picks a color from a strip under the pointer.
func Eyedropper(label string, colors []s.Color, value *s.Color) ui.Element {
	c := ui.Current()
	if label == "" || len(colors) == 0 || value == nil {
		panic("color: Eyedropper needs a label, colors and a color")
	}
	t := c.Theme()
	w, h := t.Space(64), t.Space(10)
	cell := w / float32(len(colors))
	back, forth := ui.KeyLeft, ui.KeyRight
	if c.Direction() == ui.RightToLeft {
		back, forth = forth, back
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(3)), s.Align(s.Center))
	return root.Children(func() {
		strip := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(w), s.Height(h)).Style(s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Cursor(s.CursorCrosshair)))
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		at := ui.Local(strip, "at", func() int { return 0 })
		*at = min(*at, len(colors)-1)
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		switch {
		case strip.Shortcut(0, back):
			*at = max(0, *at-1)
		case strip.Shortcut(0, forth):
			*at = min(len(colors)-1, *at+1)
		}
		// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
		if x, _, over := strip.PointerPosition(); over {
			*at = min(len(colors)-1, max(0, int(x/cell)))
		}
		// TODO(mygo 1.0): this handler changes *value, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		strip.OnClick(func() {
			*value = colors[*at]
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("Eyedropper", "picked", "index", *at)
		})
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		i, focus := *at, strip.Focused() || strip.Hovered()
		strip.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			for k, col := range colors {
				p.Fill(ui.Rect{X: r.X + float32(k)*cell, Y: r.Y, W: cell + 0.5, H: r.H}, col, 0)
			}
			if focus {
				p.Border(ui.Rect{X: r.X + float32(i)*cell + 1, Y: r.Y + 1, W: cell - 2, H: r.H - 2}, s.Palette.Background, 2, t.Radius/2)
			}
		}))
		loupe := swatch(colors[i], t.Space(12), t.Space(12)).Style(s.Radius(999))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		k := 1 + 0.1*loupe.AnimateTo("hot", unit(focus), ui.Bouncy)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		loupe.Style(s.ScaleX(k), s.ScaleY(k))
		swatch(*value, t.Space(6), t.Space(6))
	})
}
