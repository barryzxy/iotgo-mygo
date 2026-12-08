package media

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CoverFlowOptions tune a CoverFlow.
type CoverFlowOptions struct {
	// Size of a cover; zero gives the default.
	Size float32
	// Item names a cover by number; "Cover %d" by default.
	Item string
}

// CoverFlow turns covers in 3D around the chosen one.
func CoverFlow(label string, covers []*ui.Bitmap, at *int, o CoverFlowOptions) ui.Element {
	c := ui.Current()
	pictures("CoverFlow", label, covers)
	chosen("CoverFlow", label, at, 0, len(covers))
	def(&o.Item, "Cover %d")
	t := ui.Untrack(c.Theme)
	size("CoverFlow", label, &o.Size, t.Space(36))
	sz, n := o.Size, len(covers)
	root := ui.Box().Style(style.Width(style.Fill), style.Height(sz*1.3), style.Overflow(style.Clip)).Focusable().Label(label)
	b := root.LayoutBounds()
	kit.Settle(root, []float32{b.W}, func() []float32 { return []float32{root.LayoutBounds().W} })
	sel := host(at)
	// 位置本身就是一个动画值：每张卡直接读它算自己的角度与远近，不必逐张补间。
	pos := ui.AnimateTo(func() float32 { return float32(sel.Get()) }, ui.Snappy)
	dir := forward()
	place := func(d float32) (x, turn, scale float32) {
		a, sign := min(abs(d), 1), float32(1)
		if d < 0 {
			sign = -1
		}
		x = sign * (a*sz*0.62 + max(abs(d)-1, 0)*sz*0.3)
		turn, scale = -sign*a*55, 1-0.18*a
		if dir.Get() < 0 {
			x, turn = -x, -turn
		}
		return x, turn, scale
	}
	fade := func(d float32) float32 { return max(0, min(1, 3-abs(d))) }
	set := func(to int) {
		to = max(0, min(n-1, to))
		if to == sel.Peek() {
			return
		}
		sel.Set(to)
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("CoverFlow", "shown", "index", to)
	}
	// 方向在按键那一刻才读：视图只装配一次，建件时算好的键位在宿主调头后是旧的。
	root.OnShortcut(0, ui.KeyLeft, func() { set(sel.Peek() - dir.Peek()) })
	root.OnShortcut(0, ui.KeyRight, func() { set(sel.Peek() + dir.Peek()) })
	root.OnShortcut(0, ui.KeyHome, func() { set(0) })
	root.OnShortcut(0, ui.KeyEnd, func() { set(n - 1) })
	root.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerPress {
			return
		}
		// 谁在指针下要现算：叠放次序随位置翻，只有此刻的 pos 说得清。
		p := pos.Peek()
		order := make([]int, n)
		for i := range order {
			order[i] = i
		}
		slices.SortStableFunc(order, func(i, j int) int { return cmp.Compare(abs(float32(j)-p), abs(float32(i)-p)) })
		for k := len(order) - 1; k >= 0; k-- {
			d := float32(order[k]) - p
			x, turn, sc := place(d)
			if fade(d) > 0 && abs(ev.X-(root.LayoutBounds().W/2+x)) <= sz*sc*float32(math.Cos(float64(turn)*math.Pi/180))/2 {
				set(order[k])
				break
			}
		}
	})
	return root.Children(func() {
		for i := range covers {
			i := i
			card := ui.Box().Style(style.Position(style.Absolute), style.Top(sz*0.15), style.Width(sz), style.Height(sz),
				style.Radius(t.Radius), style.Overflow(style.Clip), style.Background(style.Palette.Surface),
				style.InsetStart(style.Percent(50)), style.Perspective(sz*3)).
				Role(ui.RoleImage).Label(fmt.Sprintf(o.Item, i+1)).Key(i)
			card.Style(
				style.X(func() float32 { x, _, _ := place(float32(i) - pos.Get()); return x - sz/2 }),
				style.RotateY(func() float32 { _, turn, _ := place(float32(i) - pos.Get()); return turn }),
				style.ScaleX(func() float32 { _, _, sc := place(float32(i) - pos.Get()); return sc }),
				style.ScaleY(func() float32 { _, _, sc := place(float32(i) - pos.Get()); return sc }),
				style.Opacity(func() float32 { return fade(float32(i) - pos.Get()) }),
				style.ZIndex(func() int {
					d := abs(float32(i) - pos.Get())
					return int(max(0, 1000-100*d))
				}))
			card.Children(func() { ui.Image(covers[i]).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill)) })
		}
	})
}
