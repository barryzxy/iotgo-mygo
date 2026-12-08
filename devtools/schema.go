package devtools

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Column is one table column; Default and Ref are optional.
type Column struct {
	Name, Type, Default, Ref string
	Nullable, Primary        bool
}

// SchemaOptions word the card; Count takes the column count.
type SchemaOptions struct{ Count, Null, Default string }

// Schema shows a table's columns and types.
func Schema(table string, columns []Column, o SchemaOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(table) == "" || len(columns) == 0 {
		panic(fmt.Sprintf("devtools: Schema %q needs a table name and columns", table))
	}
	names := make([]string, len(columns))
	for i, col := range columns {
		if strings.TrimSpace(col.Type) == "" {
			panic(fmt.Sprintf("devtools: Schema %q column %q needs a type", table, col.Name))
		}
		names[i] = col.Name
	}
	unique("Schema", names)
	def(&o.Count, "%d columns")
	def(&o.Null, "NULL")
	def(&o.Default, "default %s")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("table-2", table, func() { kit.Chip(fmt.Sprintf(o.Count, len(columns)), s.Palette.Accent) })
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, col := range columns {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(col.Name)
				rowHot := kit.
					Hover(row)

				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					ui.Box().Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true)).Children(func() {
						switch {
						case col.Primary:
							glyph("key-round", 16).Style(s.TextColor(s.Palette.Warning))
						case col.Ref != "":
							glyph("link", 16).Style(s.TextColor(s.Palette.Accent))
						}
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(col.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						if col.Ref != "" || col.Default != "" {
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
								if col.Ref != "" {
									glyph("arrow-right", 12).Style(s.TextColor(s.Palette.Accent))
									ui.Text(col.Ref).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.Accent), s.MinWidth(0), s.SingleLine(true))
								}
								if col.Default != "" {
									kit.Muted(fmt.Sprintf(o.Default, col.Default)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.MinWidth(0), s.SingleLine(true))
								}
							})
						}
					})
					if col.Nullable {
						ui.Box().Style(s.Padding(t.Space(0.25), t.Space(1.25)), s.Radius(t.Radius*0.6), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true)).Children(func() {
							kit.Muted(o.Null).Style(s.Font("monospace"), s.FontSize(t.Rem(0.62)), s.NoShrink(true))
						})
					}
					ui.Box().Style(s.Padding(t.Space(0.5), t.Space(1.5)), s.Radius(t.Radius*0.6), s.Background(s.Palette.Accent.Alpha(0.1)), s.TextColor(s.Palette.Accent), s.NoShrink(true)).Children(func() {
						ui.Text(col.Type).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
					})
				})
			}
		})
	})
	return root
}
