package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlideshowOptions tune a Slideshow.
type SlideshowOptions struct {
	// Every is a slide's time; zero gives 4 s.
	Every time.Duration
	// Height of a slide; zero gives the default.
	Height float32
}

// Slideshow advances slides on a timer under a progress bar.
func Slideshow(label string, n int, at *int, slide func(i int), o SlideshowOptions) ui.Element {
	c := ui.Current()
	if label == "" || n < 1 || slide == nil || o.Every < 0 {
		panic(fmt.Sprintf("media: Slideshow %q needs a label, slides, a builder and a time not negative", label))
	}
	chosen("Slideshow", label, at, 0, n)
	if o.Every == 0 {
		o.Every = 4 * time.Second
	}
	t := ui.Untrack(c.Theme)
	size("Slideshow", label, &o.Height, t.Space(48))
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	sel := host(at)
	since := ui.NewSignal(c.Now())
	prog := ui.NewSignal[float32](0)
	if n > 1 {
		// 一圈一圈地走：走满一段进一张，环形前进，进度条跟着这一段回零。
		ui.OnFrame(func(f ui.Frame) bool {
			p := float32(f.Now.Sub(since.Peek())) / float32(o.Every)
			if p >= 1 {
				sel.Set((sel.Peek() + 1) % n)
				root.SetChanged()
				kit.Log("Slideshow", "advanced", "index", sel.Peek())
				return true
			}
			prog.Set(p)
			return true
		})
	}
	ui.Watch(sel.Get, func(v, _ int) {
		since.Set(c.Now())
		prog.Set(0)
	})
	return root.Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Children(func() {
			kit.Slide(sel, func() { slide(sel.Peek()) })
		})
		bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1)), s.Radius(999), s.Background(s.Palette.Border), s.Overflow(s.Clip))
		bar.Children(func() {
			ui.Box().Style(s.Height(t.Space(1)), s.Radius(999), s.Background(s.Palette.Accent),
				s.Width(func() s.Length {
					if n > 1 {
						return s.Percent(100 * prog.Get())
					}
					return s.Percent(100)
				}))
		})
	})
}
