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
	t := c.Theme()
	size("Slideshow", label, &o.Height, t.Space(48))
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	now := c.Now()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	since := ui.Local(root, "since", func() time.Time { return now })
	last := ui.Local(root, "at", func() int { return *at })
	if *last != *at {
		*since, *last = now, *at
	}
	if n > 1 && now.Sub(*since) >= o.Every {
		*at = (*at + 1) % n
		*since, *last = now, *at
		root.SetChanged()
		kit.Log("Slideshow", "advanced", "index", *at)
	}
	if n > 1 {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(o.Every - now.Sub(*since))
	}
	shown := *at
	return root.Children(func() {
		// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Children(func() {
			kit.Slide(shown, func() { slide(shown) })
		})
		// TODO(mygo 1.0): .Height(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1)), s.Radius(999), s.Background(s.Palette.Border), s.Overflow(s.Clip))
		bar.Children(func() {
			// TODO(mygo 1.0): .Height(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			fill := ui.Box().Style(s.Height(t.Space(1)), s.Radius(999), s.Background(s.Palette.Accent))
			p := float32(1)
			if n > 1 {
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
				p = fill.Keyframes(*since, []ui.Keyframe{{Value: 0}, {At: o.Every, Value: 1}})
			}
			// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
			fill.Style(s.Width(s.Percent(100 * p)))
		})
	})
}
