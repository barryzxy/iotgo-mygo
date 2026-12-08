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
	id := ui.NewSignal(new(int))
	from, to := -1, -1
	root.Children(func() {
		kit.CardHead("backpack", o.Title, func() { kit.Chip(fmt.Sprintf(o.Used, used, len(*slots)), s.Palette.Accent) })
		grid := ui.Box().Style(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)))
		grid.Children(func() {
			for i, it := range *slots {
				slot := ui.Box().Style(s.AspectRatio(1), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Focusable().Key(i)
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
					slot.Label(label).Style(s.Cursor(s.CursorGrab)).Drag(slotDrag{grid: *id, from: i})
				}
				slot.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(0.5).Mix(ink.Alpha(0.12), unit(it.Name != "")).
						Mix(s.Palette.Accent.Alpha(0.2), unit(over))
				}, ui.Snappy).Get))
				slot.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.6).Mix(t.Accent, unit(over)) }, ui.Snappy).Get))
				kit.Stagger(grid, slot, i).Children(func() {
					if it.Name == "" {
						return
					}
					kit.Arrive(glyph(it.Icon, 22).Style(s.TextColor(ink)), s.Transform{Scale: 0.6}, 0).Key(it.Name)
					if it.Count > 1 {
						ui.Box().Style(s.Position(s.Absolute), s.Right(t.Space(1)), s.Bottom(t.Space(0.5))).Children(func() {
							kit.Numeric(fmt.Sprint(it.Count)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.62)), s.FontWeight(s.Bold), s.NoShrink(true))
						})
					}
				})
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
