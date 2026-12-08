package input

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/theme"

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
//
// The query is a signal, which the field both reads and
// writes; the history is a plain slice, which no signal can hold,
// so the list below the input is redrawn whenever a search is
// saved or removed.
//
// Usage:
//
//	query, history := ui.NewSignal(""), []string{}
//	input.SearchHistory(query, &history, input.SearchHistoryOptions{})
func SearchHistory(query *ui.Signal[string], history *[]string, o SearchHistoryOptions) ui.Element {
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
	t := ui.Untrack(c.Theme)
	root := ui.Column()
	root.Style(style.Width(style.Fill), style.Gap(t.Space(2)))
	// revised counts the edits of the slice, which is what asks the list to be
	// made again.
	revised := ui.NewSignal[int](0)
	return root.Children(func() {
		in := ui.TextInput(query)
		in.Placeholder(o.Placeholder)
		in.Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		in.OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEnter || k.Text() == "" {
				return false
			}
			// Saving rides the key: a 1.0 view runs once, so a flag noticed as the
			// view was made could never catch the second Enter.
			text := query.Peek()
			*history = append([]string{text}, slices.DeleteFunc(*history, func(s string) bool { return s == text })...)
			revised.Set(revised.Peek() + 1)
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("SearchHistory", "saved", "count", len(*history))
			return true
		})
		wireChanged(root, in, nil)
		ui.Dynamic(func() {
			revised.Get()
			if len(*history) == 0 {
				kit.Muted(o.Empty).Style(style.FontSize(t.Rem(0.85)))
				return
			}
			ui.Column().Style(style.Gap(t.Space(1))).Children(func() {
				for i, item := range *history {
					row := ui.Row()
					row.Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center))
					row.Key(i)
					kit.Arrive(row, style.Transform{}, 0).Children(func() {
						choose := ui.ButtonBase()
						choose.Label("Use " + item)
						choose.Style(style.Grow(1), style.Justify(style.Start), style.Padding(t.Space(1), t.Space(2)), style.TextColor(style.Palette.Text))
						choose.Children(func() { ui.Text(item) })
						kit.Click(choose, sound.Select, func() {
							// The query is the field's own signal, so the text lands in
							// the box as well as in the app.
							query.Set(item)
							root.SetChanged()
							kit.Log("SearchHistory", "selected", "index", i)
						})
						remove := ui.ButtonBase()
						remove.Label("Remove " + item)
						remove.Style(style.Padding(t.Space(1)), style.TextColor(style.Palette.TextMuted))
						remove.Children(func() { ui.Icon(icon.Must("x")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)) })
						kit.Click(remove, sound.Delete, func() {
							*history = append((*history)[:i], (*history)[i+1:]...)
							revised.Set(revised.Peek() + 1)
							root.SetChanged()
							kit.Log("SearchHistory", "removed", "count", len(*history))
						})
					})
				}
			})
		})
	})
}
