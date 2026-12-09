package media

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// released plays Tick and logs once the user lets a slider go: 1.0 reports
// the change after the drag, so the cue rides OnChange instead of the
// per-frame edge compare the immediate version needed.
func released(e ui.Element, component string, value func() float64) {
	e.OnChange(func() {
		sound.Play(sound.Tick)
		kit.Log(component, "changed", "value", value())
	})
}

// fits reports whether a crop lies inside the image.
func fits(k Crop, least float64) bool {
	const eps = 1e-9
	return k.X >= -eps && k.Y >= -eps && k.W >= least-eps && k.H >= least-eps && k.X+k.W <= 1+eps && k.Y+k.H <= 1+eps
}

// shift moves a crop, kept inside the image.
func shift(k Crop, dx, dy float64) Crop {
	k.X = max(0, min(1-k.W, k.X+dx))
	k.Y = max(0, min(1-k.H, k.Y+dy))
	return k
}

// resize drags crop corner i, top left first.
func resize(k Crop, i int, dx, dy, least float64) Crop {
	if i%2 == 0 {
		x := max(0, min(k.X+k.W-least, k.X+dx))
		k.W, k.X = k.W+k.X-x, x
	} else {
		k.W = max(least, min(1-k.X, k.W+dx))
	}
	if i < 2 {
		y := max(0, min(k.Y+k.H-least, k.Y+dy))
		k.H, k.Y = k.H+k.Y-y, y
	} else {
		k.H = max(least, min(1-k.Y, k.H+dy))
	}
	return k
}

// look draws an image in filter f.
func look(image *ui.Bitmap, f Filter) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// Grayscale 是 *ui.ImageElement 自己的方法，Style 之后就只剩 Element 了，
		// 所以先摆好涂灰再贴样式。
		img := ui.Image(image).Fit(ui.Cover)
		var tint s.Color
		switch f {
		case Mono:
			img.Grayscale(true)
		case Soft:
			img.Style(s.Blur(t.Space(0.75)))
		case Warm:
			tint = s.Palette.Warning.Alpha(0.25)
		case Cool:
			tint = s.Palette.Accent.Alpha(0.22)
		case Faded:
			tint = s.Palette.Background.Alpha(0.4)
		}
		img.Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill))
		// 滤镜是建件时的参数，同 cover：条件按常量分支处理即可。
		if f >= Warm {
			ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill), s.Background(tint))
		}
	})
}

// advance moves pos on while playing in a frame loop, asking for frames
// only while it runs. 1.0 has no per-frame body to add a delta in: the
// loop is the clock, and it hands back the position's signal, which is
// what bindings and watchers read, with the host's field following it.
func advance(root ui.Element, pos *time.Duration, total time.Duration, playing *bool, component string) *ui.Signal[time.Duration] {
	at := host(pos)
	on := host(playing)
	var loop *ui.FrameLoop
	loop = ui.OnFrame(func(f ui.Frame) bool {
		if !on.Peek() {
			return false
		}
		at.Set(min(total, at.Peek()+f.Delta))
		root.Repaint()
		if at.Peek() >= total {
			on.Set(false)
			// 播到头是这件自己的值变了：喊一声，宿主的 OnChange 才收得到。
			root.SetChanged()
			kit.Log(component, "ended")
			return false
		}
		return true
	})
	// 播完了再按播放，从头来一遍；暂停则让循环停手，不在看不到时索要帧。
	ui.Watch(on.Get, func(v, _ bool) {
		if !v {
			loop.Stop()
			return
		}
		if at.Peek() >= total {
			at.Set(0)
		}
		loop.Start()
	})
	return at
}

// spin turns while playing, in turns from 0: the caller reads it in a
// rotation binding, and the loop asks for frames only while it turns.
func spin(root ui.Element, playing *bool, rps float32) *ui.Signal[float32] {
	c := ui.Current()
	on := host(playing)
	turn := ui.NewSignal[float32](0)
	var loop *ui.FrameLoop
	loop = ui.OnFrame(func(f ui.Frame) bool {
		// 减少动效是当场读的偏好：打开之后这一帧就停手，不再要帧。
		if !on.Peek() || c.Preferences().ReduceMotion {
			return false
		}
		turn.Set(float32(math.Mod(float64(turn.Peek())+float64(rps)*f.Delta.Seconds(), 1)))
		root.Repaint()
		return true
	})
	ui.Watch(on.Get, func(v, _ bool) {
		if v {
			loop.Start()
		}
	})
	return turn
}

// bands gives n sprung bar heights from 0 to 1: the sway is a function
// of a clock signal the loop advances, so the drawing reads it without a
// rebuild.
func bands(root ui.Element, n int, playing *bool) []*ui.Animated {
	c := ui.Current()
	on := host(playing)
	sec := ui.NewSignal[float64](0)
	var loop *ui.FrameLoop
	loop = ui.OnFrame(func(f ui.Frame) bool {
		if !on.Peek() || c.Preferences().ReduceMotion {
			return false
		}
		sec.Set(sec.Peek() + f.Delta.Seconds())
		return true
	})
	ui.Watch(on.Get, func(v, _ bool) {
		if v {
			loop.Start()
		}
	})
	hs := make([]*ui.Animated, n)
	for i := range hs {
		i := i
		f := float64(i) / float64(n)
		hs[i] = ui.AnimateTo(func() float32 {
			switch {
			case !on.Get():
				return 0
			case c.Preferences().ReduceMotion:
				return float32(0.6 * (1 - 0.55*f))
			}
			return float32((0.15 + 0.85*math.Abs(math.Sin(sec.Get()*(2.1+1.7*f)+float64(i)*0.9))) * (1 - 0.55*f))
		}, ui.Snappy)
	}
	// Draw 不跟信号：effect 盯着每条柱子，动一格就重画一格。
	repaintOn(root, hs...)
	return hs
}

// drag calls move per step of a press on e, within its box: it ends
// once the press lets go, and says whether the pointer moved. 1.0 hands
// pointer events over one by one, so the press keeps its start.
func drag(e ui.Element, move func(dx, dy float32), end func(moved bool)) {
	var down ui.Point
	moved := false
	e.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			down, moved = ui.Point{X: ev.X, Y: ev.Y}, false
		case ui.PointerMove:
			dx, dy := ev.X-down.X, ev.Y-down.Y
			if dx == 0 && dy == 0 {
				return
			}
			down, moved = ui.Point{X: ev.X, Y: ev.Y}, true
			move(dx, dy)
		case ui.PointerRelease, ui.PointerCancel:
			end(moved)
			moved = false
		}
	})
}

// playHead is the transport's play and pause button, bound to the same signal
// the clock reads: a click moves the signal, so the icon and the loop follow
// without a rebuild, and a clip that ends can stop itself through it.
func playHead(root ui.Element, on *ui.Signal[bool], label string, side float32) ui.Element {
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).
		Style(s.Width(side), s.Height(side), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Checked(func() bool { return on.Get() }))
	b.Children(func() {
		ui.Icon(func() *ui.SVG {
			if on.Get() {
				return icon.Must("pause")
			}
			return icon.Must("play")
		}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
	})
	b.OnClick(func() {
		on.Set(!on.Get())
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("PlayButton", "toggled", "playing", on.Get())
	})
	return b
}
