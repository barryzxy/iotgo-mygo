package layout

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// ControlStack 竖排一组控件，间距取 theme 的统一控件档（ControlGap）——两个
// 按钮叠放默认就留出这段距离，不必每次手写 Gap，也免得漏写时贴成一整块。
// 需要自定义间距时仍用 Stack。
func ControlStack(c *ui.Context, content func()) ui.Element {
	return ui.Column(c).Gap(theme.ControlGap(c)).Transition(ui.ElementTransition{Size: true}).Children(content)
}
