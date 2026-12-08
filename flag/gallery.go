package flag

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Gallery 画一排内置国旗，每面带国家名做无障碍名与 tooltip。
//
// flag 包只有查询函数时在示例页是空白，这个件把素材铺出来，供反射自动渲染。
func Gallery() ui.Element {
	row := ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center))
	row.Children(func() {
		// 国旗表是成品常量，装配期铺一遍就够，不挂在状态上。
		for _, ct := range Countries {
			svg := Get(ct.Code)
			if svg == nil {
				continue // 宿主没带这张 SVG 就跳过，别把 nil 交给 ui.Icon。
			}
			ui.Icon(svg).Style(s.Width(30), s.Height(20)).Label(ct.Name).Tooltip(ct.Name)
		}
	})
	return row
}
