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

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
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
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		for _, f := range facets {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(f.Title)
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(f.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.75)))
				for _, op := range f.Options {
					key := f.Title + "/" + op.Label
					on := chosen.Has(key)
					c.Key(op.Label)
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
						if checkbox(op.Label, &on, false).Changed() {
							toggle(chosen, key)
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("Facets", "toggled", "on", on)
						}
						ui.Text(op.Label).Style(s.Grow(1), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						motion.RollingDigits(int64(op.Count)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
					})
				}
			})
		}
	})
	return root
}
