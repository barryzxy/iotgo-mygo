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

// FilterSearchOptions 调整 FilterSearch。
type FilterSearchOptions struct {
	// Placeholder 是调用方给的文案。
	Placeholder string
}

// FilterSearch 有一格搜索字段与若干可切换的筛选 chip。
func FilterSearch(query *string, filters []string, selected *[]string, o FilterSearchOptions) ui.Element {
	c := ui.Current()
	if query == nil || selected == nil || len(filters) == 0 {
		panic("input: FilterSearch needs query, filters and selection")
	}
	if o.Placeholder == "" {
		o.Placeholder = "Search"
	}
	t := ui.Untrack(c.Theme)
	// 选中集合映成信号：勾选、对勾、底色与字色都现问它。视图只装配一轮，把
	// slices.Contains(*selected, filter) 在那一轮抄成定值时，点一颗什么都不会换
	// （root.SetChanged() 在 1.0 里只跑该件的 OnChange，不重跑子树），宿主从别处
	// 清掉筛选或换一批也照样冻着；底色那条补间也被巡检报成 never run again。
	sel := ptrList(selected)
	on := func(filter string) bool { return slices.Contains(sel.Get(), filter) }
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
	return root.Children(func() {
		sig_query := ptrString(query)
		in := ui.TextInput(sig_query).Placeholder(o.Placeholder).Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		wireChanged(root, in, nil)
		ui.Row().Style(style.Wrap(true), style.Gap(t.Space(2))).Children(func() {
			for i, filter := range filters {
				chip := ui.ButtonBase().Key(i).Label(filter).Style(style.Gap(t.Space(1)), style.Padding(t.Space(1), t.Space(2)), style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true, Size: true})).Checked(func() bool { return on(filter) })
				chip.Style(style.Background(ui.AnimateColorTo(func() style.Color {
					if on(filter) {
						return style.Palette.Accent.Alpha(0.14)
					}
					return style.Palette.Surface
				}, ui.Snappy).Get)).Style(style.TextColor(func() style.Color {
					if on(filter) {
						return style.Palette.Accent
					}
					return style.Palette.Text
				})).Children(func() {
					// 对勾是要不要长出来的一行，绑不住，所以单独包一座岛：Children 的体本身
					// 只在装配那一轮跑，在里面 Get 会被巡检报成未跟踪读数。
					ui.Dynamic(func() {
						if on(filter) {
							ui.Icon(icon.Must("check")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
						}
						ui.Text(filter)
					})
				})
				kit.Click(chip, sound.Toggle, func() {
					now := sel.Peek()
					if slices.Contains(now, filter) {
						sel.Set(slices.DeleteFunc(slices.Clone(now), func(s string) bool { return s == filter }))
					} else {
						sel.Set(append(slices.Clone(now), filter))
					}
					root.SetChanged()
					kit.Log("FilterSearch", "toggled", "count", len(sel.Peek()))
				})
			}
		})
	})
}
