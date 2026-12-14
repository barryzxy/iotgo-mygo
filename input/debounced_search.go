package input

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DebouncedSearchOptions 调整 DebouncedSearch。
type DebouncedSearchOptions struct {
	// Placeholder 与 Searching 是调用方给的文案；Delay 留空按 300 ms。
	Placeholder, Searching string
	Delay                  time.Duration
}

// DebouncedSearch 在一阵停顿之后才上报查询。
func DebouncedSearch(label string, query, reported *string, o DebouncedSearchOptions) ui.Element {
	c := ui.Current()
	if query == nil || reported == nil {
		panic("input: DebouncedSearch needs query and reported values")
	}
	if o.Placeholder == "" {
		o.Placeholder = "Search"
	}
	if o.Searching == "" {
		o.Searching = "Searching"
	}
	if o.Delay == 0 {
		o.Delay = 300 * time.Millisecond
	}
	if o.Delay < 0 {
		panic("input: DebouncedSearch delay must be positive")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	pending := ui.NewSignal[bool](false)
	typed := ui.NewSignal[int](0)
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		sig_query := ptrString(query)
		in := ui.TextInput(sig_query)
		in.Placeholder(o.Placeholder)
		in.Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		wireChanged(root, in, func() {
			pending.Set(true)
			typed.Set(typed.Peek() + 1)
		})
		// 停顿只是一只定时器，Dynamic 每次敲字都重做一遍，所以接着敲是在
		// 重新装填它而不是等头一次烧完；分支离场时它的清理会取消这只定时器。
		ui.Dynamic(func() {
			if !pending.Get() {
				return
			}
			kit.Muted(o.Searching).Style(s.FontSize(t.Rem(0.85)))
			cancel := c.After(o.Delay, func() {
				if *reported != sig_query.Get() {
					*reported = sig_query.Get()
					root.SetChanged()
					kit.Log("DebouncedSearch", "reported", "count", len([]rune(*reported)))
				}
				pending.Set(false)
			})
			ui.OnCleanup(cancel)
		})
	})
}
