package media

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Framing is zoom from 1, pan within ±1.
type Framing struct{ Zoom, X, Y float64 }

// AvatarUploadOptions tune an AvatarUpload.
type AvatarUploadOptions struct {
	// Max zoom; zero gives 3.
	Max float64
	// Size of the crop view; zero gives the default.
	Size            float32
	Zoom, Pan, Save string
	// Format writes the zoom; "%.1f×" when empty.
	Format string
}

// AvatarUpload frames an image in a circle; save plays Success.
func AvatarUpload(label string, image *ui.Bitmap, f *Framing, o AvatarUploadOptions) (root, save ui.Element) {
	c := ui.Current()
	pictures("AvatarUpload", label, []*ui.Bitmap{image})
	if o.Max == 0 {
		o.Max = 3
	}
	if !(o.Max > 1) || math.IsInf(o.Max, 0) || f == nil || !(f.Zoom >= 1 && f.Zoom <= o.Max) || !(f.X >= -1 && f.X <= 1) ||
		!(f.Y >= -1 && f.Y <= 1) {
		panic(fmt.Sprintf("media: AvatarUpload %q needs a max above 1 and a framing within it", label))
	}
	def(&o.Zoom, "Zoom")
	def(&o.Pan, "Position")
	def(&o.Save, "Save")
	def(&o.Format, "%.1f×")
	t := c.Theme()
	size("AvatarUpload", label, &o.Size, t.Space(56))
	sz := o.Size
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Gap(t.Space(3)), s.Align(s.Center)).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	moved := ui.Local(root, "moved", func() bool { return false })
	root.Children(func() {
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		view := kit.Arrive(ui.Box().Style(s.Width(sz), s.Height(sz)).Style(s.Radius(t.Radius), s.Overflow(s.Clip)).Focusable().Label(o.Pan), s.Transform{Scale: 0.96}, 0)
		set := func(x, y float64) bool {
			x, y = max(-1, min(1, x)), max(-1, min(1, y))
			if x == f.X && y == f.Y {
				return false
			}
			f.X, f.Y = x, y
			root.SetChanged()
			return true
		}
		w, h := image.Size()
		aw, ah := float64(w)/float64(min(w, h)), float64(h)/float64(min(w, h))
		sx, sy := float64(sz)*(f.Zoom*aw-1)/2, float64(sz)*(f.Zoom*ah-1)/2
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		if dx, dy, held := view.Dragged(); held {
			x, y := f.X, f.Y
			if sx > 0 {
				x += float64(dx) / sx
			}
			if sy > 0 {
				y += float64(dy) / sy
			}
			if set(x, y) {
				*moved = true
			}
		} else if *moved {
			*moved = false
			sound.Play(sound.Tick)
			kit.Log("AvatarUpload", "panned", "x", f.X, "y", f.Y)
		}
		for _, k := range []struct {
			key    ui.Key
			dx, dy float64
		}{{ui.KeyLeft, -0.1, 0}, {ui.KeyRight, 0.1, 0}, {ui.KeyUp, 0, -0.1}, {ui.KeyDown, 0, 0.1}} {
			// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
			if view.Shortcut(0, k.key) && set(f.X+k.dx, f.Y+k.dy) {
				sound.Play(sound.Tick)
				kit.Log("AvatarUpload", "panned", "x", f.X, "y", f.Y)
			}
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		z := view.AnimateTo("zoom", float32(f.Zoom), ui.Snappy)
		px, py := float32(f.X), float32(f.Y)
		view.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			iw, ih := r.W*z*float32(aw), r.H*z*float32(ah)
			pic := ui.Rect{X: cx - iw/2 + px*(iw-r.W)/2, Y: cy - ih/2 + py*(ih-r.H)/2, W: iw, H: ih}
			p.Image(image, pic, ui.FillBox)
			p.Fill(r, kit.Shade(0.5), 0)
			d := r.W - t.Space(4)
			p.Clip(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, d/2, func() { p.Image(image, pic, ui.FillBox) })
			var ring ui.Path
			ring.Circle(cx, cy, d/2)
			p.StrokePath(&ring, t.Space(0.5), s.Palette.Background)
		}))
		// TODO(mygo 1.0): .Width(sz) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(sz)).Children(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			choice.ValueSlider(o.Zoom, &f.Zoom, 1, o.Max, choice.ValueSliderOptions{Step: 0.1, Format: o.Format}).Style(s.Width(s.Fill)).OnChange(func() {
				root.SetChanged()
			})
		})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		save = kit.Press(ui.ButtonBase().Label(o.Save).Style(s.Padding(t.Space(1.5), t.Space(3.5)), s.Radius(t.Radius))).Style(s.TextColor(s.Palette.AccentText))
		bg := s.Palette.Accent
		if save.Pressed() {
			bg = s.Palette.AccentPressed
		} else if save.Hovered() {
			bg = s.Palette.AccentHover
		}
		save.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Children(func() { ui.Text(o.Save).Style(s.SingleLine(true)) })
		save.OnClick(func() {
			sound.Play(sound.Success)
			kit.Log("AvatarUpload", "saved", "zoom", f.Zoom)
		})
	})
	return root, save
}
