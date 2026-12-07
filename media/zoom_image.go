package media

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ZoomImageOptions tune a ZoomImage.
type ZoomImageOptions struct {
	// Max zoom; zero gives 4.
	Max float64
	// Height of the view; zero gives the default.
	Height  float32
	In, Out string
}

// ZoomImage zooms in quarter steps; drags pan.
func ZoomImage(label string, image *ui.Bitmap, zoom *float64, o ZoomImageOptions) ui.Element {
	c := ui.Current()
	pictures("ZoomImage", label, []*ui.Bitmap{image})
	if o.Max == 0 {
		o.Max = 4
	}
	if !(o.Max > 1) || math.IsInf(o.Max, 0) || zoom == nil || !(*zoom >= 1 && *zoom <= o.Max) {
		panic(fmt.Sprintf("media: ZoomImage %q needs a finite max above 1 and a zoom from 1 to max", label))
	}
	t := c.Theme()
	size("ZoomImage", label, &o.Height, t.Space(64))
	def(&o.In, "Zoom in")
	def(&o.Out, "Zoom out")
	const step = 0.25
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	view := ui.Box().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Focusable().Label(label)
	b := view.LayoutBounds()
	kit.Settle(view, []float32{b.W, b.H}, func() []float32 { r := view.LayoutBounds(); return []float32{r.W, r.H} })
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pan := ui.NewSignal([2]float32{})
	spin := ui.NewSignal(0)
	moved := ui.NewSignal(false)
	// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
	view.HandleInput(func(ev ui.InputEvent) bool {
		// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
		if ev.Kind != ui.InputScroll || ev.DY < 0 && *zoom >= o.Max || ev.DY > 0 && *zoom <= 1 {
			return false
		}
		*spin += ev.DY
		return true
	})
	clamp := func() {
		lx, ly := float32(*zoom-1)*b.W/2, float32(*zoom-1)*b.H/2
		pan[0], pan[1] = max(-lx, min(lx, pan[0])), max(-ly, min(ly, pan[1]))
	}
	set := func(z float64) {
		z = max(1, min(o.Max, z))
		if z == *zoom {
			return
		}
		*zoom = z
		clamp()
		view.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("ZoomImage", "zoomed", "zoom", z)
	}
	nudge := func(dx, dy float32) {
		if *zoom > 1 {
			pan[0], pan[1] = pan[0]+dx, pan[1]+dy
			clamp()
			sound.Play(sound.Tick)
		}
	}
	notch := t.Space(10)
	for ; *spin <= -notch; *spin += notch {
		set(*zoom + step)
	}
	for ; *spin >= notch; *spin -= notch {
		set(*zoom - step)
	}
	keys := t.Space(6)
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	switch {
	case view.Shortcut(0, ui.KeyEqual), view.Shortcut(ui.Shift, ui.KeyEqual):
		set(*zoom + step)
	case view.Shortcut(0, ui.KeyMinus):
		set(*zoom - step)
	case view.Shortcut(0, ui.Key0):
		set(1)
	case view.Shortcut(0, ui.KeyLeft):
		nudge(keys, 0)
	case view.Shortcut(0, ui.KeyRight):
		nudge(-keys, 0)
	case view.Shortcut(0, ui.KeyUp):
		nudge(0, keys)
	case view.Shortcut(0, ui.KeyDown):
		nudge(0, -keys)
	}
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	if dx, dy, held := view.Dragged(); held && *zoom > 1 {
		pan[0], pan[1] = pan[0]+dx, pan[1]+dy
		clamp()
		*moved = *moved || dx != 0 || dy != 0
	} else if !held && *moved {
		*moved = false
		sound.Play(sound.Tick)
		kit.Log("ZoomImage", "panned")
	}
	return view.Children(func() {
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		z := view.AnimateTo("z", float32(*zoom), ui.Snappy)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Image(image).Style(s.Width(s.Fill), s.Height(s.Fill)).Style(s.ScaleX(z), s.ScaleY(z)).Style(s.Translate(view.AnimateTo("px", pan[0], ui.Snappy), view.AnimateTo("py", pan[1], ui.Snappy)))
		// TODO(mygo 1.0): .End(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.End(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Bottom(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Bottom(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Position(s.Absolute), s.InsetEnd(t.Space(2)), s.Bottom(t.Space(2)), s.Gap(t.Space(1))).Children(func() {
			for _, k := range []struct {
				name, glyph string
				by          float64
			}{{o.Out, "zoom-out", -step}, {o.In, "zoom-in", step}} {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(k.glyph)
				a := round(k.name, k.glyph, t.Space(8))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				a.Background(ui.AnimateColorTo(func() s.Color {
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					return s.Palette.Background.Alpha(0.75 + 0.25*unit(a.Hovered()))
				}, ui.Snappy).Get)
				a.OnClick(func() {
					set(*zoom + k.by)
				})
			}
		})
	})
}
