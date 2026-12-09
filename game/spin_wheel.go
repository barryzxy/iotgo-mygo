package game

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpinWheelOptions word the wheel; Result takes the slice.
type SpinWheelOptions struct {
	Spin, Result string
	Rand         func(n int) int
}

// SpinWheel spins to a random slice; cue Tick per slice.
func SpinWheel(slices []string, picked *int, o SpinWheelOptions) ui.Element {
	c := ui.Current()
	def(&o.Spin, "Spin")
	n := len(slices)
	if picked == nil || n < 2 || n > 12 || *picked < -1 || *picked >= n {
		panic(fmt.Sprintf("game: SpinWheel %q needs 2 to 12 slices and a pick in range", o.Spin))
	}
	for _, s := range slices {
		if strings.TrimSpace(s) == "" {
			panic(fmt.Sprintf("game: SpinWheel %q has a blank slice", o.Spin))
		}
	}
	def(&o.Result, "Landed on %s")
	if o.Rand == nil {
		o.Rand = pick
	}
	t := ui.Untrack(c.Theme)
	step := 2 * math.Pi / float64(n)
	land := func(i int) float64 { return mod(-(float64(i)+0.5)*step, 2*math.Pi) }
	under := func(phi float64) int { return int(mod(-phi, 2*math.Pi)/step) % n }
	inks := []style.Color{style.Palette.Accent, style.Palette.Success, style.Palette.Warning, style.Palette.Danger, t.Accent.Mix(t.Danger, 0.5), t.Success.Mix(t.Accent, 0.5)}
	ink := func(i int) style.Color {
		if i == n-1 && n%len(inks) == 1 {
			return inks[2]
		}
		return inks[i%len(inks)]
	}
	root := card().Style(style.Gap(t.Space(4)), style.Padding(t.Space(5), t.Space(4)), style.Align(style.Center)).Role(ui.RoleGroup)
	// 这一转从哪到哪、停下哪格、是否已落地都住进信号：画布、文字、按钮跟着它们走。
	start := 0.0
	if *picked >= 0 {
		start = land(*picked)
	}
	spinFrom := ui.NewSignal(start)
	spinTo := ui.NewSignal(start)
	done := ui.NewSignal(true)
	pickedNow := ui.NewSignal(*picked)
	// turn 从 0 走到 1 是一整转，换算成角度时再缓出，收尾才像真转盘。
	turn := ui.NewAnimated(1, ui.Snappy)
	phi := func() float64 {
		f, to := spinFrom.Get(), spinTo.Get()
		return f + (to-f)*(1-math.Pow(1-float64(turn.Get()), 3))
	}
	phiAt := func(u float64) float64 {
		f, to := spinFrom.Peek(), spinTo.Peek()
		return f + (to-f)*(1-math.Pow(1-u, 3))
	}
	// 转过的格号与落地各挂一条 Watch：跨格响一下，转到底才放下 done。
	// turn 每帧在变，所以这两条 Watch 每个转身帧都重算，不必另找地方记账。
	// 跨格那条走 kit.WhenMoved：装配那一趟 turn 停在起点，算出来的格号就是 *picked，而
	// ui.Watch 交来的 prev 是零值，于是宿主一重装配就有一声没人转的 Tick。
	kit.WhenMoved(func() int { return under(phiAt(float64(turn.Get()))) }, func(at, _ int) {
		sound.Play(sound.Tick)
	})
	ui.Watch(func() bool { return turn.Get() >= 1 }, func(over, was bool) {
		if over && !was {
			done.Set(true)
		}
	})
	root.Children(func() {
		size := t.Space(60)
		wheel := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
		// 画布自己读角度：转身期间每帧请一帧重画，停下就不再要帧。
		ui.Effect(func() {
			if turn.Get() < 1 {
				wheel.Repaint()
			}
		})
		wheel.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-t.Space(1)
			ang := phiAt(float64(turn.Peek()))
			for i := range n {
				a := float64(i)*step + ang
				p.FillPath(wedge(cx, cy, rr, a, a+step), ink(i).Alpha(0.85))
			}
			p.StrokePath(ring(cx, cy, rr), t.Space(0.75), style.Palette.Background)
			p.FillPath(ring(cx, cy, t.Space(4)), style.Palette.Background)
			p.FillPath(ring(cx, cy, t.Space(2.5)), style.Palette.Text)
			var tip ui.Path
			tip.MoveTo(cx-t.Space(2.5), r.Y).LineTo(cx+t.Space(2.5), r.Y).LineTo(cx, r.Y+t.Space(5))
			p.FillPath(tip.Close(), style.Palette.Text)
		}))
		wheel.Children(func() {
			for i, s := range slices {
				mid := func() float64 { return (float64(i)+0.5)*step + phi() }
				w := t.Space(18)
				ui.Text(s).Style(style.FontSize(t.Rem(0.68)), style.FontWeight(style.Bold), style.TextColor(style.Palette.AccentText), style.Position(style.Absolute),
					style.Left(func() float32 { return size/2 + 0.6*size/2*float32(math.Sin(mid())) - w/2 }),
					style.Top(func() float32 { return size/2 - 0.6*size/2*float32(math.Cos(mid())) - t.Space(2) }),
					style.Width(w), style.TextAlign(style.Center), style.SingleLine(true))
			}
		})
		res := ui.Text(func() string {
			if i := pickedNow.Get(); i >= 0 {
				return fmt.Sprintf(o.Result, slices[i])
			}
			return ""
		}).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.NoShrink(true))
		// 落地那一刻才淡进来：转的中途不预告结果。
		res.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 {
			if pickedNow.Get() >= 0 && done.Get() {
				return 1
			}
			return 0
		}, ui.Smooth)))
		b := kit.Press(ui.ButtonBase().Label(o.Spin).Style(style.Padding(t.Space(2), t.Space(5)), style.Radius(999), style.NoShrink(true)).Disabled(func() bool { return !done.Get() }))
		bHot := kit.
			Hover(b)

		b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.AccentHover, unit(bHot.Get())) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText))
		b.Children(func() {
			ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
				glyph("rotate-ccw", 16)
				ui.Text(o.Spin).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.NoShrink(true))
			})
		})
		b.OnClick(func() {
			if !done.Peek() {
				return
			}
			i := o.Rand(n)
			if i < 0 || i >= n {
				panic(fmt.Sprintf("game: SpinWheel %q Rand gave %d for %d slices", o.Spin, i, n))
			}
			from := mod(spinTo.Peek(), 2*math.Pi)
			to := land(i)
			for to < from+8*math.Pi {
				to += 2 * math.Pi
			}
			spinFrom.Set(from)
			spinTo.Set(to)
			*picked = i
			pickedNow.Set(i)
			done.Set(false)
			// 先把 turn 按回 0 再播：Play 的第一段从现值起，停在 1 播出去就是一条平线。
			turn.Jump(0)
			turn.Play([]ui.Keyframe{{Value: 0}, {At: 3 * time.Second, Value: 1}})
			sound.Play(sound.Tick)
			kit.Log("SpinWheel", "spun", "slice", i)
		})
	})
	return root
}

// mod is a non-negative remainder.
func mod(a, b float64) float64 {
	r := math.Mod(a, b)
	if r < 0 {
		r += b
	}
	return r
}
