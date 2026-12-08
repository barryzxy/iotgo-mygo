package data

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TableToolbarOptions tune a TableToolbar.
type TableToolbarOptions struct {
	Search, Filters, Columns, Density string
	// Densities label compact, default and roomy.
	Densities [3]string
	// OnFilters and OnColumns report the user opening the two menus, which
	// the toolbar itself has no panel for. 1.0's click handler is the
	// caller's, so the toolbar tells the host rather than handing back a
	// button that would take the host's handler over its own cue.
	OnFilters, OnColumns func()
}

// TableToolbar holds search, filters, columns and density.
func TableToolbar(label string, query *string, d *Density, o TableToolbarOptions) ui.Element {
	c := ui.Current()
	if label == "" || query == nil || d == nil {
		panic("data: TableToolbar needs a label, a query and a density")
	}
	def(&o.Search, "Search")
	def(&o.Filters, "Filters")
	def(&o.Columns, "Columns")
	def(&o.Density, "Row density")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleToolbar).Label(label)
	tool := func(name, glyph string, on func()) ui.Element {
		b := kit.Press(ui.ButtonBase().Key(name).Label(name).Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border)))
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(name)
		})
		b.OnClick(func() {
			sound.Play(sound.Tap)
			kit.Log("TableToolbar", "tool", "name", name)
			if on != nil {
				on()
			}
		})
		return b
	}
	root.Children(func() {
		// The field writes a signal in 1.0, so the query it stands for is
		// bridged both ways: typing lands in the host's field and a query the
		// app sets reaches the field.
		ui.SearchField(host(query)).Label(o.Search).Style(s.Grow(1)).OnChange(func() {
			root.SetChanged()
			kit.Log("TableToolbar", "searched", "length", len([]rune(*query)))
		})
		tool(o.Filters, "list-filter", o.OnFilters)
		tool(o.Columns, "columns-3", o.OnColumns)
		DensitySwitch(o.Density, d, DensitySwitchOptions{Names: o.Densities}).OnChange(func() {
			root.SetChanged()
		})
	})
	return root
}
