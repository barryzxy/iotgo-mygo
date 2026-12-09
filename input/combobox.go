package input

import (
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Combobox 是styled combobox with a scaling popup。
func Combobox(label string, selected *string, options []string) ui.Element {
	c := ui.Current()
	if selected == nil || !slices.Contains(options, *selected) {
		panic("input: Combobox needs a selected option")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	root.Style(s.Width(s.Fill))
	return root.Children(func() {
		text := ptrString(selected)
		combo := ui.ComboboxBase(text)
		combo.Input.Label(label)
		combo.Input.Placeholder(label)
		combo.Input.Style(s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		combo.Input.Style(s.Width(s.Fill))
		// 字段 shows the choice again once it loses the focus without one。
		// being 选定, which the old code kept by watching 焦点 每 帧。
		combo.Input.OnFocus(func(on bool) {
			if !on {
				text.Set(*selected)
			}
		})
		// A choice is heard when 字段 settles on one of the options, which。
		// 说明：covers the click, Enter and the typed word alike: 1.0's combobox has。
		// no 所选() to 轮询, and its 项 hands are its own。
		wireChanged(root, combo.Input, func() {
			if picked := text.Get(); slices.Contains(options, picked) {
				sound.Play(sound.Select)
				kit.Log("Combobox", "selected", "index", slices.Index(options, picked))
			}
		})
		combo.Popup(func(panel ui.Element) {
			panel.Style(s.Padding(t.Space(1))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			kit.Arrive(panel, s.Transform{Scale: 0.96}, 0)
			// 说明：The options are a list the typed text filters, so they are drawn。
			// with For over a function: the 弹出 is made once per open, and the。
			// 行 follow the 查询 as it 变化。
			ui.For(func() []string {
				if !combo.Filtering() {
					return options
				}
				return matchingOptions(options, combo.Filter())
			}, func(option string) string { return option }, func(option string) {
				item := combo.Item(option)
				item.Style(s.Padding(t.Space(2), t.Space(3)))
				item.Style(s.Radius(t.Radius - t.Space(0.5)))
				// 说明：The option highlighted is Checked, so its Checked style paints it;。
				// reading Highlighted here would 冻结 the first 行's look。
				item.Style(s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
				item.Children(func() { ui.Text(option) })
			})
		})
	})
}

// matchingOptions 筛选 Options, 前缀 匹配 first。
func matchingOptions(options []string, query string) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return options
	}
	var starts, contains []string
	for _, option := range options {
		lower := strings.ToLower(option)
		if strings.HasPrefix(lower, q) {
			starts = append(starts, option)
		} else if strings.Contains(lower, q) {
			contains = append(contains, option)
		}
	}
	return append(starts, contains...)
}
