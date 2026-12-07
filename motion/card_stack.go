package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CardStackOptions tune a CardStack.
type CardStackOptions struct {
	// Empty shows once every card is gone; "No more cards".
	Empty string
}

// CardStack stacks cards; drag the top away for the next.
func CardStack(n int, top *int, card func(i int), o CardStackOptions) ui.Element {
	c := ui.Current()
	if n < 0 || top == nil || *top < 0 || *top > n || card == nil {
		panic("motion: CardStack needs n ≥ 0, a top from 0 to n and a card")
	}
	if o.Empty == "" {
		o.Empty = "No more cards"
	}
	t := c.Theme()
	away := t.Space(120)
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	drag := ui.Local(root, "drag", func() ui.Point { return ui.Point{} })
	shown := ui.Local(root, "top", func() int { return *top })
	if *top != *shown {
		*shown, *drag = *top, ui.Point{}
	}
	fling := func(p ui.Point) ui.Point {
		switch {
		case p.X > away/4:
			return ui.Point{X: away}
		case p.X < -away/4:
			return ui.Point{X: -away}
		}
		return ui.Point{}
	}
	return root.Children(func() {
		if *top == n {
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Empty).Style(s.Padding(t.Space(4)))
			return
		}
		for i := min(*top+3, n) - 1; i >= *top; i-- {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			e := kit.Card().Style(s.Padding(t.Space(4)), s.ColumnStart(1), s.RowStart(1))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			d := e.AnimateTo("depth", float32(i-*top), ui.Snappy)
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			e.Scale(1-0.05*d, 1-0.05*d).Translate(0, d*t.Space(2))
			if i == *top {
				e.Draggable(drag, ui.DraggableOptions{Axis: ui.Horizontal, Snap: fling, Animation: ui.Snappy})
				// TODO(mygo 1.0): DragOffset is gone: .Draggable(offset, options) writes the offset, a *ui.Signal[ui.Point]
				x := e.DragOffset().X
				e.Rotate(12 * x / away).Style(ui.LiveOpacity(1 - min(abs(x)/away, 1)))
				if drag.X != 0 && kit.Resting(e) {
					*top++
					*shown, *drag = *top, ui.Point{}
					root.SetChanged()
					sound.Play(sound.Swipe)
					kit.Log("CardStack", "dismissed", "index", i)
				}
			}
			e.Children(func() { card(i) })
		}
	})
}
