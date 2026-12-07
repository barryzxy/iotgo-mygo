package form

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SettingsItem is one row with its own control drawing.
type SettingsItem struct {
	ID, Title, Description string
	Build                  func(c *ui.Context)
	// Toggle 绑一个布尔字段，非 nil 时 SettingsPage 自动画裸开关（choice.SwitchOnly），
	// 无需写 Build；避免开发者误用 choice.Switch 导致标题与控件文字重复。
	Toggle *bool
	// Stacked puts the control under the text across the row's width. A wide
	// control (a path, a text box, a swatch row) squeezed beside a sentence gets
	// clipped by the window's edge, which is what the row looks like when it is
	// left horizontal; narrow rows stay on one line because a button is a note
	// beside the title, not a field.
	Stacked bool
}

// SettingsSection groups items under a heading.
type SettingsSection struct {
	ID, Title string
	Items     []SettingsItem
}

// SettingsCategory is a sidebar entry holding sections.
type SettingsCategory struct {
	ID, Title, Icon string
	Sections        []SettingsSection
}

// SettingsPageOptions tunes a SettingsPage.
type SettingsPageOptions struct {
	// Title heads the whole page.
	Title string
	// SearchLabel names the field for readers.
	SearchLabel string
	// SearchPlaceholder is the field's own copy.
	SearchPlaceholder string
	// ResultsTitle heads matches from every category.
	ResultsTitle string
	// EmptyText shows when nothing matches.
	EmptyText string
}

// SettingsPage is a category rail over searchable rows.
//
// Usage:
//
//	root, panel := form.SettingsPage(c, &a.category, a.categories, form.SettingsPageOptions{Title: "Device"})
//	// The item carries its own control: Toggle for a bare switch, otherwise Build.
//	// A wide control sets Stacked so it drops under the title across the row.
//
// The page already carries its insets and its own scroll. Wrapping it in a padded
// column, or adding a second heading above it, doubles the edge, which is what a
// settings page looks like when it sits right of every other page.
func SettingsPage(category *string, cats []SettingsCategory, o SettingsPageOptions) (root, panel ui.Element) {
	c := ui.Current()
	if len(cats) == 0 || category == nil {
		panic("form: SettingsPage needs categories and a selection")
	}
	for _, cat := range cats {
		if cat.ID == "" || cat.Title == "" {
			panic(fmt.Sprintf("form: SettingsPage category %q needs an id and a title", cat.ID))
		}
		if cat.Icon != "" {
			icon.Must(cat.Icon)
		}
	}
	if *category == "" {
		*category = cats[0].ID
	}
	if _, ok := picked(cats, *category); !ok {
		panic(fmt.Sprintf("form: SettingsPage shows unknown category %q", *category))
	}
	def(&o.SearchLabel, "Search settings")
	def(&o.ResultsTitle, "Results")
	def(&o.EmptyText, "No settings match that search.")
	t := c.Theme()
	// The rail is its own material, and a one DIP divider keeps it apart: without
	// either the two read as one page, and the category list looks like content
	// that wandered to the left edge.
	root = ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	query := ui.Local(root, "query", func() string { return "" })
	root.Children(func() {
		// TODO(mygo 1.0): .Width(t.Space(54)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0.035)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(t.Space(54)), s.Height(s.Fill), s.NoShrink(true), s.Gap(t.Space(3)), s.Background(s.Palette.
			Text.Alpha(0.035)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			if o.Title != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)))
			}
			field := input.SearchField(query, input.SearchFieldOptions{Placeholder: o.SearchPlaceholder})
			field.Label(o.SearchLabel)
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			field.OnChange(func() {
				root.SetChanged()
			})
			// The list scrolls on its own: eight categories already stand taller than
			// a short window, and a page that grows past its frame hides the rest.
			layout.ScrollArea(layout.ScrollAreaOptions{}, func() {
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Key("settings-categories").Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).
					FocusGroup(ui.Vertical).Children(func() {
					for _, cat := range cats {
						catButton(root, cat, category)
					}
				})
			}).Style(s.Grow(1), s.MinHeight(0))
		})
		ui.Box().Style(s.Width(1), s.Height(s.Fill), s.NoShrink(true), s.Background(s.Palette.Border))
		panel = ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill))
		panel.Children(func() {
			layout.ScrollArea(layout.ScrollAreaOptions{}, func() {
				// Keyed on the category so the offset starts over when the reader
				// turns to another page instead of carrying a scroll from a longer one.
				// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Key(*category).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.InsetSection.Pad()), s.Gap(t.Space(5))).Children(func() {
					if *query != "" {
						matches(cats, *query, o)
						return
					}
					// The panel heads itself with the picked category: the rail says
					// where the reader is, and the page repeats it where the eye landed.
					for _, cat := range cats {
						if cat.ID != *category {
							continue
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(1.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(cat.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)))
						for _, sec := range cat.Sections {
							section(sec.Title, sec.Items)
						}
					}
				})
			}).Style(s.Grow(1), s.MinHeight(0))
		})
	})
	return root, panel
}

