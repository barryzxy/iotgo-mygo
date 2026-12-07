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
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	id := root.ID()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	moved := ui.Local(root, "moved", func() string { return "" })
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
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("Kanban", "moved", "lane", lane, "to", at)
	}
	side := 1
	if c.Direction() == ui.RightToLeft {
		side = -1
	}
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	slide := func(card string) ui.ElementTransition {
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		return ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Scale: 0.96}, Position: true, Match: kanbanDrag{id, card}}
	}
	var cols []func()
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for li, ln := range *lanes {
		cols = append(cols, func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				ui.Text(ln.Title).Style(s.FontWeight(s.Bold), s.Grow(1))
				kit.Numeric(fmt.Sprint(len(ln.Cards))).Style(s.TextColor(s.Palette.TextMuted))
			})
			// TODO(mygo 1.0): .MinHeight(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			zone := ui.Column().Style(s.Width(s.Fill), s.MinHeight(t.Space(16)), s.Padding(0, 0, t.Space(8), 0), s.Gap(t.Space(2)), s.Radius(t.Radius)).Role(ui.RoleList).Label(ln.Title)
			// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
			_, over := ui.DragOver[kanbanDrag](zone)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			zone.Background(zone.AnimateColor("bg", s.Palette.Accent.Alpha(0.08*unit(over)), ui.Snappy))
			took := false
			zone.Children(func() {
				for ci, card := range ln.Cards {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(card)
					// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
					b := ui.Box().Style(s.Width(s.Fill), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
						Border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)}), s.Cursor(s.CursorGrab)).Focusable().Label(card).
						Drag(kanbanDrag{id, card}).Transition(slide(card))
					if *moved == card {
						b.AutoFocus()
						*moved = ""
					}
					// TODO(mygo 1.0): Dragging() is gone: use .OnDragging(func(bool) { … })
					if b.Dragging() {
						// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
						b.Style(ui.LiveOpacity(0.4))
					}
					b.Children(func() { ui.Text(card) })
					// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
					if d, ok := ui.Drop[kanbanDrag](b); ok && d.id == id {
						took = true
						move(d.card, li, ci)
					}
					step := func(lane, at int) {
						if lane >= 0 && lane < len(*lanes) {
							*moved = card
							move(card, lane, at)
						}
					}
					// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
					switch {
					case b.Shortcut(ui.Alt, ui.KeyUp):
						step(li, ci-1)
					case b.Shortcut(ui.Alt, ui.KeyDown):
						step(li, ci+2)
					case b.Shortcut(ui.Alt, ui.KeyLeft):
						step(li-side, ci)
					case b.Shortcut(ui.Alt, ui.KeyRight):
						step(li+side, ci)
					}
				}
			})
			if d, ok := ui.Drop[kanbanDrag](zone); ok && d.id == id && !took {
				move(d.card, li, len(ln.Cards))
			}
		})
	}
	return root.Children(func() { layout.Board(cols) })
}
