package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlipCard shows front or back; a click turns it over.
func FlipCard(label string, flipped *bool, front, back func()) ui.Element {
	c := ui.Current()
	if label == "" || flipped == nil || front == nil || back == nil {
		panic("motion: FlipCard needs a label, a flipped pointer and two faces")
	}
	t := c.Theme()
	root := ui.ButtonBase().Label(label)
	if kit.Clicked(root, sound.Swipe) {
		*flipped = !*flipped
		root.SetChanged()
		kit.Log("FlipCard", "flipped", "back", *flipped)
	}
	var target float32
	if *flipped {
		target = 180
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	turn := root.AnimateTo("turn", target, ui.Snappy)
	depth := t.Space(200)
	return kit.Press(root.Checked(*flipped)).Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1)))).Children(func() {
			kit.Card().Padding(t.Space(4)).ColumnStart(1).RowStart(1).RotateY(turn).Perspective(depth).BackfaceHidden().Children(front)
			kit.Card().Padding(t.Space(4)).ColumnStart(1).RowStart(1).RotateY(turn + 180).Perspective(depth).BackfaceHidden().Children(back)
		})
	})
}
