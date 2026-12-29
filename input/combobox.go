package input

import (
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Combobox 是带样式的组合框，弹出层缩放进场。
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
		// 失去焦点却又没选定任何一项时，字段要把已选的那条重新显出来；
		// 旧代码靠每帧盯着焦点做到，1.0 里这是焦点事件。
		combo.Input.OnFocus(func(on bool) {
			if !on {
				text.Set(*selected)
			}
		})
		// 字段落定到某个选项上才算「选了一条」，点击、回车与敲完整个词都算：
		// 1.0 的组合框没有 Selected() 可轮询，选项的手势也归它自己。
		wireChanged(root, combo.Input, func() {
			if picked := text.Get(); slices.Contains(options, picked) {
				sound.Play(sound.Select)
				kit.Log("Combobox", "selected", "index", slices.Index(options, picked))
			}
		})
		combo.Popup(func(panel ui.Element) {
			panel.Style(s.Padding(t.Space(1))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			kit.Arrive(panel, s.Transform{Scale: 0.96}, 0)
			// 选项是一张会被输入文字过滤的表，所以用 For 绑一个函数来画：
			// 弹出层每次打开只建一轮，行却要跟着查询走。
			ui.For(func() []string {
				if !combo.Filtering() {
					return options
				}
				return matchingOptions(options, combo.Filter())
			}, func(option string) string { return option }, func(option string) {
				item := combo.Item(option)
				item.Style(s.Padding(t.Space(2), t.Space(3)))
				item.Style(s.Radius(theme.Inner(t.Radius, t.Space(0.5))))
				// 高亮的那一条就是 Checked，所以由 Checked 样式把它涂出来；
				// 在这儿读 Highlighted 会把第一行的样子冻住。
				item.Style(s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
				item.Children(func() { ui.Text(option) })
			})
		})
	})
}

// matchingOptions 筛选 Options，前缀命中的排在前面。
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
