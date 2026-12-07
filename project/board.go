package project

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Lane is one Kanban column.
type Lane struct {
	Title string
	Cards []Task
}

// BoardOptions are the board labels; New titles added cards.
type BoardOptions struct{ Add, New, Empty string }

// Board adds draggable Kanban cards; cue Drop.
func Board(lanes *[]Lane, o BoardOptions) ui.Element {
	c := ui.Current()
	if lanes == nil || len(*lanes) == 0 {
		panic("project: Board needs lanes")
	}
	var titles, ids []string
	for _, lane := range *lanes {
		titles = append(titles, lane.Title)
		for _, task := range lane.Cards {
			validTask("Board", task)
			ids = append(ids, task.ID)
		}
	}
	unique("Board", titles)
	unique("Board", ids)
	def(&o.Add, "Add card")
	def(&o.New, "New card")
	def(&o.Empty, "Drop cards here")
	t := c.Theme()
	heads := []s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Warning, s.Palette.Success}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	gridID := ui.Local(root, "gridID", func() *int { return new(int) })
	made := ui.Local(root, "made", func() int { return 0 })
	addLane, moveID, toLane, before := -1, "", -1, ""
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for li, lane := range *lanes {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(lane.Title)
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			zone := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Padding(t.Space(2)), s.Radius(t.Radius))
			// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
			_, over := ui.DragOver[boardDrag](zone)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			zone.Background(zone.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.5).Mix(s.Palette.Accent.Alpha(0.1), unit(over)), ui.Snappy))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			zone.Border(1, zone.AnimateColor("line", s.Palette.Border.Alpha(0).Mix(s.Palette.Accent.Alpha(0.5), unit(over)), ui.Snappy))
			zone.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(1))).Children(func() {
					// TODO(mygo 1.0): .Background(heads[li%len(heads)]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Size(t.Space(2), t.Space(2)).Style(s.NoShrink(true), s.Radius(999), s.Background(heads[li%len(heads)]))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(lane.Title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					kit.Chip(fmt.Sprint(len(lane.Cards)), s.Palette.TextMuted)
				})
				// Cards share a parent only with cards.
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				cards := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				cards.Children(func() {
					for ci, task := range lane.Cards {
						c.Key(task.ID)
						// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						row := kit.Lift(kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(2.5)), s.Cursor(s.CursorGrab), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true})).Focusable().Label(task.Title).
							Drag(boardDrag{grid: *gridID, id: task.ID}),
						)
						kit.Stagger(cards, row, ci).Children(func() { taskFace(task) })
						// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
						if d, ok := ui.Drop[boardDrag](row); ok && d.grid == *gridID {
							moveID, toLane, before = d.id, li, task.ID
						}
					}
					if len(lane.Cards) == 0 {
						// TODO(mygo 1.0): .Height(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(14)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.BorderStyle(s.Dashed)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.7)))
						})
					}
				})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				add := kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Width(s.Fill), s.Padding(t.Space(1.5)), s.Radius(t.Radius)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				add.Background(add.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(add.Hovered())), ui.Snappy))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				add.TextColor(add.AnimateColor("ink", t.TextMuted.Mix(t.Text, unit(add.Hovered())), ui.Snappy))
				add.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						glyph("plus", 14)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(o.Add).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					})
				})
				// TODO(mygo 1.0): this handler changes addLane, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				add.OnClick(func() {
					addLane = li
				})
			})
			if d, ok := ui.Drop[boardDrag](zone); ok && d.grid == *gridID && moveID == "" {
				moveID, toLane, before = d.id, li, ""
			}
		}
	})
	if addLane >= 0 {
		id := ""
		for id == "" || slices.Contains(ids, id) {
			*made++
			id = fmt.Sprint("new-", *made)
		}
		(*lanes)[addLane].Cards = append((*lanes)[addLane].Cards, Task{ID: id, Title: o.New})
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("Board", "added", "lane", addLane)
	}
	if moveID != "" && moveID != before && moveCard(*lanes, moveID, toLane, before) {
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("Board", "moved", "lane", toLane)
	}
	return root
}

// moveCard moves card id before card before; false if unmoved.
func moveCard(lanes []Lane, id string, to int, before string) bool {
	var task Task
	from, was := -1, -1
	for li := range lanes {
		if i := slices.IndexFunc(lanes[li].Cards, func(t Task) bool { return t.ID == id }); i >= 0 {
			task, from, was = lanes[li].Cards[i], li, i
			lanes[li].Cards = slices.Delete(lanes[li].Cards, i, i+1)
		}
	}
	at := slices.IndexFunc(lanes[to].Cards, func(t Task) bool { return t.ID == before })
	if at < 0 {
		at = len(lanes[to].Cards)
	}
	lanes[to].Cards = slices.Insert(lanes[to].Cards, at, task)
	return from != to || was != at
}

type boardDrag struct {
	grid *int
	id   string
}
