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
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("gauge", o.Title, func() {
			if over > 0 {
				kit.Chip(fmt.Sprintf(o.Over, over), s.Palette.Danger)
			} else {
				kit.Chip(o.Balanced, s.Palette.Success)
			}
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3)))
		list.Children(func() {
			for i, person := range people {
				ink := s.Palette.Accent
				switch {
				case person.Load > 1:
					ink = s.Palette.Danger
				case person.Load >= 0.85:
					ink = s.Palette.Warning
				}
				// 每行以人名当身份：1.0 的 Key 挂在元素构造上，写在 Style 链尾。
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Key(person.Name)
				kit.Stagger(list, row, i).Children(func() {
					display.Avatar(person.Name, nil).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.FontSize(t.Rem(0.65)))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Text(person.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
							kit.Muted(person.Role).Style(s.FontSize(t.Rem(0.7)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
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
