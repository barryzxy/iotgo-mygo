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
}

// TableToolbar holds search, filters, columns and density.
func TableToolbar(label string, query *string, d *Density, o TableToolbarOptions) (root, filters, columns ui.Element) {
	c := ui.Current()
	if label == "" || query == nil || d == nil {
		panic("data: TableToolbar needs a label, a query and a density")
	}
	def(&o.Search, "Search")
	def(&o.Filters, "Filters")
	def(&o.Columns, "Columns")
	def(&o.Density, "Row density")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleToolbar).Label(label)
	tool := func(name, glyph string) ui.Element {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Key(name).Label(name).Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border)))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(name)
		})
		b.OnClick(func() {
			sound.Play(sound.Tap)
			kit.Log("TableToolbar", "tool", "name", name)
		})
		return b
	}
	root.Children(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		ui.SearchField(query).Label(o.Search).Style(s.Grow(1)).OnChange(func() {
			root.SetChanged()
			kit.Log("TableToolbar", "searched", "length", len([]rune(*query)))
		})
		filters = tool(o.Filters, "list-filter")
		columns = tool(o.Columns, "columns-3")
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		DensitySwitch(o.Density, d, DensitySwitchOptions{Names: o.Densities}).OnChange(func() {
			root.SetChanged()
		})
	})
	return root, filters, columns
}
