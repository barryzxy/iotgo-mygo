package health

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Macro is grams eaten of a nutrient against a goal.
type Macro struct{ Grams, Goal int }

// MacrosOptions word the card; Names are protein, carbs and fat.
type MacrosOptions struct {
	Title, Of, Share string
	Names            [3]string
}

// Macros shows protein, carbs and fat with an energy split.
func Macros(macros [3]Macro, o MacrosOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Macros")
	energy := 0.0
	kcal := [3]float64{4, 4, 9}
	for i, m := range macros {
		if m.Grams < 0 || m.Goal < 1 || m.Grams > 1e5 || m.Goal > 1e5 {
			panic(fmt.Sprintf("health: Macros %q macro %d needs grams of 0 to 100,000 and a goal", o.Title, i))
		}
		energy += float64(m.Grams) * kcal[i]
	}
	def(&o.Of, "%dg of %dg")
	def(&o.Share, "%d%%")
	for i, n := range [...]string{"Protein", "Carbs", "Fat"} {
		def(&o.Names[i], n)
	}
	t := ui.Untrack(c.Theme)
	inks := [3]s.Color{s.Palette.Accent, s.Palette.Warning, t.Danger.Mix(t.Warning, 0.4)}
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Text(o.Title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		split := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(3)), s.Gap(t.Space(0.5)))
		split.Children(func() {
			for i, m := range macros {
				if energy == 0 || m.Grams == 0 {
					continue
				}
				share := float64(m.Grams) * kcal[i] / energy
				seg := ui.Box().Style(s.Grow(float32(share)), s.Basis(0), s.Height(s.Fill), s.Radius(999), s.Background(inks[i])).Key(i)
				kit.Arrive(seg, s.Transform{}, 0)
			}
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)))
		list.Children(func() {
			for i, m := range macros {
				pct := 0
				if energy > 0 {
					pct = int(math.Round(float64(m.Grams) * kcal[i] / energy * 100))
				}
				col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
				kit.Stagger(list, col, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(inks[i]))
						ui.Text(o.Names[i]).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						kit.Muted(fmt.Sprintf(o.Share, pct)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
						kit.Numeric(fmt.Sprintf(o.Of, m.Grams, m.Goal)).Style(s.FontSize(t.Rem(0.76)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
					over := m.Grams > m.Goal
					ink := inks[i]
					if over {
						ink = s.Palette.Danger
					}
					meter(float32(min(1, float64(m.Grams)/float64(m.Goal))), ink)
				})
			}
		})
	})
	return root
}
