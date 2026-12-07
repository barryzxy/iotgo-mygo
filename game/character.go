package game

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Hero is a character card's data; MaxMP 0 hides mana.
type Hero struct {
	Name, Class string
	Level       int
	HP, MaxHP   int
	MP, MaxMP   int
	Stats       []Stat
}

// CharacterOptions word the card; Points takes current and max.
type CharacterOptions struct{ Level, HP, MP, Points string }

// Character is a character card with level, points and stats.
func Character(h Hero, o CharacterOptions) ui.Element {
	c := ui.Current()
	if h.Name == "" || h.Class == "" || h.Level < 1 || h.MaxMP < 0 || h.MP < 0 || h.MP > h.MaxMP {
		panic(fmt.Sprintf("game: Character %q needs a name, class, level and 0 <= mp <= max", h.Name))
	}
	names := make([]string, len(h.Stats))
	for i, s := range h.Stats {
		names[i] = s.Name
	}
	if len(names) > 0 {
		unique("Character", names)
	}
	def(&o.Level, "Lv %d")
	def(&o.HP, "HP")
	def(&o.MP, "MP")
	def(&o.Points, "%d / %d")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.NoShrink(true)).Children(func() {
				display.Avatar(h.Name, nil).Size(t.Space(14), t.Space(14))
				// TODO(mygo 1.0): .Right(-t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Bottom(-t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Bottom(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Position(style.Absolute), style.Right(-t.Space(1)), style.Bottom(-t.Space(1)), style.Padding(t.Space(0.25), t.Space(1.5)), style.Radius(999), style.Background(style.Palette.
					Warning), style.TextColor(style.Palette.
					Background)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.62)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf(o.Level, h.Level).Style(style.FontSize(t.Rem(0.62)), style.FontWeight(style.Bold), style.NoShrink(true))
				})
			})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(h.Name).Style(style.FontSize(t.Rem(1)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				ui.Row().Children(func() { kit.Chip(h.Class, style.Palette.Accent) })
			})
		})
		HealthBar(h.HP, h.MaxHP, HealthBarOptions{Label: o.HP, Count: o.Points})
		if h.MaxMP > 0 {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5))).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
					glyph("sparkles", 14).Style(style.TextColor(style.Palette.Accent))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.MP).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprintf(o.Points, h.MP, h.MaxMP)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.NoShrink(true))
				})
				// TODO(mygo 1.0): .Height(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				meter(float32(float64(h.MP)/float64(h.MaxMP)), style.Palette.Accent).Style(style.Height(t.Space(3.5)))
			})
		}
		if len(h.Stats) == 0 {
			return
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Box().Style(style.Columns(style.Repeat(3, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2)))
		grid.Children(func() {
			for i, s := range h.Stats {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(s.Name)
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(style.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				cell := ui.Column().Style(style.MinWidth(0), style.Gap(t.Space(0.5)), style.Padding(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.SurfaceHover.Alpha(0.6)))
				kit.Stagger(grid, cell, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(s.Name).Style(style.FontSize(t.Rem(0.65)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprint(s.Value)).Style(style.FontSize(t.Rem(1)), style.FontWeight(style.Bold), style.NoShrink(true))
				})
			}
		})
	})
	return root
}
