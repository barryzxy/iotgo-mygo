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
	t := ui.Untrack(c.Theme)
	size("AvatarUpload", label, &o.Size, t.Space(56))
	sz := o.Size
	root = ui.Column().Style(s.Gap(t.Space(3)), s.Align(s.Center)).Label(label)
	frm := host(f)
	root.Children(func() {
		view := kit.Arrive(ui.Box().Style(s.Width(sz), s.Height(sz)).Style(s.Radius(t.Radius), s.Overflow(s.Clip)).Focusable().Label(o.Pan), s.Transform{Scale: 0.96}, 0)
		set := func(x, y float64) bool {
			x, y = max(-1, min(1, x)), max(-1, min(1, y))
			k := frm.Peek()
			if x == k.X && y == k.Y {
				return false
			}
			k.X, k.Y = x, y
			frm.Set(k)
			root.SetChanged()
			return true
		}
		w, h := image.Size()
		aw, ah := float64(w)/float64(min(w, h)), float64(h)/float64(min(w, h))
		// 每像素拖多少由当前缩放给出的余量折算；scaled 在手上现算，缩放变了也还准。
		drag(view, func(dx, dy float32) {
			k := frm.Peek()
			x, y := k.X, k.Y
			if sx := float64(sz) * (k.Zoom*aw - 1) / 2; sx > 0 {
				x += float64(dx) / sx
			}
			if sy := float64(sz) * (k.Zoom*ah - 1) / 2; sy > 0 {
				y += float64(dy) / sy
			}
			set(x, y)
		}, func(moved bool) {
			if !moved {
				return
			}
			sound.Play(sound.Tick)
			k := frm.Peek()
			kit.Log("AvatarUpload", "panned", "x", k.X, "y", k.Y)
		})
		for _, k := range []struct {
			key    ui.Key
			dx, dy float64
		}{{ui.KeyLeft, -0.1, 0}, {ui.KeyRight, 0.1, 0}, {ui.KeyUp, 0, -0.1}, {ui.KeyDown, 0, 0.1}} {
			k := k
			view.OnShortcut(0, k.key, func() {
				n := frm.Peek()
				if set(n.X+k.dx, n.Y+k.dy) {
					sound.Play(sound.Tick)
					kit.Log("AvatarUpload", "panned", "x", frm.Peek().X, "y", frm.Peek().Y)
				}
			})
		}
		z := ui.AnimateTo(func() float32 { return float32(frm.Get().Zoom) }, ui.Snappy)
		ax := ui.AnimateTo(func() float32 { return float32(frm.Get().X) }, ui.Snappy)
		ay := ui.AnimateTo(func() float32 { return float32(frm.Get().Y) }, ui.Snappy)
		// Draw 不跟信号：这三条动画值一动就把圆框重画一格，否则画面停在
		// 建件那一刻的取景上，外面改了 X 也看不出来。
		repaintOn(view, z, ax, ay)
		view.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			settling(p, z, ax, ay)
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			zoom, px, py := z.Get(), ax.Get(), ay.Get()
			iw, ih := r.W*zoom*float32(aw), r.H*zoom*float32(ah)
			pic := ui.Rect{X: cx - iw/2 + px*(iw-r.W)/2, Y: cy - ih/2 + py*(ih-r.H)/2, W: iw, H: ih}
			p.Image(image, pic, ui.FillBox)
			p.Fill(r, kit.Shade(0.5), 0)
			d := r.W - t.Space(4)
			p.Clip(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, d/2, func() { p.Image(image, pic, ui.FillBox) })
			var ring ui.Path
			ring.Circle(cx, cy, d/2)
			p.StrokePath(&ring, t.Space(0.5), s.Palette.Background)
		}))
		ui.Box().Style(s.Width(sz)).Children(func() {
			choice.ValueSlider(o.Zoom, &f.Zoom, 1, o.Max, choice.ValueSliderOptions{Step: 0.1, Format: o.Format}).Style(s.Width(s.Fill)).OnChange(func() {
				root.SetChanged()
			})
		})
		save = kit.Press(ui.ButtonBase().Label(o.Save).Style(s.Padding(t.Space(1.5), t.Space(3.5)), s.Radius(t.Radius))).Style(s.TextColor(s.Palette.AccentText))
		hot, held := kit.Hover(save), kit.Pressed(save)
		save.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			switch {
			case held.Get():
				return s.Palette.AccentPressed
			case hot.Get():
				return s.Palette.AccentHover
			}
			return s.Palette.Accent
		}, ui.Snappy).Get)).Children(func() { ui.Text(o.Save).Style(s.SingleLine(true)) })
		save.OnClick(func() {
			sound.Play(sound.Success)
			kit.Log("AvatarUpload", "saved", "zoom", f.Zoom)
		})
	})
	return root, save
}
