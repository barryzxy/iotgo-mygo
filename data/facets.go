package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/motion"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FacetOption is an option and its count.
type FacetOption struct {
	Label string
	Count int
}

// Facet is a titled group of options.
type Facet struct {
	Title   string
	Options []FacetOption
}

// Facets checks options; chosen holds "title/label".
func Facets(label string, facets []Facet, chosen *ui.Selection[string]) ui.Element {
	c := ui.Current()
	if label == "" || len(facets) == 0 || chosen == nil {
		panic(fmt.Sprintf("data: Facets %q needs facets and a choice", label))
	}
	var titles []string
	for _, f := range facets {
		titles = append(titles, f.Title)
		var names []string
		for _, op := range f.Options {
			if op.Count < 0 {
				panic(fmt.Sprintf("data: Facets %q counts must not be negative", label))
			}
			names = append(names, op.Label)
		}
		named("Facets", label, names)
	}
	named("Facets", label, titles)
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		for _, f := range facets {
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Children(func() {
				kit.Muted(f.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.75)))
				for _, op := range f.Options {
					key := f.Title + "/" + op.Label
					on := chosen.Has(key)
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						checkbox(op.Label, &on, false).OnChange(func() {
							toggle(chosen, key)
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("Facets", "toggled", "on", on)
						})
						ui.Text(op.Label).Style(s.Grow(1), s.SingleLine(true))
						motion.RollingDigits(int64(op.Count)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
					}).Key(op.Label)
				}
			}).Key(f.Title)
		}
	})
	return root
}
