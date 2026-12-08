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

			mapped := (*mapping)[i] != ""
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad())).Children(func() {
				ui.Text(src).Style(s.Grow(1), s.SingleLine(true))
				arrow := ui.Icon(icon.Must("arrow-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				arrow.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(mapped)) }, ui.Snappy).Get))
				pick := (*mapping)[i]
				if pick == "" {
					pick = o.Skip
				}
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
			}).Key(src)

		}
	})
}
