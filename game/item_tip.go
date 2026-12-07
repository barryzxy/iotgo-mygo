package game

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stat is one stat; Delta compares with worn gear.
type Stat struct {
	Name         string
	Value, Delta int
}

// ItemDetail is an item with stats; Text, Level optional.
type ItemDetail struct {
	Name, Kind, Icon, Text string
	Rarity                 Rarity
	Level                  int
	Stats                  []Stat
}

// ItemTipOptions word the card; Rarities names Common to Legendary.
type ItemTipOptions struct {
	Level    string
	Rarities [5]string
}

// ItemTip is an item card with its stats.
func ItemTip(it ItemDetail, o ItemTipOptions) ui.Element {
	c := ui.Current()
	if it.Name == "" || it.Icon == "" || it.Kind == "" || it.Level < 0 {
		panic(fmt.Sprintf("game: ItemTip %q needs a name, icon, kind and a level of at least 0", it.Name))
	}
	validRarity("ItemTip", it.Name, it.Rarity)
	names := make([]string, len(it.Stats))
	for i, s := range it.Stats {
		names[i] = s.Name
	}
	if len(names) > 0 {
		unique("ItemTip", names)
	}
	def(&o.Level, "Requires level %d")
	for i, name := range [...]string{"Common", "Uncommon", "Rare", "Epic", "Legendary"} {
		def(&o.Rarities[i], name)
	}
	t := c.Theme()
	ink := rarityInk(t, it.Rarity)
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(ink.Alpha(0.55)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4)), style.BorderWidth(1), style.BorderColor(ink.Alpha(0.55))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(tile(it.Icon, ink, t.Space(12)), style.Transform{Scale: 0.7, Rotate: -10}, 0)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(it.Name).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.TextColor(ink), style.Width(style.Fill))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Rarities[it.Rarity]).Style(style.FontSize(t.Rem(0.72)), style.FontWeight(style.Bold), style.TextColor(ink), style.NoShrink(true))
					// TODO(mygo 1.0): .Background(style.Palette.TextMuted.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Size(t.Space(0.75), t.Space(0.75)).Style(style.NoShrink(true), style.Radius(999), style.Background(style.Palette.TextMuted.Alpha(0.6)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(it.Kind).Style(style.FontSize(t.Rem(0.72)), style.MinWidth(0), style.SingleLine(true))
				})
			})
		})
		if len(it.Stats) > 0 {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(2.5), 0), style.BorderColor(style.Palette.Border), style.BorderWidth(1, 0, 1, 0))
			list.Children(func() {
				for i, s := range it.Stats {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(s.Name)
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center))
					kit.Stagger(list, row, i).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(s.Name).Style(style.FontSize(t.Rem(0.78)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(fmt.Sprint(s.Value)).Style(style.FontSize(t.Rem(0.82)), style.FontWeight(style.Bold), style.NoShrink(true))
						if s.Delta != 0 {
							tone := style.Palette.Success
							if s.Delta < 0 {
								tone = style.Palette.Danger
							}
							kit.Chip(fmt.Sprintf("%+d", s.Delta), tone)
						}
					})
				}
			})
		}
		if it.Text != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(it.Text).Style(style.FontSize(t.Rem(0.78)), style.Width(style.Fill), style.Wrap(true))
		}
		if it.Level > 0 {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(o.Level, it.Level)).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold))
		}
	})
	return root
}
