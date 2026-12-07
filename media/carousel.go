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
	t := c.Theme()
	size("Carousel", label, &o.Height, t.Space(48))
	def(&o.Slide, "Slide %d")
	def(&o.Back, "Previous")
	def(&o.Forth, "Next")
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	shown := *at
	turn := func(to int) {
		if to < 0 || to >= n || to == shown {
			return
		}
		*at, shown = to, to
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("Carousel", "shown", "index", to)
	}
	back, forth, prev, next := ends()
	step := 1
	if c.Direction() == ui.RightToLeft {
		step = -1
	}
	return root.Children(func() {
		// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		view := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).
			Focusable().Label(label)
		w := view.LayoutBounds().W
		kit.Settle(view, []float32{w}, func() []float32 { return []float32{view.LayoutBounds().W} })
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		drag := ui.Local(view, "drag", func() float32 { return 0 })
		was := ui.Local(view, "held", func() bool { return false })
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		dx, _, held := view.Dragged()
		if held {
			*drag += dx
		}
		if *was && !held {
			switch {
			case *drag < -w/5:
				turn(shown + step)
			case *drag > w/5:
				turn(shown - step)
			}
			*drag = 0
		}
		*was = held
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		switch {
		case view.Shortcut(0, prev):
			turn(shown - 1)
		case view.Shortcut(0, next):
			turn(shown + 1)
		}
		var track ui.Element
		var arrows [2]ui.Element
		view.Children(func() {
			// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			track = ui.Row().Style(s.ColumnStart(1), s.RowStart(1), s.Height(o.Height)).Children(func() {
				for i := range n {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(w), s.Height(o.Height), s.NoShrink(true)).Children(func() { slide(i) })
				}
			})
			for k, a := range [2][2]string{{o.Back, back}, {o.Forth, forth}} {
				c.Key(k)
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				b := round(a[0], a[1], t.Space(9)).Style(s.Position(s.Absolute), s.Top(s.Percent(50))).Translate(0, -t.Space(4.5))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("plate", s.Palette.Background.Alpha(0.75+0.25*unit(b.Hovered())), ui.Snappy))
				arrows[k] = b
			}
			arrows[0].Start(t.Space(2))
			arrows[1].End(t.Space(2))
		})
		dots := make([]ui.Element, n)
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Gap(t.Space(1.5))).Children(func() {
			for i := range n {
				c.Key(i)
				name := fmt.Sprintf(o.Slide, i+1)
				// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				dots[i] = ui.ButtonBase().Label(name).Tooltip(name).Style(s.Height(t.Space(2)), s.Radius(999))
			}
		})
		switch {
		case arrows[0].Clicked():
			turn(shown - 1)
		case arrows[1].Clicked():
			turn(shown + 1)
		}
		for i, d := range dots {
			if d.Clicked() {
				turn(i)
			}
		}
		arrows[0].Disabled(shown == 0)
		arrows[1].Disabled(shown == n-1)
		for i, d := range dots {
			ink := s.Palette.Border
			if i == shown {
				ink = s.Palette.Accent
			}
			d.Checked(i == shown).Width(d.AnimateTo("w", t.Space(2+4*unit(i == shown)), ui.Snappy)).
				Background(d.AnimateColor("ink", ink, ui.Snappy))
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		track.Translate(view.AnimateTo("x", -float32(step*shown)*w+*drag, ui.Bouncy), 0)
	})
}
