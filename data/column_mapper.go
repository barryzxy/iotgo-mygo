package data

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColumnMapperOptions tune a ColumnMapper.
type ColumnMapperOptions struct {
	// Skip names leaving a column unmapped.
	Skip string
	// Map names a column's menu; it takes the column.
	Map string
}

// ColumnMapper maps source columns to fields; "" skips one.
func ColumnMapper(label string, sources, fields []string, mapping *[]string, o ColumnMapperOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(sources) == 0 || len(fields) == 0 || mapping == nil || len(*mapping) != len(sources) {
		panic(fmt.Sprintf("data: ColumnMapper %q needs sources, fields and a mapping per source", label))
	}
	unique("ColumnMapper", label, sources)
	unique("ColumnMapper", label, fields)
	def(&o.Skip, "Skip")
	def(&o.Map, "Map %s")
	if slices.Contains(fields, o.Skip) {
		panic(fmt.Sprintf("data: ColumnMapper %q fields cannot include %q", label, o.Skip))
	}
	for _, m := range *mapping {
		if m != "" && !slices.Contains(fields, m) {
			panic(fmt.Sprintf("data: ColumnMapper %q maps to %q, not a field", label, m))
		}
	}
	t := c.Theme()
	options := append([]string{o.Skip}, fields...)
	root := frame(label).Dividers(s.Rule{Width: 1, Color: s.Palette.Border})
	return root.Children(func() {
		for i, src := range sources {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(src)
			mapped := (*mapping)[i] != ""
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad())).Children(func() {
				ui.Text(src).Style(s.Grow(1), s.SingleLine(true))
				arrow := ui.Icon(icon.Must("arrow-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				arrow.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(mapped)) }, ui.Snappy).Get))
				pick := (*mapping)[i]
				if pick == "" {
					pick = o.Skip
				}
				// TODO(mygo 1.0): .Width(t.Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				choice.Dropdown(fmt.Sprintf(o.Map, src), options, &pick).Style(s.Width(t.Space(44))).OnChange(func() {
					(*mapping)[i] = pick
					if pick == o.Skip {
						(*mapping)[i] = ""
					}
					root.SetChanged()
					n := 0
					for _, m := range *mapping {
						if m != "" {
							n++
						}
					}
					kit.Log("ColumnMapper", "mapped", "index", i, "mapped", n)
				})
			})
		}
	})
}
