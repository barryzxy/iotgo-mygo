package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CarouselOptions tune a Carousel.
type CarouselOptions struct {
	// Height of a slide; zero gives the default.
	Height float32
	// Slide names a dot by number; "Slide %d" by default.
	Slide, Back, Forth string
}

// Carousel springs between slides; arrows, dots, keys, drags.
func Carousel(label string, n int, at *int, slide func(i int), o CarouselOptions) ui.Element {
	c := ui.Current()
	if label == "" || n < 1 || slide == nil {
		panic(fmt.Sprintf("media: Carousel %q needs a label, slides and a builder", label))
	}
	chosen("Carousel", label, at, 0, n)
	t := ui.Untrack(c.Theme)
	size("Carousel", label, &o.Height, t.Space(48))
	def(&o.Slide, "Slide %d")
	def(&o.Back, "Previous")
	def(&o.Forth, "Next")
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	sel := host(at)
	// 拖拽量以「页」为单位：滑到五分之一就翻页，回来时归零。
	slip := ui.NewSignal[float32](0)
	turn := func(to int) {
		if to < 0 || to >= n || to == sel.Peek() {
			return
		}
		sel.Set(to)
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("Carousel", "shown", "index", to)
	}
	back, forth, prev, next := ends()
	step := 1
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		step = -1
	}
	var view ui.Element
	var arrows [2]ui.Element
	dots := make([]ui.Element, n)
	// 每页各自绝对定位在整宽的格子上，位移只剩百分比：不用量像素，
	// 拖拽也是同一把尺（dx/宽 = 页）。
	page := ui.AnimateTo(func() float32 { return float32(sel.Get()) + slip.Get() }, ui.Bouncy)
	return root.Children(func() {
		view = ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).
			Focusable().Label(label)
		drag(view, func(dx, dy float32) {
			if w := view.LayoutBounds().W; w > 0 {
				slip.Set(slip.Peek() + dx/w)
			}
		}, func(moved bool) {
			switch {
			case slip.Peek() < -0.2:
				turn(sel.Peek() + step)
			case slip.Peek() > 0.2:
				turn(sel.Peek() - step)
			}
			slip.Set(0)
		})
		view.OnShortcut(0, prev, func() { turn(sel.Peek() - 1) })
		view.OnShortcut(0, next, func() { turn(sel.Peek() + 1) })
		view.Children(func() {
			for i := range n {
				i := i
				ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Width(s.Percent(100)), s.Height(o.Height),
					s.InsetStart(func() s.Length { return s.Percent(100 * (float32(i) - page.Get())) })).
					Children(func() { slide(i) }).Key(i)
			}
			for k, a := range [2][2]string{{o.Back, back}, {o.Forth, forth}} {
				k := k
				// 箭头的 key 要躲开 slide 的 0..n-1：同一个父节点下的 key 撞了，
				// 运行时会报 "key given twice" 并把两件的状态搅在一起。
				b := round(a[0], a[1], t.Space(9)).Style(s.Position(s.Absolute), s.Top(s.Percent(50)), s.Translate(0, -t.Space(4.5))).Key(n + k)
				bHot := kit.Hover(b)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.Background.Alpha(0.75 + 0.25*unit(bHot.Get()))
				}, ui.Snappy).Get))
				arrows[k] = b
			}
			arrows[0].Style(s.InsetStart(t.Space(2)))
			arrows[1].Style(s.InsetEnd(t.Space(2)))
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Gap(t.Space(1.5))).Children(func() {
			for i := range n {
				i := i
				name := fmt.Sprintf(o.Slide, i+1)
				dots[i] = ui.ButtonBase().Label(name).Tooltip(name).Style(s.Height(t.Space(2)), s.Radius(999)).Key(i)
				dots[i].OnClick(func() { turn(i) })
				dw := ui.AnimateTo(func() float32 { return t.Space(2 + 4*unit(i == sel.Get())) }, ui.Snappy)
				dots[i].Checked(func() bool { return i == sel.Get() }).
					Style(s.Width(dw.Get), s.Background(ui.AnimateColorTo(func() s.Color {
						if i == sel.Get() {
							return s.Palette.Accent
						}
						return s.Palette.Border
					}, ui.Snappy).Get))
			}
		})
		arrows[0].OnClick(func() { turn(sel.Peek() - 1) })
		arrows[1].OnClick(func() { turn(sel.Peek() + 1) })
		arrows[0].Disabled(func() bool { return sel.Get() == 0 })
		arrows[1].Disabled(func() bool { return sel.Get() == n-1 })
	})
}
