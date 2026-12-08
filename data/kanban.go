package data

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Lane is a titled column of cards.
type Lane struct {
	Title string
	Cards []string
}

type kanbanDrag struct {
	id   uint64
	card string
}

// Kanban drags cards between lanes; Alt+arrows move them.
func Kanban(label string, lanes *[]Lane) ui.Element {
	c := ui.Current()
	if label == "" || lanes == nil || len(*lanes) == 0 {
		panic(fmt.Sprintf("data: Kanban %q needs lanes", label))
	}
	var titles, cards []string
	for _, l := range *lanes {
		titles = append(titles, l.Title)
		cards = append(cards, l.Cards...)
	}
	unique("Kanban", label, titles)
	if len(cards) > 0 {
		unique("Kanban", label, cards)
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	id := root.ID()
	// The board is made again from the lanes after a card moves, so every
	// card points at the lane it is in now. focus names the card that moved,
	// so the focus follows it to its new lane.
	rev := ui.NewSignal(0)
	focus := ui.NewSignal("")
	ui.Watch(focus.Get, func(v, _ string) {
		if v != "" {
			c.After(0, func() { focus.Set("") })
		}
	})
	move := func(card string, lane, at int) {
		from, i := 0, 0
		for l, ln := range *lanes {
			if k := slices.Index(ln.Cards, card); k >= 0 {
				from, i = l, k
			}
		}
		next := slices.Clone(*lanes)
		for l := range next {
			next[l].Cards = slices.Clone(next[l].Cards)
		}
		next[from].Cards = slices.Delete(next[from].Cards, i, i+1)
		if from == lane && at > i {
			at--
		}
		at = min(max(at, 0), len(next[lane].Cards))
		if from == lane && at == i {
			return
		}
		next[lane].Cards = slices.Insert(next[lane].Cards, at, card)
		*lanes = next
		focus.Set(card)
		rev.Set(rev.Peek() + 1)
		sound.Play(sound.Drop)
		kit.Log("Kanban", "moved", "lane", lane, "to", at)
	}
	side := 1
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		side = -1
	}
	// A moved card flies from where it was to where it lands: the
	// match is the card's own name, so the card made in its new lane
	// carries on from the pose of the one that left.
	slide := func(card string) s.Attr {
		return s.Of(s.Enter(s.Scale(0.96)), ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Match: kanbanDrag{id, card}}))
	}
	root.Children(func() {
		ui.DynamicOn(rev.Get, func(int) {
			cols := make([]func(), 0, len(*lanes))
			for li, ln := range *lanes {
				li, ln := li, ln
				cols = append(cols, func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
						ui.Text(ln.Title).Style(s.FontWeight(s.Bold), s.Grow(1))
						kit.Numeric(fmt.Sprint(len(ln.Cards))).Style(s.TextColor(s.Palette.TextMuted))
					})
					zone := ui.Column().Style(s.Width(s.Fill), s.MinHeight(t.Space(16)), s.Padding(0, 0, t.Space(8), 0), s.Gap(t.Space(2)), s.Radius(t.Radius)).Role(ui.RoleList).Label(ln.Title)
					// The lane tints while a card is dragged over it, and takes
					// a card dropped on its own floor at the end.
					over := ui.NewSignal(false)
					zone.OnDragOver(func(_ kanbanDrag, ov bool) { over.Set(ov) })
					zone.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.08 * unit(over.Get())) }, ui.Snappy).Get))
					zone.OnDrop(func(d kanbanDrag, _ ui.Point) {
						if d.id == id {
							move(d.card, li, len(ln.Cards))
						}
					})
					zone.Children(func() {
						for ci, card := range ln.Cards {
							ci, card := ci, card
							b := ui.Box().Style(s.Width(s.Fill), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
								Border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)}), s.Cursor(s.CursorGrab)).Focusable().Label(card).
								Drag(kanbanDrag{id, card}).Key(card)
							b.Style(slide(card))
							if focus.Peek() == card {
								b.AutoFocus()
							}
							// A card being dragged fades, where it stands.
							dragging := ui.NewSignal(false)
							b.OnDragging(func(v bool) { dragging.Set(v) })
							b.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 {
								if dragging.Get() {
									return 0.4
								}
								return 1
							}, ui.Snappy).Get))
							b.Children(func() { ui.Text(card) })
							b.OnDrop(func(d kanbanDrag, _ ui.Point) {
								if d.id == id {
									move(d.card, li, ci)
								}
							})
							step := func(lane, at int) {
								if lane >= 0 && lane < len(*lanes) {
									move(card, lane, at)
								}
							}
							b.OnShortcut(ui.Alt, ui.KeyUp, func() { step(li, ci-1) })
							b.OnShortcut(ui.Alt, ui.KeyDown, func() { step(li, ci+2) })
							b.OnShortcut(ui.Alt, ui.KeyLeft, func() { step(li-side, ci) })
							b.OnShortcut(ui.Alt, ui.KeyRight, func() { step(li+side, ci) })
						}
					})
				})
			}
			layout.Board(cols)
		})
	})
	return root
}