// matches lists hits per category or an empty state.
func matches(cats []SettingsCategory, q string, o SettingsPageOptions) {
	found := 0
	for _, cat := range cats {
		hits := matching(cat, q)
		if len(hits) == 0 {
			continue
		}
		if found == 0 {
			ui.Text(o.ResultsTitle).Style(s.FontWeight(600))
		}
		found += len(hits)
		section(cat.Title, hits)
	}
	if found == 0 {
		feedback.EmptyState("search-x", o.EmptyText, "", "")
	}
}

// matching returns items whose copy holds needle, lowered.
func matching(cat SettingsCategory, q string) []SettingsItem {
	needle := strings.ToLower(q)
	var hits []SettingsItem
	for _, sec := range cat.Sections {
		for _, it := range sec.Items {
			if strings.Contains(strings.ToLower(it.Title+" "+it.Description), needle) {
				hits = append(hits, it)
			}
		}
	}
	return hits
}

// section draws titled rows reusing the setting row layout.
func section(title string, items []SettingsItem) {
	body := func() {
		for _, it := range items {
			itemRow(it)
		}
	}
	if title == "" {
		body()
		return
	}
	layout.Section(title, body)
}

// itemRow draws an item through the shared setting row.
func itemRow(it SettingsItem) {
	if it.Toggle != nil {
		// 快捷开关：标题已由 settingRow 左侧显示，控件只画裸轨道。
		settingRow(Setting{Title: it.Title, Description: it.Description, Stacked: it.Stacked,
			Control: func() ui.Element {
				return choice.SwitchOnly(it.Title, it.Toggle)
			}})
		return
	}
	build := it.Build
	if build == nil {
		build = func() {}
	}
	settingRow(Setting{Title: it.Title, Description: it.Description, Stacked: it.Stacked,
		Control: func() ui.Element { return ui.Box().Children(func() { build() }) }})
}

// catButton is one sidebar entry switching the shown category.
func catButton(root ui.Element, cat SettingsCategory, category *string) {
	c := ui.Current()
	t := c.Theme()
	on := cat.ID == *category
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Key(cat.ID).Label(cat.Title).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius)).Checked(on))
	bg, fg := s.Palette.Surface.Alpha(0), s.Palette.Text
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case on:
		bg, fg = s.Palette.Accent.Alpha(0.12), s.Palette.Accent
	case b.Hovered():
		bg = s.Palette.SurfaceHover
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(fg)).Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			if cat.Icon != "" {
				ui.Icon(icon.Must(cat.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			}
			ui.Text(cat.Title).Style(s.Grow(1), s.SingleLine(true))
		})
	})
	kit.Click(b, sound.Select, func() {
		if !on {
			*category = cat.ID
			root.SetChanged()
			kit.Log("SettingsPage", "category", cat.ID)
		}
	})
}

// picked returns the category bound to id.
func picked(cats []SettingsCategory, id string) (SettingsCategory, bool) {
	for _, cat := range cats {
		if cat.ID == id {
			return cat, true
		}
	}
	return SettingsCategory{}, false
}
