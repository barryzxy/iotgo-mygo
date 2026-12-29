package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonGroupOptions carries what a group of plain labels cannot say on its face,
// and what its host needs to hear when one is picked. Both may stay zero.
type ButtonGroupOptions struct {
	// Tips 逐颗说这一颗是什么，与 items 同序，可以短：多出来的那颗没有悬停文字。
	// 脸常常只是一个数字（第几盒、第几步），数字本身说不出「这一盒已经烧了几台」，
	// 而那正是人要切过去看一眼的原因；读屏也只在 Name 之后念这一句（MyGo 把 tooltip
	// 落到 Description 上），少了它，按钮就只剩一个孤零零的数。
	Tips []string
	// Changed runs with the new index when a different button is picked.
	//
	// 件写的是裸 *int：1.0 的视图只装配一轮，指针被换掉不会让任何东西重画，所以宿主
	// 没有这一句就切不了页——高亮跟着 Dynamic 改了，组外那一片内容却还停在上一页。
	Changed func(i int)
}

// ButtonGroup joins buttons and selects one with a tap cue.
func ButtonGroup(items []string, selected *int, o ButtonGroupOptions) ui.Element {
	c := ui.Current()
	if len(items) == 0 || selected == nil || *selected < 0 || *selected >= len(items) {
		panic("button: ButtonGroup needs items and a valid selection")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		for i, item := range items {
			b := textBase(item).Key(i)
			switch {
			case len(items) == 1:
				b.Style(s.Radius(t.Radius)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			case i == 0:
				b.Style(s.Radius(t.Radius, 0, 0, t.Radius)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			case i == len(items)-1:
				b.Style(s.Radius(0, t.Radius, t.Radius, 0)).Style(s.BorderWidth(1, 0, 1, 1)).Style(s.BorderColor(s.Palette.Border))
			default:
				b.Style(s.Radius(0)).Style(s.BorderWidth(1, 0, 1, 1)).Style(s.BorderColor(s.Palette.Border))
			}
			idx := i
			b.Style(s.Dynamic(func() s.Attr {
				if idx == *selected {
					return s.Of(
						s.Background(theme.AccentSoft()),
						s.TextColor(s.Palette.Accent),
					)
				}
				return s.Of(
					surface(s.Palette.Background, s.Palette.SurfaceHover, s.Palette.SurfacePressed),
					s.TextColor(s.Palette.Text),
				)
			})).
				Children(func() { ui.Text(item).Style(s.SingleLine(true)) })
			if i < len(o.Tips) && o.Tips[i] != "" {
				// 挂在按钮上而不是整组上：悬停要说的是「这一颗」，挂到 root 就成了五颗共用一句。
				b.Tooltip(o.Tips[i])
			}
			kit.Click(b, sound.Tap, func() {
				if i == *selected {
					return
				}
				*selected = i
				kit.Log("ButtonGroup", "selected", "index", i)
				if o.Changed != nil {
					o.Changed(i)
				}
			})
		}
	})
}
