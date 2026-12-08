package mail

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MailRow shows a message and swipes to archive; cue Swipe.
func MailRow(m Mail, archived *bool) ui.Element {
	c := ui.Current()
	if archived == nil {
		panic("mail: MailRow needs archive state")
	}
	validMail("MailRow", m)
	t := ui.Untrack(c.Theme)
	archivedSig := ptrBool(archived)
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Overflow(s.Clip), s.Radius(t.Radius))
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	// The swiped-through fraction needs the row's laid-out width, which is 0
	// while the view assembles: w holds the first paint's measurement and the
	// bindings below divide by it.
	w := ui.NewSignal(root.LayoutBounds().W)
	kit.Settle(root, []float32{w.Peek()}, func() []float32 {
		w.Set(root.LayoutBounds().W)
		return []float32{w.Peek()}
	})
	// drag is both where the card shows and the offset the drag sets: during a
	// drag only the bindings that read it run, so the wash and the arrow follow
	// the finger without the view running again.
	drag := ui.NewSignal(ui.Point{})
	reach := func() float32 {
		width := w.Get()
		if width <= 0 {
			return 0
		}
		return min(1, max(0, drag.Get().X/(width/2)))
	}
	root.Children(func() {
		ui.Row().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Padding(0, t.Space(4)), s.Background(func() s.Color {
			return s.Palette.Success.Alpha(0.25 + 0.75*reach())
		}), s.TextColor(s.Palette.AccentText)).Children(func() {
			glyph("archive", 18).Style(s.Scale(func() float32 { return 0.8 + 0.3*reach() }))
		})
		front := ui.Column().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Shadow(func() s.BoxShadow {
			reach := reach()
			return s.BoxShadow{X: 0, Y: 1, Blur: 2 + 6*reach, Spread: 0, Color: kit.Shade(0.05 + 0.06*reach)}
		}), s.Cursor(s.CursorGrab)).Focusable().Label(m.Subject).Draggable(drag, ui.DraggableOptions{
			Axis: s.Horizontal, Animation: ui.Snappy,
			Shown: drag,
			Snap: func(p ui.Point) ui.Point {
				if width := w.Peek(); width > 0 && p.X > width/2 {
					return ui.Point{X: width}
				}
				return ui.Point{}
			},
			// Swiping it off the row is the archive: it only counts once the
			// card has come to rest past the width, which is where OnSettle
			// answers, and the card is sent back to its place from there.
			OnSettle: func(at ui.Point) {
				if width := w.Peek(); width <= 0 || at.X < width || archivedSig.Peek() {
					return
				}
				archivedSig.Set(true)
				drag.Set(ui.Point{})
				root.SetChanged()
				sound.Play(sound.Swipe)
				kit.Log("MailRow", "archived")
			},
		})
		front.Children(func() { mailFace(m) })
	})
	return root
}
