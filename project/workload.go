package project

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WorkloadPerson is a load; 1 is full capacity.
type WorkloadPerson struct {
	Name, Role string
	Load       float64
}

// WorkloadOptions word the card.
type WorkloadOptions struct{ Title, Over, Balanced string }

// Workload shows people with load bars.
func Workload(people []WorkloadPerson, o WorkloadOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Workload")
	def(&o.Over, "%d over capacity")
	def(&o.Balanced, "Balanced")
	if len(people) == 0 {
		panic(fmt.Sprintf("project: Workload %q needs people", o.Title))
	}
	names := make([]string, len(people))
	over := 0
	for i, person := range people {
		if person.Load < 0 || person.Load > 2 || !finite(person.Load) {
			panic(fmt.Sprintf("project: Workload %q has load %v for %q", o.Title, person.Load, person.Name))
		}
		names[i] = person.Name
		if person.Load > 1 {
			over++
		}
	}
	unique("Workload", names)
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("gauge", o.Title, func() {
			if over > 0 {
				kit.Chip(fmt.Sprintf(o.Over, over), s.Palette.Danger)
			} else {
				kit.Chip(o.Balanced, s.Palette.Success)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3)))
		list.Children(func() {
			for i, person := range people {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(person.Name)
				ink := s.Palette.Accent
				switch {
				case person.Load > 1:
					ink = s.Palette.Danger
				case person.Load >= 0.85:
					ink = s.Palette.Warning
				}
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					display.Avatar(person.Name, nil).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.FontSize(t.Rem(0.65)))
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(person.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(person.Role).Style(s.FontSize(t.Rem(0.7)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .TextColor(row.AnimateColor("ink", ink, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Numeric(fmt.Sprintf("%.0f%%", math.Round(person.Load*100))).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get), s.NoShrink(true))
						})
						progress(min(1, person.Load), ink)
					})
				})
			}
		})
	})
	return root
}
