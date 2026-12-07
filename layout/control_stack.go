package layout

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ControlStack 竖排一组控件，间距取 theme 的统一控件档（ControlGap）——两个
// 按钮叠放默认就留出这段距离，不必每次手写 Gap，也免得漏写时贴成一整块。
// 需要自定义间距时仍用 Stack。
func ControlStack(content func()) ui.Element {
	return ui.Column().Style(s.Gap(theme.ControlGap()), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true})).Children(content)
}
