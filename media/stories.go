package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StoriesOptions tune a Stories.
type StoriesOptions struct {
	// Every is a slide's time; zero gives 5 s.
	Every time.Duration
	// Height of a slide; zero gives the default.
	Height float32
}

// Stories advances slides under segment bars; a tap skips.
func Stories(label string, n int, at *int, slide func(i int), o StoriesOptions) ui.Element {
	c := ui.Current()
	if label == "" || n < 1 || slide == nil || o.Every < 0 {
		panic(fmt.Sprintf("media: Stories %q needs a label, slides, a builder and a time not negative", label))
	}
	chosen("Stories", label, at, 0, n)
	if o.Every == 0 {
		o.Every = 5 * time.Second
	}
	t := ui.Untrack(c.Theme)
	size("Stories", label, &o.Height, t.Space(80))
	root := ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface))
	sel := host(at)
	// 一段的起点住进信号：翻页、后退与自动前进都从零重新数。
	since := ui.NewSignal(c.Now())
	prog := ui.NewSignal[float32](0)
	step := func(to int, event string, cue bool) {
		to = max(0, min(n-1, to))
		if to == sel.Peek() {
			return
		}
		sel.Set(to)
		root.SetChanged()
		// 自动前进不打拍子：只有用户翻页才响，走表本身是静音的。
		if cue {
			sound.Play(sound.Tick)
		}
		kit.Log("Stories", event, "index", to)
	}
	// 自动前进靠帧循环走表：一段走满就翻页，末尾停表，回头再走。
	var loop *ui.FrameLoop
	loop = ui.OnFrame(func(f ui.Frame) bool {
		if sel.Peek() >= n-1 {
			return false
		}
		p := float32(f.Now.Sub(since.Peek())) / float32(o.Every)
		if p >= 1 {
			step(sel.Peek()+1, "advanced", false)
			return true
		}
		prog.Set(p)
		return true
	})
	ui.Watch(sel.Get, func(v, _ int) {
		since.Set(c.Now())
		prog.Set(0)
		if v < n-1 {
			loop.Start()
		} else {
			loop.Stop()
		}
	})
	b := root.LayoutBounds()
	kit.Settle(root, []float32{b.W}, func() []float32 { return []float32{root.LayoutBounds().W} })
	_, _, prev, next := ends()
	skip := func(string) { step(sel.Peek()+1, "skipped", true) }
	root.OnShortcut(0, ui.KeyEnter, func() { skip("skipped") })
	root.OnShortcut(0, ui.KeySpace, func() { skip("skipped") })
	root.OnShortcut(0, next, func() { skip("skipped") })
	root.OnShortcut(0, prev, func() { step(sel.Peek()-1, "back", true) })
	root.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerPress {
			return
		}
		w := root.LayoutBounds().W
		back := ev.X < w/3
		if ui.Untrack(c.Direction) == ui.RightToLeft {
			back = ev.X > w*2/3
		}
		if back {
			step(sel.Peek()-1, "back", true)
		} else {
			skip("skipped")
		}
	})
	ink := s.Palette.Background
	if t.Dark {
		ink = s.Palette.Text
	}
	return root.Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(o.Height)).Children(func() {
			kit.Slide(sel, func() {
				// 内容由 Slide 按 sel 重建，这里取当下值用 Peek。
				shown := sel.Peek()
				ui.Box().Style(s.Width(s.Fill), s.Height(o.Height)).Children(func() { slide(shown) })
			})
		})
		ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Gap(t.Space(1)), s.Padding(t.Space(2))).Children(func() {
			for i := range n {
				i := i
				seg := ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(t.Space(0.75)), s.Radius(999), s.Background(ink.Alpha(0.35)), s.Overflow(s.Clip)).Key(i)
				seg.Children(func() {
					ui.Box().Style(s.Height(t.Space(0.75)), s.Radius(999), s.Background(ink),
						s.Width(func() s.Length {
							switch {
							case i < sel.Get():
								return s.Percent(100)
							case i > sel.Get():
								return s.Percent(0)
							}
							return s.Percent(100 * prog.Get())
						}))
				})
			}
		})
	})
}
