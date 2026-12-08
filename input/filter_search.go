package input

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilterSearchOptions tune a FilterSearch.
type FilterSearchOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// FilterSearch has a search field with toggleable filter chips.
func FilterSearch(query *string, filters []string, selected *[]string, o FilterSearchOptions) ui.Element {
	c := ui.Current()
	if query == nil || selected == nil || len(filters) == 0 {
		panic("input: FilterSearch needs query, filters and selection")
	}
	if o.Placeholder == "" {
		o.Placeholder = "Search"
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
	return root.Children(func() {
		sig_query := ptrString(query)
		in := ui.TextInput(sig_query).Placeholder(o.Placeholder).Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		wireChanged(root, in, nil)
		ui.Row().Style(style.Wrap(true), style.Gap(t.Space(2))).Children(func() {
			for i, filter := range filters {
				on := slices.Contains(*selected, filter)
				chip := ui.ButtonBase().Key(i).Label(filter).Style(style.Gap(t.Space(1)), style.Padding(t.Space(1), t.Space(2)), style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true, Size: true})).Checked(on)
				bg, fg := style.Palette.Surface, style.Palette.Text
				if on {
					bg, fg = style.Palette.Accent.Alpha(0.14), style.Palette.Accent
				}
				chip.Style(style.Background(ui.AnimateColorTo(func() style.Color { return bg }, ui.Snappy).Get)).Style(style.TextColor(fg)).Children(func() {
					if on {
						ui.Icon(icon.Must("check")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
					}
					ui.Text(filter)
				})
				kit.Click(chip, sound.Toggle, func() {
					if on {
						*selected = slices.DeleteFunc(*selected, func(s string) bool { return s == filter })
					} else {
						*selected = append(*selected, filter)
					}
					root.SetChanged()
					kit.Log("FilterSearch", "toggled", "count", len(*selected))
				})
			}
		})
	})
}
