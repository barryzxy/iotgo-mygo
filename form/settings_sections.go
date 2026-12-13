package form

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SettingsSections draws one category's sections on their own: the rows and the
// gap between them, without the rail, the category heading, the insets or the
// scroll. A host that keeps its navigation somewhere else - an app whose left
// rail is its own page list rather than a settings window's category list - can
// drop these rows into a page of its own and still get the library's setting-row
// layout, which is the whole point of keeping the rows here instead of in the
// page.
//
// The returned column takes the width it is given and nothing else: the caller
// owns the insets (one of theme.Inset*), the scroll and the heading. Passing a
// category whose rows hold stateful controls means the caller must also keep
// this call under a stable parent, since the column is keyed on the category id.
func SettingsSections(cat SettingsCategory) ui.Element {
	t := ui.Untrack(ui.Current().Theme)
	col := ui.Column().Key("settings-"+cat.ID).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(5)))
	col.Children(func() {
		for _, sec := range cat.Sections {
			section(sec.Title, sec.Items)
		}
	})
	return col
}
