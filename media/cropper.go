package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Crop is a box in fractions of the image.
type Crop struct{ X, Y, W, H float64 }

// CropperOptions tune a Cropper.
type CropperOptions struct {
	// Min side as a fraction; zero gives 0.1.
	Min float64
	// Move names the box; Corners its grips, top left first.
	Move    string
	Corners [4]string
}

// Cropper drags and resizes a crop box over an image.
func Cropper(label string, image *ui.Bitmap, crop *Crop, o CropperOptions) ui.Element {
	c := ui.Current()
	pictures("Cropper", label, []*ui.Bitmap{image})
	if o.Min == 0 {
		o.Min = 0.1
	}
	if !(o.Min > 0 && o.Min <= 1) || crop == nil || !fits(*crop, o.Min) {
		panic(fmt.Sprintf("media: Cropper %q needs a min side in (0, 1] and a crop inside the image", label))
	}
	def(&o.Move, "Crop area")
	for i, d := range [4]string{"Top left corner", "Top right corner", "Bottom left corner", "Bottom right corner"} {
		def(&o.Corners[i], d)
	}
	t := ui.Untrack(c.Theme)
	w, h := image.Size()
	root := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(float32(w)/float32(h)), s.Radius(t.Radius), s.Overflow(s.Clip)).Label(label)
	// 裁剪框住进信号：拖动、按键都只改这一份，四个遮罩与手柄跟着它算位置。
	k := host(crop)
	at := func() Crop { return k.Get() }
	pct := func(v float64) s.Length { return s.Percent(float32(v * 100)) }
	set := func(n Crop) {
		if n != k.Peek() {
			k.Set(n)
			root.SetChanged()
		}
	}
	tick := func(event string) {
		sound.Play(sound.Tick)
		kit.Log("Cropper", event, "x", k.Peek().X, "y", k.Peek().Y, "w", k.Peek().W, "h", k.Peek().H)
	}
	// 百分比是浮点运算的结果，用 s.Of 把「框一变、位置跟着变」收成一条样式。
	glide := ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Size: true})
	g := t.Space(3.5)
	var frame ui.Element
	var shades, grips [4]ui.Element
	root.Children(func() {
		ui.Image(image).Style(s.Width(s.Fill), s.Height(s.Fill))
		for i := range shades {
			shades[i] = ui.Box().Style(s.Position(s.Absolute), s.Background(kit.Shade(0.5))).Style(glide).Key(i)
		}
		frame = ui.Box().Style(s.Position(s.Absolute), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.Background)).Style(glide).Focusable().Label(o.Move).Tooltip(o.Move)
		frame.Children(func() {
			for i := range grips {
				i := i
				grips[i] = ui.Box().Style(s.Position(s.Absolute), s.Radius(999), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Width(g), s.Height(g)).
					Label(o.Corners[i]).Key(i)
				gHot := kit.Hover(grips[i])
				gDown := kit.Pressed(grips[i])
				// 手柄按住或悬停就鼓一点：两条读数合成一个姿态绑定。
				grips[i].Style(s.Scale(func() float32 {
					if gDown.Get() || gHot.Get() {
						return 1.25
					}
					return 1
				}), ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}))
				drag(grips[i], func(dx, dy float32) {
					r := root.LayoutBounds()
					if r.W <= 0 || r.H <= 0 {
						return
					}
					set(resize(k.Peek(), i, float64(dx/r.W), float64(dy/r.H), o.Min))
				}, func(moved bool) {
					if moved {
						tick("dragged")
					}
				})
			}
		})
	})
	drag(frame, func(dx, dy float32) {
		r := root.LayoutBounds()
		if r.W <= 0 || r.H <= 0 {
			return
		}
		set(shift(k.Peek(), float64(dx/r.W), float64(dy/r.H)))
	}, func(moved bool) {
		if moved {
			tick("dragged")
		}
	})
	for _, key := range []struct {
		key    ui.Key
		dx, dy float64
	}{{ui.KeyLeft, -0.01, 0}, {ui.KeyRight, 0.01, 0}, {ui.KeyUp, 0, -0.01}, {ui.KeyDown, 0, 0.01}} {
		key := key
		frame.OnShortcut(0, key.key, func() {
			set(shift(k.Peek(), key.dx, key.dy))
			tick("moved")
		})
		frame.OnShortcut(ui.Shift, key.key, func() {
			set(resize(k.Peek(), 3, key.dx, key.dy, o.Min))
			tick("resized")
		})
	}
	frame.Style(
		s.Left(func() s.Length { return pct(at().X) }),
		s.Top(func() s.Length { return pct(at().Y) }),
		s.Width(func() s.Length { return pct(at().W) }),
		s.Height(func() s.Length { return pct(at().H) }))
	shades[0].Style(s.Left(0), s.Right(0), s.Top(0), s.Height(func() s.Length { return pct(at().Y) }))
	shades[1].Style(s.Left(0), s.Right(0), s.Top(func() s.Length { return pct(at().Y + at().H) }), s.Bottom(0))
	shades[2].Style(s.Left(0), s.Top(func() s.Length { return pct(at().Y) }), s.Height(func() s.Length { return pct(at().H) }),
		s.Width(func() s.Length { return pct(at().X) }))
	shades[3].Style(s.Left(func() s.Length { return pct(at().X + at().W) }), s.Right(0), s.Top(func() s.Length { return pct(at().Y) }),
		s.Height(func() s.Length { return pct(at().H) }))
	grips[0].Style(s.Left(-g / 2)).Style(s.Top(-g / 2))
	grips[1].Style(s.Right(-g / 2)).Style(s.Top(-g / 2))
	grips[2].Style(s.Left(-g / 2)).Style(s.Bottom(-g / 2))
	grips[3].Style(s.Right(-g / 2)).Style(s.Bottom(-g / 2))
	return root
}
