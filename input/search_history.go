package input

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SearchHistoryOptions tune a SearchHistory.
type SearchHistoryOptions struct {
	// Placeholder and Empty are caller copy.
	Placeholder, Empty string
}

// SearchHistory keeps recent searches below its input.
func SearchHistory(query *string, history *[]string, o SearchHistoryOptions) ui.Element {
	c := ui.Current()
	if query == nil || history == nil {
		panic("input: SearchHistory needs query and history")
	}
	if o.Placeholder == "" {
		o.Placeholder = "Search"
	}
	if o.Empty == "" {
		o.Empty = "No recent searches"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pending := ui.Local(root, "pending", func() bool { return false })
	return root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInput(query).Placeholder(o.Placeholder).Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		in.OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEnter || k.Text() == "" {
				return false
			}
			*pending = true
			return true
		})
		if *pending {
			*pending = false
			*history = append([]string{*query}, slices.DeleteFunc(*history, func(s string) bool { return s == *query })...)
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("SearchHistory", "saved", "count", len(*history))
		}
		changed(root, in)
		if len(*history) == 0 {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Empty).Style(style.FontSize(t.Rem(0.85)))
			return
		}
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Gap(t.Space(1))).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, item := range *history {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(row, style.Transform{}, 0).Children(func() {
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					choose := ui.ButtonBase().Label("Use "+item).Style(style.Grow(1), style.Justify(style.Start), style.Padding(t.Space(1), t.Space(2)), style.TextColor(style.Palette.Text))
					choose.Children(func() { ui.Text(item) })
					if kit.Clicked(choose, sound.Select) {
						*query = item
						root.SetChanged()
						kit.Log("SearchHistory", "selected", "index", i)
					}
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					remove := ui.ButtonBase().Label("Remove "+item).Style(style.Padding(t.Space(1)), style.TextColor(style.Palette.TextMuted))
					remove.Children(func() { ui.Icon(icon.Must("x")).Size(theme.IconSizePx, theme.IconSizePx) })
					if kit.Clicked(remove, sound.Delete) {
						*history = append((*history)[:i], (*history)[i+1:]...)
						root.SetChanged()
						kit.Log("SearchHistory", "removed", "count", len(*history))
					}
				})
			}
		})
	})
}
