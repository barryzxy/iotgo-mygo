package game

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Item is one inventory item; blank Name means empty.
type Item struct {
	Name, Icon string
	Count      int
	Rarity     Rarity
}

// InventoryOptions word the grid; Slot takes name and count.
type InventoryOptions struct {
	Title, Empty, Slot, Used string
	Columns                  int
}

// Inventory is a slot grid; dragging swaps slots; cue Drop.
func Inventory(slots *[]Item, o InventoryOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Inventory")
	if slots == nil || len(*slots) == 0 || o.Columns < 0 {
		panic(fmt.Sprintf("game: Inventory %q needs slots", o.Title))
	}
	used := 0
	for i, it := range *slots {
		if it.Name == "" {
			continue
		}
		validRarity("Inventory", it.Name, it.Rarity)
		if it.Icon == "" || it.Count < 1 {
			panic(fmt.Sprintf("game: Inventory %q slot %d needs an icon and a count of at least 1", it.Name, i))
		}
		used++
	}
	def(&o.Empty, "Empty slot %d")
	def(&o.Slot, "%s × %d")
	def(&o.Used, "%d / %d")
	if o.Columns == 0 {
		o.Columns = 5
	}
	t := c.Theme()
	root := card().Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	id := ui.Local(root, "id", func() *int { return new(int) })
	from, to := -1, -1
	root.Children(func() {
		kit.CardHead("backpack", o.Title, func() { kit.Chip(fmt.Sprintf(o.Used, used, len(*slots)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Columns(o.Columns) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Columns(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Box().Style(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)))
		grid.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, it := range *slots {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				slot := ui.Box().Style(s.AspectRatio(1), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Focusable()
				// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
				_, over := ui.DragOver[slotDrag](slot)
				ink := rarityInk(t, it.Rarity)
				if it.Name == "" {
					ink = s.Palette.Border
					slot.Label(fmt.Sprintf(o.Empty, i+1))
				} else {
					label := it.Name
					if it.Count > 1 {
						label = fmt.Sprintf(o.Slot, it.Name, it.Count)
					}
					// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
					slot.Label(label).Style(s.Cursor(s.CursorGrab)).Drag(slotDrag{grid: *id, from: i})
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				slot.Background(slot.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.5).Mix(ink.Alpha(0.12), unit(it.Name != "")).
					Mix(s.Palette.Accent.Alpha(0.2), unit(over)), ui.Snappy))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				slot.Border(1, slot.AnimateColor("line", ink.Alpha(0.6).Mix(t.Accent, unit(over)), ui.Snappy))
				kit.Stagger(grid, slot, i).Children(func() {
					if it.Name == "" {
						return
					}
					c.Key(it.Name)
					// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(glyph(it.Icon, 22).Style(s.TextColor(ink)), s.Transform{Scale: 0.6}, 0)
					if it.Count > 1 {
						// TODO(mygo 1.0): .Right(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Bottom(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Bottom(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Position(s.Absolute), s.Right(t.Space(1)), s.Bottom(t.Space(0.5))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.62)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Numeric(fmt.Sprint(it.Count)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.62)), s.FontWeight(s.Bold), s.NoShrink(true))
						})
					}
				})
				// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
				if d, ok := ui.Drop[slotDrag](slot); ok && d.grid == *id && d.from != i {
					from, to = d.from, i
				}
			}
		})
	})
	if from >= 0 {
		(*slots)[from], (*slots)[to] = (*slots)[to], (*slots)[from]
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("Inventory", "moved", "from", from, "to", to)
	}
	return root
}

type slotDrag struct {
	grid *int
	from int
}
