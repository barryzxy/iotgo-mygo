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
	root := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(80)), style.Radius(t.Radius), style.Overflow(style.Clip), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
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
		for i, note := range *notes {
			if note.ID == "" || note.Text == "" || note.X < 0 || note.X > 1 || note.Y < 0 || note.Y > 1 || !finite(note.X) || !finite(note.Y) {
				panic(fmt.Sprintf("project: Whiteboard has an invalid note %q", note.ID))
			}

			ink := labelInk(t, note.ID)
			card := ui.ButtonBase().Style(style.Position(style.Absolute), style.Width(t.Space(36)), style.Padding(t.Space(2.5)), style.Radius(t.Space(1)), style.Background(t.Background.Mix(ink, 0.16)), style.BorderWidth(1), style.BorderColor(ink.Alpha(0.35)), style.Cursor(style.CursorGrab)).Focusable().Label(note.Text).Key(note.ID)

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
			card.Style(style.Left(float32((*notes)[i].X) * used[0])).Style(style.Top(float32((*notes)[i].Y) * used[1]))
			dx, dy, held := card.Dragged()
			lift := card.AnimateTo("lift", unit(held), ui.Snappy)
			card.AnimatePose(style.Transform{Scale: 1 + 0.03*unit(held)}, ui.Snappy)
			card.Style(style.Shadow(style.BoxShadow{X: 0, Y: 1 + 3*lift, Blur: 3 + 9*lift, Spread: 0, Color: kit.Shade(0.06 + 0.08*lift)}))
			card.Children(func() {
				ui.Text(note.Text).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill))
			})
			moved := ui.NewSignal[bool](false)
			if held {
				if used[0] > 0 && used[1] > 0 && (dx != 0 || dy != 0) {
					x := max(0, min(xLimit, (*notes)[i].X+float64(dx)/float64(used[0])))
					y := max(0, min(yLimit, (*notes)[i].Y+float64(dy)/float64(used[1])))
					if x != (*notes)[i].X || y != (*notes)[i].Y {
						(*notes)[i].X, (*notes)[i].Y = x, y
						root.SetChanged()
						moved.Set(true)
					}
				}
			} else if moved.Peek() {
				moved.Set(false)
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
