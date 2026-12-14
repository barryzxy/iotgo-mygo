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

// SearchHistoryOptions 调整 SearchHistory。
type SearchHistoryOptions struct {
	// Placeholder 与 Empty 是调用方给的文案。
	Placeholder, Empty string
}

// SearchHistory 在输入框下方保留最近的搜索。
//
// 查询是一支信号，字段既读它也写它；历史是一个普通切片，
// 没有信号装得下它，所以输入框下面的列表每当一次搜索被
// 保存或移除就重画一遍。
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
	// revised 数的是切片被改过几次；
	// 列表正是由它要求重新做一遍的。
	revised := ui.NewSignal[int](0)
	return root.Children(func() {
		in := ui.TextInput(query)
		in.Placeholder(o.Placeholder)
		in.Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		in.OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEnter || k.Text() == "" {
				return false
			}
			// 保存挂在按键上：1.0 的视图只跑一趟，所以在视图刚做成时
			// 留意到的一个标志，永远抓不到第二次回车。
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
							// 查询就是字段自己的信号，所以文字不只是写进了应用，
							// 也一并落进了框里。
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
