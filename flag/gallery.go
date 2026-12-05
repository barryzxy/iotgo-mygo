package flag

import "github.com/egoist/mygo/ui"

// Gallery 画一排内置国旗，每面带国家名做无障碍名与 tooltip。
//
// flag 包只有查询函数时在示例页是空白，这个件把素材铺出来，供反射自动渲染。
func Gallery(c *ui.Context) ui.Element {
	row := ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center)
	row.Children(func() {
		for _, ct := range Countries {
			svg := Get(ct.Code)
			if svg == nil {
				continue // 宿主没带这张 SVG 就跳过，别把 nil 交给 ui.Icon。
			}
			ui.Icon(c, svg).Size(30, 20).Label(ct.Name).Tooltip(ct.Name)
		}
	})
	return row
}
