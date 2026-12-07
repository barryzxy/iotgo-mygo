package health

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dish is a logged meal with its nutrients in grams.
type Dish struct {
	Name, Kind, At      string
	Calories            int
	Protein, Carbs, Fat int
	Items               []string
	Photo               ui.ImageSource
}

// MealOptions word the card; Names are protein, carbs and fat.
type MealOptions struct {
	Kcal, Grams string
	Names       [3]string
}

// Meal shows a meal with its photo, energy and nutrients.
func Meal(d Dish, o MealOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(d.Name) == "" || d.Calories < 0 || d.Calories > 1e5 || d.Protein < 0 || d.Carbs < 0 || d.Fat < 0 ||
		d.Protein > 1e4 || d.Carbs > 1e4 || d.Fat > 1e4 {
		panic(fmt.Sprintf("health: Meal %q needs a name and nutrients of 0 or more", d.Name))
	}
	def(&o.Kcal, "%s kcal")
	def(&o.Grams, "%dg")
	for i, n := range [...]string{"Protein", "Carbs", "Fat"} {
		def(&o.Names[i], n)
	}
	t := c.Theme()
	num := numbers()
	inks := [3]s.Color{s.Palette.Accent, s.Palette.Warning, t.Danger.Mix(t.Warning, 0.4)}
	grams := [3]int{d.Protein, d.Carbs, d.Fat}
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Warning.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		band := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(30)), s.Overflow(s.Clip), s.Background(s.Palette.Warning.Alpha(0.14)))
		band.Children(func() {
			if d.Photo != nil {
				// ui.Image 收 *Bitmap/*SVG/纹理，或「给出 ImageSource 的函数/信号」：
				// Dish.Photo 是接口字段，只能包成取值函数传进去。
				ui.Image(func() ui.ImageSource { return d.Photo }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			} else {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.Warning)).Children(func() { glyph("utensils", 36) })
			}
			if d.Kind != "" {
				// TODO(mygo 1.0): .Left(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Top(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Position(s.Absolute), s.Left(t.Space(3)), s.Top(t.Space(3))).Children(func() { kit.Chip(d.Kind, s.Palette.Warning) })
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3.5))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(d.Name).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill))
					if d.At != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(d.At).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					}
				})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.NoShrink(true), s.TextColor(s.Palette.Danger)).Children(func() {
					glyph("flame", 14)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprintf(o.Kcal, num(d.Calories))).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chips := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
			chips.Children(func() {
				for i, g := range grams {
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(inks[i].Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					cell := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(inks[i].Alpha(0.1)))
					kit.Stagger(chips, cell, i).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(inks[i]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(fmt.Sprintf(o.Grams, g)).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.TextColor(inks[i]), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(o.Names[i]).Style(s.FontSize(t.Rem(0.66)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					})
				}
			})
			for _, it := range d.Items {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(t.Space(1.25)), s.Height(t.Space(1.25))).Style(s.NoShrink(true), s.Radius(999), s.Background(s.Palette.TextMuted))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(it).Style(s.FontSize(t.Rem(0.78)), s.Grow(1), s.MinWidth(0))
				})
			}
		})
	})
	return root
}
