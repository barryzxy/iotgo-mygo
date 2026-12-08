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
	t := ui.Untrack(c.Theme)
	options := append([]string{o.Skip}, fields...)
	root := frame(label).Dividers(s.Rule{Width: 1, Color: s.Palette.Border})
	return root.Children(func() {
		for i, src := range sources {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad())).Children(func() {
				ui.Text(src).Style(s.Grow(1), s.SingleLine(true))
				arrow := ui.Icon(icon.Must("arrow-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				// The arrow reads the mapping each frame it moves, so a row
				// mapped after the view was made still turns accent.
				arrow.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit((*mapping)[i] != "")) }, ui.Snappy).Get))
				pick := (*mapping)[i]
				if pick == "" {
					pick = o.Skip
				}
				// The arrow follows the mapping as it is written, and the
				// choice reports the pick it made: the pointer it also writes
				// lands a tick after this handler.
				choice.Select(fmt.Sprintf(o.Map, src), choice.SelectOptions[string]{Items: options, Selected: &pick, Changed: func(v string) {
					if v == o.Skip {
						v = ""
					}
					(*mapping)[i] = v
					root.SetChanged()
					n := 0
					for _, m := range *mapping {
						if m != "" {
							n++
						}
					}
					kit.Log("ColumnMapper", "mapped", "index", i, "mapped", n)
				}}).Style(s.Width(t.Space(44)))
			}).Key(src)

		}
	})
}
