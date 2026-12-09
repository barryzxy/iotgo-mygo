package icon

import "github.com/egoist/mygo/ui"

// View 绘制调用方已有的 SVG，例如品牌标记。
func View(svg *ui.SVG) ui.Element {
	if svg == nil {
		panic("icon: View needs an svg")
	}
	return ui.Icon(svg)
}
