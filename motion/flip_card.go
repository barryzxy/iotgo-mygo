package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlipCard shows front or back; a click turns it over.
func FlipCard(label string, flipped *ui.Signal[bool], front, back func()) ui.Element {
	c := ui.Current()
	if label == "" || flipped == nil || front == nil || back == nil {
		panic("motion: FlipCard needs a label, a flipped signal and two faces")
	}
	t := ui.Untrack(c.Theme)
	root := ui.ButtonBase().Label(label)
	kit.Click(root, sound.Swipe, func() {
		flipped.Set(!flipped.Get())
		root.SetChanged()
		kit.Log("FlipCard", "flipped", "back", flipped.Get())
	})
	turn := ui.AnimateTo(func() float32 {
		if flipped.Get() {
			return 180
		}
		return 0
	}, ui.Snappy)
	depth := t.Space(200)
	face := func(angle func() float32, fn func()) ui.Element {
		return kit.Card().Style(s.Padding(t.Space(4)), s.ColumnStart(1), s.RowStart(1), s.Perspective(depth), s.RotateY(angle), s.BackfaceHidden(true)).Children(fn)
	}
	showFront := func() bool { return turn.Get() < 90 }
	showBack := func() bool { return turn.Get() > 90 }
	return kit.Press(root.Checked(flipped.Get)).Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Repeat(1, s.Fr(1)))).Children(func() {
			ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Opacity(0)).Children(func() {
				kit.Card().Style(s.Padding(t.Space(4))).Children(back)
			})
			ui.Box().Style(s.ColumnStart(1), s.RowStart(1)).Children(func() {
				ui.Show(showFront, func() { face(turn.Get, front) })
				ui.Show(showBack, func() { face(func() float32 { return turn.Get() + 180 }, back) })
			})
		})
	})
}
