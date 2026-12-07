package choice

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tile is a labeled Lucide icon tile.
type Tile struct{ Label, Icon string }

// OptionTiles is icon tiles choosing several; checks pop in.
func OptionTiles(label string, tiles []Tile, selected *[]string) ui.Element {
	c := ui.Current()
	labels := make([]string, len(tiles))
	for i, tl := range tiles {
		labels[i] = tl.Label
		icon.Must(tl.Icon)
	}
	distinct("OptionTiles", labels)
	subset("OptionTiles", labels, selected)
	if label == "" {
		panic("choice: OptionTiles needs a label")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(3))).Label(label).FocusGroup(ui.Horizontal)
	return root.Children(func() {
		for _, tl := range tiles {
			on := slices.Contains(*selected, tl.Label)
			shown := on
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(tl.Label)
			// TODO(mygo 1.0): ui.ToggleBase takes a signal in 1.0, not a pointer: keep on in a *ui.Signal and pass it
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.ToggleBase(&on).Label(tl.Label).Style(s.Direction(s.Vertical), s.Gap(t.Space(2)), s.Radius(t.Radius+2)).Size(t.Space(24), t.Space(20))
			edge, fill, fg := s.Palette.Border, s.Palette.Background, s.Palette.Text
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if shown {
				edge, fill, fg = s.Palette.Accent, s.Palette.Accent.Alpha(0.06), s.Palette.Accent
			} else if b.Hovered() {
				edge = t.Border.Mix(t.Text, 0.25)
			}
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Background(b.AnimateColor("fill", fill, ui.Snappy)).Border(1, b.AnimateColor("edge", edge, ui.Snappy))
			kit.Press(b).Children(func() {
				// TODO(mygo 1.0): .TextColor(b.AnimateColor("fg", fg, quick)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Icon(icon.Must(tl.Icon)).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(b.AnimateColor("fg", fg, quick)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(tl.Label).Style(s.FontSize(t.Rem(0.85)))
				// TODO(mygo 1.0): .Top(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Right(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				badge := ui.Box().Style(s.Attach(s.AnchorTopRight, s.AnchorTopRight), s.Top(t.Space(1.5)), s.Right(t.Space(1.5)), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.
					Accent), s.TextColor(s.Palette.
					AccentText)).Size(t.Space(5), t.Space(5))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				k := badge.AnimateTo("pop", unit(shown), ui.Bouncy)
				// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				badge.Scale(max(k, 0), max(k, 0)).Style(ui.LiveOpacity(min(max(k, 0), 1))).Children(func() {
					ui.Icon(icon.Must("check")).Size(theme.IconSizePx, theme.IconSizePx)
				})
			})
			if kit.Changed(b, sound.Toggle) {
				*selected = flip(*selected, tl.Label)
				root.SetChanged()
				kit.Log("OptionTiles", "toggled", "count", len(*selected))
			}
		}
	})
}
