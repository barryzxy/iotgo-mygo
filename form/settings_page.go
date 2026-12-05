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
	"github.com/egoist/mygo/ui"
)

// SettingsItem is one row with its own control drawing.
type SettingsItem struct {
	ID, Title, Description string
	Build                  func(c *ui.Context)
	// Toggle 绑一个布尔字段，非 nil 时 SettingsPage 自动画裸开关（choice.SwitchOnly），
	// 无需写 Build；避免开发者误用 choice.Toggle 导致标题与控件文字重复。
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
func SettingsPage(c *ui.Context, category *string, cats []SettingsCategory, o SettingsPageOptions) (root, panel ui.Element) {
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
	root = ui.Row(c).Fill().MinWidth(0)
	query := ui.Local(root, "query", func() string { return "" })
	root.Children(func() {
		ui.Column(c).Width(t.Space(54)).FillHeight().Shrink(0).Gap(t.Space(3)).
			Background(t.Text.Alpha(0.035)).Padding(theme.InsetCard.Pad(c)).Children(func() {
			if o.Title != "" {
				ui.Text(c, o.Title).Bold().FontSize(t.Rem(1.15))
			}
			field := input.SearchInput(c, query, input.SearchInputOptions{Placeholder: o.SearchPlaceholder})
			field.Label(o.SearchLabel)
			if field.Changed() {
				root.SetChanged()
			}
			// The list scrolls on its own: eight categories already stand taller than
			// a short window, and a page that grows past its frame hides the rest.
			layout.ScrollArea(c, layout.ScrollAreaOptions{}, func() {
				ui.Column(c.Key("settings-categories")).FillWidth().Gap(t.Space(0.5)).
					FocusGroup(ui.Vertical).Children(func() {
					for _, cat := range cats {
						catButton(c, root, cat, category)
					}
				})
			}).Grow(1).MinHeight(0)
		})
		ui.Box(c).Width(1).FillHeight().Shrink(0).Background(t.Border)
		panel = ui.Column(c).Grow(1).MinWidth(0).FillHeight()
		panel.Children(func() {
			layout.ScrollArea(c, layout.ScrollAreaOptions{}, func() {
				// Keyed on the category so the offset starts over when the reader
				// turns to another page instead of carrying a scroll from a longer one.
				ui.Column(c.Key(*category)).FillWidth().MinWidth(0).
					Padding(theme.InsetSection.Pad(c)).Gap(t.Space(5)).Children(func() {
					if *query != "" {
						matches(c, cats, *query, o)
						return
					}
					// The panel heads itself with the picked category: the rail says
					// where the reader is, and the page repeats it where the eye landed.
					for _, cat := range cats {
						if cat.ID != *category {
							continue
						}
						ui.Text(c, cat.Title).Bold().FontSize(t.Rem(1.15))
						for _, sec := range cat.Sections {
							section(c, sec.Title, sec.Items)
						}
					}
				})
			}).Grow(1).MinHeight(0)
		})
	})
	return root, panel
}

// matches lists hits per category or an empty state.
func matches(c *ui.Context, cats []SettingsCategory, q string, o SettingsPageOptions) {
	found := 0
	for _, cat := range cats {
		hits := matching(cat, q)
		if len(hits) == 0 {
			continue
		}
		if found == 0 {
			ui.Text(c, o.ResultsTitle).FontWeight(600)
		}
		found += len(hits)
		section(c, cat.Title, hits)
	}
	if found == 0 {
		feedback.EmptyState(c, "search-x", o.EmptyText, "", "")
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
func section(c *ui.Context, title string, items []SettingsItem) {
	body := func() {
		for _, it := range items {
			itemRow(c, it)
		}
	}
	if title == "" {
		body()
		return
	}
	layout.Section(c, title, body)
}

// itemRow draws an item through the shared setting row.
func itemRow(c *ui.Context, it SettingsItem) {
	if it.Toggle != nil {
		// 快捷开关：标题已由 settingRow 左侧显示，控件只画裸轨道。
		settingRow(c, Setting{Title: it.Title, Description: it.Description, Stacked: it.Stacked,
			Control: func(cc *ui.Context) ui.Element {
				return choice.SwitchOnly(cc, it.Title, it.Toggle)
			}})
		return
	}
	build := it.Build
	if build == nil {
		build = func(c *ui.Context) {}
	}
	settingRow(c, Setting{Title: it.Title, Description: it.Description, Stacked: it.Stacked,
		Control: func(cc *ui.Context) ui.Element { return ui.Box(cc).Children(func() { build(cc) }) }})
}

// catButton is one sidebar entry switching the shown category.
func catButton(c *ui.Context, root ui.Element, cat SettingsCategory, category *string) {
	t := c.Theme()
	on := cat.ID == *category
	b := kit.Press(ui.ButtonBase(c.Key(cat.ID)).Label(cat.Title).FillWidth().Padding(t.Space(2), t.Space(2.5)).Radius(t.Radius).Checked(on))
	bg, fg := t.Surface.Alpha(0), t.Text
	switch {
	case on:
		bg, fg = t.Accent.Alpha(0.12), t.Accent
	case b.Hovered():
		bg = t.SurfaceHover
	}
	b.Background(b.AnimateColor("bg", bg, ui.Snappy)).TextColor(fg).Children(func() {
		ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
			if cat.Icon != "" {
				ui.Icon(c, icon.Must(cat.Icon)).Size(theme.IconSizePx, theme.IconSizePx)
			}
			ui.Text(c, cat.Title).Grow(1).SingleLine()
		})
	})
	if kit.Clicked(b, sound.Select) && !on {
		*category = cat.ID
		root.SetChanged()
		kit.Log("SettingsPage", "category", cat.ID)
	}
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
