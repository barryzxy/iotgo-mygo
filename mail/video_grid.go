package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VideoGrid shows participant tiles and speaker rings.
func VideoGrid(participants []Participant) ui.Element {
	c := ui.Current()
	if len(participants) == 0 {
		panic("mail: VideoGrid needs participants")
	}
	ids := make([]string, len(participants))
	for i, p := range participants {
		if p.Name == "" {
			panic(fmt.Sprintf("mail: VideoGrid participant %q needs a name", p.ID))
		}
		ids[i] = p.ID
	}
	unique("VideoGrid", ids)
	t := c.Theme()
	cols := 3
	switch {
	case len(participants) == 1:
		cols = 1
	case len(participants) <= 4:
		cols = 2
	}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(cols, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, p := range participants {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(p.ID)
			// TODO(mygo 1.0): .Height(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(t.Text.Mix(t.Accent, 0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tile := ui.Box().Style(s.Height(t.Space(30)), s.Radius(t.Radius), s.Background(t.Text.Mix(t.Accent, 0.12)), s.Align(s.Center), s.Justify(s.Center))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			tile.Border(t.Space(0.5), tile.AnimateColor("speaker", s.Palette.Accent.Alpha(unit(p.Speaking)), ui.Snappy))
			room := tile.LayoutBounds().W
			kit.Settle(tile, []float32{room}, func() []float32 { return []float32{tile.LayoutBounds().W} })
			// Insets, pill padding, icon and gap around the name.
			text := min(t.Space(30), max(0, room-t.Space(10)-12))
			kit.Stagger(root, tile, i).Children(func() {
				avatar(p.Name, 14)
				// TODO(mygo 1.0): .Left(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Bottom(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Bottom(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0.55)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				pill := ui.Row().Style(s.Position(s.Absolute), s.Left(t.Space(2)), s.Bottom(t.Space(2)), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.
					Text.Alpha(0.55)), s.TextColor(s.Palette.
					Background))
				pill.Children(func() {
					switch {
					case p.Muted:
						// TODO(mygo 1.0): .TextColor(t.Danger.Mix(t.Background, 0.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						glyph("mic-off", 12).Style(s.TextColor(t.Danger.Mix(t.Background, 0.3)))
					case p.Speaking:
						glyph("audio-lines", 12)
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(text), s.SingleLine(true))
				})
			})
		}
	})
	return root
}
