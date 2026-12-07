package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SharedMoveOptions tune a SharedMove.
type SharedMoveOptions struct {
	// Back labels the button closing the detail; "Back" when empty.
	Back string
}

// shared is one SharedMove item's flight identity.
type shared struct {
	root uint64
	i    int
}

// SharedMove flies a list item into its detail and back.
func SharedMove(items []string, open *int, detail func(i int), o SharedMoveOptions) ui.Element {
	c := ui.Current()
	if len(items) == 0 || open == nil || detail == nil || *open < -1 || *open >= len(items) {
		panic("motion: SharedMove needs items, an open index from -1 and a detail")
	}
	for _, s := range items {
		if s == "" {
			panic("motion: SharedMove items need text")
		}
	}
	if o.Back == "" {
		o.Back = "Back"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Gap(t.Space(2)))
	id := root.ID()
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	fly := func(i int) ui.ElementTransition {
		return ui.ElementTransition{Animation: &ui.Snappy, Match: shared{id, i}}
	}
	return root.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *open < 0 {
			for i, s := range items {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				row := ui.ButtonBase().Label(s).Style(style.Padding(t.Space(3)), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Transition(fly(i))
				bg := style.Palette.Surface
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if row.Hovered() {
					bg = style.Palette.SurfaceHover
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				kit.Press(row.Background(bg)).Children(func() { ui.Text(s) })
				if kit.Clicked(row, sound.Open) {
					*open = i
					root.SetChanged()
					kit.Log("SharedMove", "opened", "index", i)
				}
			}
			return
		}
		i := *open
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		card := kit.Card(c.Key("detail")).Style(style.Padding(t.Space(4)), style.Gap(t.Space(3)), style.Align(style.Start)).Transition(fly(i))
		card.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(items[i]).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.25)))
			detail(i)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if kit.Clicked(ui.Button(o.Back), sound.Close) {
				*open = -1
				root.SetChanged()
				kit.Log("SharedMove", "closed", "index", i)
			}
		})
	})
}
