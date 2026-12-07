package layout

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BlockStack 竖排一组页面块（标题、页签条、工具条、表格），块与块的缝取
// theme.BlockGap 的默认档——调用方不写 Gap 也不会把两段贴成一整块。控件级的
// 紧排用 ControlStack，要自定义缝仍可用 Stack。
//
// 它有意不加 Stack 那句尺寸动画：页面容器由父层定高（宿主一律 Grow(1)），
// 换页时内容高低变化只会让整屏跟着抖一下，那不是这里要的效果。
func BlockStack(content func()) ui.Element {
	return ui.Column().Style(s.Gap(theme.BlockGap())).Children(content)
}
