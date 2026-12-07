package dashboard

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WidgetGridOptions word the grid; Hint sits under each title.
type WidgetGridOptions struct{ Hint string }

// WidgetGrid lays widgets in two columns, dragged; cue Drop.
func WidgetGrid(titles *[]string, o WidgetGridOptions) ui.Element {
	c := ui.Current()
	if titles == nil || len(*titles) == 0 {
		panic("dashboard: WidgetGrid needs widgets")
	}
	unique("WidgetGrid", *titles)
	def(&o.Hint, "Drag to reorder")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	gridID := ui.Local(root, "gridID", func() *int { return new(int) })
	moveTitle, moveTo := "", -1
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, title := range *titles {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(title)
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tile := kit.Card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.MinWidth(0), s.Cursor(s.CursorGrab), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true})).Focusable().Label(title).Drag(widgetDrag{id: *gridID, title: title})

			over := false
			// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
			if d, ok := ui.DragOver[widgetDrag](tile); ok && d.id == *gridID && d.title != title {
				over = true
			}
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			lift := unit(tile.Hovered()) * 0.5
			// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Dragging() is gone: use .OnDragging(func(bool) { … })
			tile.Background(tile.AnimateColor("bg", t.Background.Mix(t.Surface, lift).Mix(s.Palette.Accent.Alpha(0.1), unit(over)).
				Mix(t.Surface, unit(tile.Dragging())), ui.Snappy)).
				BorderColor(tile.AnimateColor("edge", t.Border.Mix(t.Accent, unit(over)), ui.Snappy))
			kit.Stagger(root, tile, i).Children(func() {
				ink := palette(t, i)
				// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(ink.Alpha(0.12)), s.TextColor(ink)).
					Children(func() { ui.Icon(icon.Must("layout-dashboard")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx) })
				// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Hint).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.SingleLine(true))
				})
				ui.Icon(icon.Must("grip-vertical")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
			})
			// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
			if d, ok := ui.Drop[widgetDrag](tile); ok && d.id == *gridID {
				moveTitle, moveTo = d.title, i
			}
		}
	})
	if moveTitle != "" {
		from := slices.Index(*titles, moveTitle)
		if from >= 0 && from != moveTo {
			*titles = slices.Delete(*titles, from, from+1)
			*titles = slices.Insert(*titles, moveTo, moveTitle)
			root.SetChanged()
			sound.Play(sound.Drop)
			kit.Log("WidgetGrid", "moved", "from", from, "to", moveTo)
		}
	}
	return root
}

type widgetDrag struct {
	id    *int
	title string
}
