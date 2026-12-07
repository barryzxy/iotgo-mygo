package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RetroColumn is one retrospective column.
type RetroColumn struct {
	Title string
	Cards []string
}

// RetroOptions word the add button and a new card.
type RetroOptions struct{ Add, NewCard string }

// Retro shows went-well, improve, and actions columns; cue Pop.
func Retro(columns *[]RetroColumn, o RetroOptions) ui.Element {
	c := ui.Current()
	if columns == nil || len(*columns) == 0 {
		panic("project: Retro needs columns")
	}
	titles := make([]string, len(*columns))
	for i, column := range *columns {
		titles[i] = column.Title
		for _, text := range column.Cards {
			if text == "" {
				panic(fmt.Sprintf("project: Retro column %q has an empty card", column.Title))
			}
		}
	}
	unique("Retro", titles)
	def(&o.Add, "Add card")
	def(&o.NewCard, "New card")
	t := c.Theme()
	looks := []struct {
		glyph string
		ink   s.Color
	}{{"thumbs-up", s.Palette.Success}, {"wrench", s.Palette.Warning}, {"rocket", s.Palette.Accent}}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Role(ui.RoleGroup)
	addColumn := -1
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, column := range *columns {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(column.Title)
			look := looks[i%len(looks)]
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(look.ink.Alpha(0.07)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			zone := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(2)), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(look.ink.Alpha(0.07)))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(zone, s.Transform{Y: t.Space(2)}, 0)
			zone.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(0, t.Space(0.5))).Children(func() {
					// TODO(mygo 1.0): .TextColor(look.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					glyph(look.glyph, 14).Style(s.TextColor(look.ink))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(column.Title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					kit.Chip(fmt.Sprint(len(column.Cards)), look.ink)
				})
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				cards := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				cards.Children(func() {
					for j, text := range column.Cards {
						c.Key(j)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						note := ui.Text(text).Style(s.FontSize(t.Rem(0.78)), s.Width(s.Fill), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
							Background), s.BorderWidth(1), s.BorderColor(s.Palette.
							Border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: kit.Shade(0.05)}))
						kit.Stagger(cards, note, j)
					}
				})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				add := kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5)), s.Radius(t.Radius)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				add.Background(add.AnimateColor("bg", look.ink.Alpha(0).Mix(look.ink.Alpha(0.12), unit(add.Hovered())), ui.Snappy))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				add.TextColor(add.AnimateColor("ink", t.TextMuted.Mix(look.ink, unit(add.Hovered())), ui.Snappy))
				add.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						glyph("plus", 14)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(o.Add).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					})
				})
				// TODO(mygo 1.0): this handler changes addColumn, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				add.OnClick(func() {
					addColumn = i
				})
			})
		}
	})
	if addColumn >= 0 {
		(*columns)[addColumn].Cards = append((*columns)[addColumn].Cards, o.NewCard)
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("Retro", "added", "column", addColumn, "cards", len((*columns)[addColumn].Cards))
	}
	return root
}
