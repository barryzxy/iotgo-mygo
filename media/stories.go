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
	t := c.Theme()
	size("Stories", label, &o.Height, t.Space(80))
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface))
	now := c.Now()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	since := ui.Local(root, "since", func() time.Time { return now })
	last := ui.Local(root, "at", func() int { return *at })
	if *last != *at {
		*since, *last = now, *at
	}
	step := func(to int, event string) {
		to = max(0, min(n-1, to))
		if to == *at {
			return
		}
		*at = to
		*since, *last = now, to
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Stories", event, "index", to)
	}
	b := root.LayoutBounds()
	kit.Settle(root, []float32{b.W}, func() []float32 { return []float32{root.LayoutBounds().W} })
	_, _, prev, next := ends()
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	switch {
	case root.Shortcut(0, ui.KeyEnter), root.Shortcut(0, ui.KeySpace), root.Shortcut(0, next):
		step(*at+1, "skipped")
	case root.Shortcut(0, prev):
		step(*at-1, "back")
	case root.Clicked():
		// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
		x, _, _ := root.PointerPosition()
		back := x < b.W/3
		if c.Direction() == ui.RightToLeft {
			back = x > b.W*2/3
		}
		if back {
			step(*at-1, "back")
		} else {
			step(*at+1, "skipped")
		}
	}
	if *at < n-1 && now.Sub(*since) >= o.Every {
		*at++
		*since, *last = now, *at
		root.SetChanged()
		kit.Log("Stories", "advanced", "index", *at)
	}
	if *at < n-1 {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(o.Every - now.Sub(*since))
	}
	shown := *at
	ink := s.Palette.Background
	if t.Dark {
		ink = s.Palette.Text
	}
	return root.Children(func() {
		// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(s.Fill), s.Height(o.Height)).Children(func() {
			kit.Slide(shown, func() {
				// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(s.Fill), s.Height(o.Height)).Children(func() { slide(shown) })
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Gap(t.Space(1)), s.Padding(t.Space(2))).Children(func() {
			for i := range n {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Height(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(ink.Alpha(0.35)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				seg := ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(t.Space(0.75)), s.Radius(999), s.Background(ink.Alpha(0.35)), s.Overflow(s.Clip))
				seg.Children(func() {
					// TODO(mygo 1.0): .Height(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					fill := ui.Box().Style(s.Height(t.Space(0.75)), s.Radius(999), s.Background(ink))
					p := unit(i < shown)
					if i == shown {
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
						p = fill.Keyframes(*since, []ui.Keyframe{{Value: 0}, {At: o.Every, Value: 1}})
					}
					// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
					fill.WidthPercent(100 * p)
				})
			}
		})
	})
}
