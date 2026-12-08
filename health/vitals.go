package health

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Range is where a vital reading sits.
type Range int

const (
	InRange Range = iota
	High
	Low
)

// Vital is one reading; Value is shown as given.
type Vital struct {
	Name, Value, Unit, Icon string
	Range                   Range
}

// VitalsOptions word the grid; Ranges are normal, high and low.
type VitalsOptions struct {
	Title  string
	Ranges [3]string
}

// Vitals lays readings out as tiles marked by range.
func Vitals(vitals []Vital, o VitalsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Vitals")
	if len(vitals) == 0 {
		panic(fmt.Sprintf("health: Vitals %q needs readings", o.Title))
	}
	names := make([]string, len(vitals))
	for i, v := range vitals {
		if strings.TrimSpace(v.Value) == "" || v.Icon == "" || v.Range < InRange || v.Range > Low {
			panic(fmt.Sprintf("health: Vitals reading %q needs a value, an icon and a range", v.Name))
		}
		names[i] = v.Name
	}
	unique("Vitals", names)
	for i, r := range [...]string{"Normal", "High", "Low"} {
		def(&o.Ranges[i], r)
	}
	t := ui.Untrack(c.Theme)
	inks := [3]s.Color{s.Palette.Success, s.Palette.Danger, s.Palette.Warning}
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("activity", o.Title, nil)
		grid := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)))
		grid.Children(func() {
			for i, v := range vitals {
				ink := inks[v.Range]
				cell := ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(1.5)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(ink.Alpha(0.04)))
				kit.Stagger(grid, cell, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						glyph(v.Icon, 16).Style(s.TextColor(ink))
						kit.Muted(v.Name).Style(s.FontSize(t.Rem(0.7)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
						kit.Numeric(v.Value).Style(s.FontSize(t.Rem(1.2)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
						kit.Muted(v.Unit).Style(s.FontSize(t.Rem(0.66)), s.NoShrink(true), s.MaxWidth(t.Space(14)), s.SingleLine(true))
					})
					ui.Row().Children(func() { kit.Chip(o.Ranges[v.Range], ink) })
				})
			}
		})
	})
	return root
}
