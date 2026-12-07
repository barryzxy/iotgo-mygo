package motion

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WordRotateOptions tune a WordRotate.
type WordRotateOptions struct {
	// Every is how long each word shows; 2 s.
	Every time.Duration
	// FontSize is the word size; the theme root size when zero.
	FontSize float32
	// FontWeight is the word weight; 500 when zero.
	FontWeight int
	// Color is the word tone; the theme text token when zero.
	Color s.Color
}

// WordRotate cycles words, each sliding up; Changed marks rotations.
func WordRotate(words []string, o WordRotateOptions) ui.Element {
	c := ui.Current()
	if len(words) == 0 || o.Every < 0 {
		panic("motion: WordRotate needs words and a positive Every")
	}
	for _, w := range words {
		if w == "" {
			panic("motion: WordRotate words need text")
		}
	}
	if o.Every == 0 {
		o.Every = 2 * time.Second
	}
	t := c.Theme()
	size, weight := float32(0), 0
	if o.FontSize > 0 {
		size = o.FontSize
	}
	if o.FontWeight > 0 {
		weight = o.FontWeight
	}
	col := pickColor(o.Color, s.Palette.Text)
	h := t.Rem(1.25)
	if o.FontSize > 0 {
		h = o.FontSize * 1.25
	}
	root := ui.Box().Style(s.Overflow(s.ClipY))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	start := ui.Local(root, "start", func() time.Time { return c.Now() })
	n := int(c.Now().Sub(*start) / o.Every)
	if len(words) > 1 {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
		// TODO(mygo 1.0): .Add is not in 1.0: see docs/ui/migration.md
		c.After(start.Add(time.Duration(n+1) * o.Every).Sub(c.Now()))
	}
	i := n % len(words)
	last := ui.Local(root, "last", func() int { return n })
	if n != *last {
		*last = n
		kit.Log("WordRotate", "rotated", "index", i)
		root.SetChanged()
	}
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	slide := ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Y: h}, Exit: &ui.Motion{Y: -h}}
	return root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(n)
		// TODO(mygo 1.0): .TextColor(col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		txt := ui.Text(words[i]).Style(s.TextColor(col), s.SingleLine(true)).Transition(slide)
		if size > 0 {
			// TODO(mygo 1.0): .FontSize is an attribute now: put s.FontSize(…) in the element's Style, given a signal or a function of the state
			txt = txt.FontSize(size)
		}
		if weight > 0 {
			// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
			txt = txt.FontWeight(weight)
		}
	})
}
