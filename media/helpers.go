// Package media holds image, audio and player components.
package media

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// def fills an empty string with its default.
func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func abs(v float32) float32 { return max(v, -v) }

// clock writes d as m:ss, or h:mm:ss past an hour.
func clock(d time.Duration) string {
	s := int64(d / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// pictures panics on a missing label or image.
func pictures(component, label string, images []*ui.Bitmap) {
	if label == "" || len(images) == 0 {
		panic(fmt.Sprintf("media: %s %q needs a label and images", component, label))
	}
	for _, img := range images {
		if img == nil {
			panic(fmt.Sprintf("media: %s %q images must not be nil", component, label))
		}
	}
}

// chosen panics unless at runs from lo to n-1.
func chosen(component, label string, at *int, lo, n int) {
	if at == nil || *at < lo || *at >= n {
		panic(fmt.Sprintf("media: %s %q needs a choice from %d to %d", component, label, lo, n-1))
	}
}

// size panics on a bad size; zero becomes d.
func size(component, label string, v *float32, d float32) {
	if *v < 0 || math.IsNaN(float64(*v)) || math.IsInf(float64(*v), 0) {
		panic(fmt.Sprintf("media: %s %q sizes must be finite and not negative", component, label))
	}
	if *v == 0 {
		*v = d
	}
}

// tracked panics on a track without a title or length.
func tracked(component string, k Track) {
	if k.Title == "" || k.Length <= 0 {
		panic(fmt.Sprintf("media: %s tracks need a title and a length", component))
	}
}

// ptr mirrors a host field in a signal the component owns: every move of the
// signal lands on the field, so the host reads what the user did.
func ptr[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("media: nil state")
	}
	sig := ui.NewSignal(*p)
	ui.Watch(sig.Get, func(v, _ T) { *p = v })
	return sig
}

// host mirrors a host field two components share, as a play button and a seek
// bar share a position: writes land on the field at once, and a poll brings
// back the writes a sibling makes to it, which nothing else would since the
// view runs once. last keeps the poll from mistaking the mirror's own write
// for a sibling's, and from undoing one that has not run yet.
func host[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("media: nil state")
	}
	c := ui.Current()
	sig := ui.NewSignal(*p)
	last := *p
	ui.Watch(sig.Get, func(v, _ T) { *p, last = v, v })
	var poll func()
	poll = func() {
		if v := *p; v != last && v != sig.Peek() {
			sig.Set(v)
		}
		c.After(16*time.Millisecond, poll)
	}
	c.After(16*time.Millisecond, poll)
	return sig
}

// cover is a track's art, or a music glyph.
func cover(art *ui.Bitmap, side float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := ui.Box().Style(s.Width(side), s.Height(side)).Style(s.NoShrink(true), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface), s.Align(s.Center), s.Justify(s.Center))
	return b.Children(func() {
		// 封面是建件时定下的：art 不会在挂载期间换人，所以这是一支常量分支，
		// 不需要 ui.Show。
		if art != nil {
			ui.Image(art).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			return
		}
		ui.Icon(icon.Must("music")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// round is an icon button; the caller plays its cue.
func round(name, glyph string, side float32) ui.Element {
	b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(side), s.Height(side)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
	bHot := kit.Hover(b)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get))
	return b.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
	})
}

// ends gives back and forth glyphs and keys.
func ends() (back, forth string, prev, next ui.Key) {
	c := ui.Current()
	back, forth, prev, next = "chevron-left", "chevron-right", ui.KeyLeft, ui.KeyRight
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		back, forth, prev, next = forth, back, next, prev
	}
	return back, forth, prev, next
}

// forward is the way along the line: +1 left to right, -1 right to
// left. 用 memo 而不是当场读：1.0 把视图装配一次，建件时读到的方向会一直冻在那里，
// 宿主后来把线调头，键和姿态都得跟着变，memo 才会重读。
func forward() *ui.Memo[int] {
	c := ui.Current()
	return ui.NewMemo(func() int {
		if c.Direction() == ui.RightToLeft {
			return -1
		}
		return 1
	})
}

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

// white reports whether MIDI note m is a white key.
func white(m int) bool {
	switch m % 12 {
	case 1, 3, 6, 8, 10:
		return false
	}
	return true
}

// pitch is MIDI note m in Hz.
func pitch(m int) float64 { return 440 * math.Pow(2, float64(m-69)/12) }

// named writes MIDI note m as C4 or F#5.
func named(m int) string {
	names := [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}
	return fmt.Sprintf("%s%d", names[m%12], m/12-1)
}

// onStrike runs fn when e is clicked; keyboard activation comes with the
// button base, so Enter and Space need no shortcut of their own.
func onStrike(e ui.Element, fn func()) {
	e.OnClick(fn)
}

// repaintOn redraws el while any of xs moves. 1.0 的 Draw 不跟信号：绘制里读一次
// 补间值不会把元素标脏，外面把值改了画面就停在旧的一格。effect 盯着这些值，
// 动一下就重画一次，settling 再把剩下的帧接上。
func repaintOn(el ui.Element, xs ...*ui.Animated) {
	ui.Effect(func() {
		for _, x := range xs {
			_ = x.Get()
		}
		el.Repaint()
	})
}

// settling asks for another frame while any of xs still moves. 1.0 的 Draw 不跟信号：
// 绘制里读到的动画值不会自己把元素标脏，所以读到还在动的值就得自己催下一帧。
func settling(p *ui.Painter, xs ...*ui.Animated) {
	for _, x := range xs {
		if !x.Settled() {
			p.AnimationFrame()
			return
		}
	}
}

// flash dips to 1 and back per strike: each run of the counter makes it
// jump to 1 and fall back, which the caller reads in a binding.
// 用「跳到 1 再回落」而不是重播关键帧：Keyframes 的第一段从值当前所在处起步，
// 静止在 0 时重播只会一路走 0，闪不起来。
func flash(run *ui.Signal[int]) *ui.Animated {
	dip := ui.NewAnimated(0, ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut})
	ui.Watch(run.Get, func(v, was int) {
		if v != was {
			dip.Jump(1)
			dip.Set(0)
		}
	})
	return dip
}
