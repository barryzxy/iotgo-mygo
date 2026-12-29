package form

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/icon"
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
	Build                  func()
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
//	root, panel := form.SettingsPage(&a.category, a.categories, form.SettingsPageOptions{Title: "Device"})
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
	t := ui.Untrack(c.Theme)
	// The rail is its own material, and a one DIP divider keeps it apart: without
	// either the two read as one page, and the category list looks like content
	// that wandered to the left edge.
	root = ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0))
	// The pick and the query are what the rail and the panel read, so both
	// are signals: the page is made once, and DynamicOn makes what they decide.
	keep := keepSettings(category)
	pick := ptrValue(category, "string")
	// 搜索框每趟新建一根信号、把上一趟敲的字带上当初值：切一次语言会把整页重装，不该
	// 把人从自己刚搜出来的那几行里踢出去。
	query := keep.querySignal()
	root.Children(func() {
		ui.Column().Style(s.Width(t.Space(54)), s.Height(s.Fill), s.NoShrink(true), s.Gap(t.Space(3)), s.Background(s.Palette.
			Text.Alpha(0.035)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			if o.Title != "" {
				ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)))
			}
			ui.SearchField(query).Placeholder(o.SearchPlaceholder).Label(o.SearchLabel)
			// The list scrolls on its own: eight categories already stand taller than
			// a short window, and a page that grows past its frame hides the rest.
			// 这一栏只有一个滚动件，所以直接把记着的那份偏移递进去。
			layout.ScrollArea(layout.ScrollAreaOptions{State: keep.pane(railPane)}, func() {
				ui.DynamicOn(pick.Get, func(id string) {
					ui.Column().Key("settings-categories").Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).
						FocusGroup(ui.Vertical).Children(func() {
						for _, cat := range cats {
							catButton(cat, cat.ID == id, func() { pick.Set(cat.ID) })
						}
					})
				})
			}).Style(s.Grow(1), s.MinHeight(0))
		})
		ui.Box().Style(s.Width(1), s.Height(s.Fill), s.NoShrink(true), s.Background(s.Palette.Border))
		panel = ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill))
		panel.Children(func() {
			// 滚动区挪到区间里面：一份 ScrollState 只钉得住一个滚动件，而这一栏要随
			// 分类换档——每个分类记自己那一档，切走再切回来仍停在原来那行，切到一个
			// 没看过的分类就从顶上开始。原来那句靠 .Key(k.category) 重置偏移的说法
			// 是错的：Key 只管无障碍命名，重装配后是全新的一批节点，偏移本来就跟着没了。
			ui.DynamicOn(func() pageKey { return pageKey{pick.Get(), query.Get()} }, func(k pageKey) {
				layout.ScrollArea(layout.ScrollAreaOptions{State: keep.pane(k.pane())}, func() {
					ui.Column().Key(k.category).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.InsetSection.Pad()), s.Gap(t.Space(5))).Children(func() {
						if k.query != "" {
							matches(cats, k.query, o)
							return
						}
						// The panel heads itself with the picked category: the rail says
						// where the reader is, and the page repeats it where the eye landed.
						for _, cat := range cats {
							if cat.ID != k.category {
								continue
							}
							ui.Text(cat.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)))
							SettingsSections(cat)
						}
					})
				}).Style(s.Grow(1), s.MinHeight(0))
			})
		})
	})
	return root, panel
}

// pageKey is what the panel shows: a category, or hits for a query.
type pageKey struct{ category, query string }

// pane names the scroll slot this page shows: 结果列表自成一档，这样搜出来的长列
// 不会把分类页看到的那一行一起拖走，反过来也一样。
func (k pageKey) pane() string {
	if k.query != "" {
		return searchPane
	}
	return k.category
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
func catButton(cat SettingsCategory, on bool, choose func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Key(cat.ID).Label(cat.Title).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius)).Checked(on))
	bHot := kit.Hover(b)
	ink := s.Palette.Text
	if on {
		ink = s.Palette.Accent
	}
	// The fill reads the pointer, so the lit entry follows the pointer as it
	// crosses it and shows the pick it stands for. The pointer is read before
	// the branch: a watch whose first run reads no signal never runs again,
	// and an entry that was lit when it was made would keep its tint.
	bg := func() s.Color {
		hot := bHot.Get()
		switch {
		case on:
			return theme.AccentSoft()
		case hot:
			return s.Palette.SurfaceHover
		}
		return s.Palette.Surface.Alpha(0)
	}
	b.Style(s.Background(ui.AnimateColorTo(bg, ui.Snappy).Get)).Style(s.TextColor(ink)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			if cat.Icon != "" {
				ui.Icon(icon.Must(cat.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			}
			ui.Text(cat.Title).Style(s.Grow(1), s.SingleLine(true))
		})
	})
	kit.Click(b, sound.Select, func() {
		if on {
			return
		}
		choose()
		kit.Log("SettingsPage", "category", cat.ID)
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
