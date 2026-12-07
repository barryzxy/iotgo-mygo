package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StickyNote is one whiteboard note at a fractional position.
type StickyNote struct {
	ID, Text string
	X, Y     float64
}

// Whiteboard drags sticky notes on a canvas; cue Drop.
func Whiteboard(notes *[]StickyNote) ui.Element {
	c := ui.Current()
	if notes == nil || len(*notes) == 0 {
		panic("project: Whiteboard needs notes")
	}
	ids := make([]string, len(*notes))
	for i, note := range *notes {
		ids[i] = note.ID
	}
	unique("Whiteboard", ids)
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(80)), style.Radius(t.Radius), style.Overflow(style.Clip), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
	step := t.Space(5)
	root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		dot := t.Space(0.25)
		for y := r.Y + step; y < r.Y+r.H; y += step {
			for x := r.X + step; x < r.X+r.W; x += step {
				p.Fill(ui.Rect{X: x - dot, Y: y - dot, W: 2 * dot, H: 2 * dot}, style.Palette.Border, dot)
			}
		}
	}))
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, note := range *notes {
			if note.ID == "" || note.Text == "" || note.X < 0 || note.X > 1 || note.Y < 0 || note.Y > 1 || !finite(note.X) || !finite(note.Y) {
				panic(fmt.Sprintf("project: Whiteboard has an invalid note %q", note.ID))
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(note.ID)
			ink := labelInk(t, note.ID)
			// TODO(mygo 1.0): .Width(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(t.Background.Mix(ink, 0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(ink.Alpha(0.35)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			card := ui.ButtonBase().Style(style.Position(style.Absolute), style.Width(t.Space(36)), style.Padding(t.Space(2.5)), style.Radius(t.Space(1)), style.Background(t.Background.Mix(ink, 0.16)), style.BorderWidth(1), style.BorderColor(ink.Alpha(0.35)), style.Cursor(style.CursorGrab)).Focusable().Label(note.Text)
			room := func() []float32 {
				a, s := root.LayoutBounds(), card.LayoutBounds()
				return []float32{a.W, a.H, max(0, a.W-s.W), max(0, a.H-s.H)}
			}
			used := room()
			kit.Settle(card, used, room)
			xLimit, yLimit := 1.0, 1.0
			if used[0] > 0 {
				xLimit = float64(used[2]) / float64(used[0])
			}
			if used[1] > 0 {
				yLimit = float64(used[3]) / float64(used[1])
			}
			(*notes)[i].X = max(0, min(xLimit, (*notes)[i].X))
			(*notes)[i].Y = max(0, min(yLimit, (*notes)[i].Y))
			// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
			card.Style(style.Left(float32((*notes)[i].X) * used[0])).Style(style.Top(float32((*notes)[i].Y) * used[1]))
			// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
			dx, dy, held := card.Dragged()
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			lift := card.AnimateTo("lift", unit(held), ui.Snappy)
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			card.AnimatePose(style.Transform{Scale: 1 + 0.03*unit(held)}, ui.Snappy)
			// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
			card.Style(style.Shadow(style.BoxShadow{X: 0, Y: 1 + 3*lift, Blur: 3 + 9*lift, Spread: 0, Color: kit.Shade(0.06 + 0.08*lift)}))
			card.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(note.Text).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill))
			})
			// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
			moved := ui.Local(card, "moved", func() bool { return false })
			if held {
				if used[0] > 0 && used[1] > 0 && (dx != 0 || dy != 0) {
					x := max(0, min(xLimit, (*notes)[i].X+float64(dx)/float64(used[0])))
					y := max(0, min(yLimit, (*notes)[i].Y+float64(dy)/float64(used[1])))
					if x != (*notes)[i].X || y != (*notes)[i].Y {
						(*notes)[i].X, (*notes)[i].Y = x, y
						root.SetChanged()
						*moved = true
					}
				}
			} else if *moved {
				*moved = false
				sound.Play(sound.Drop)
				kit.Log("Whiteboard", "moved", "id", note.ID)
			}
		}
	})
	kit.Settle(root, []float32{root.LayoutBounds().W, root.LayoutBounds().H}, func() []float32 {
		return []float32{root.LayoutBounds().W, root.LayoutBounds().H}
	})
	return root
}
