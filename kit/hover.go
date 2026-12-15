package kit

import (
	"github.com/egoist/mygo/ui"
)

// Hover 以 signal 报告指针是否在 el 上，供视图绑定。
//
// 1.0 前元素每帧回答 Hovered()，style 得以把它当作
// 普通 bool 读取。现悬停以事件到达，视图体只跑一次：
// 需随悬停绘制的组件要把状态放在 signal，
// 在造元素处建立，并在 binding 里读。
//
// 在元素旁调用一次，别放进 binding：每次调用都会
// 注册一个 handler 并拥有一个 signal。
func Hover(el ui.Element) *ui.Signal[bool] {
	hot := ui.NewSignal(false)
	el.OnHover(func(in bool) { hot.Set(in) })
	return hot
}

// Pressed 是按压版的 Hover，供按住时内收样式用。
func Pressed(el ui.Element) *ui.Signal[bool] {
	down := ui.NewSignal(false)
	el.OnPress(func(isDown bool) { down.Set(isDown) })
	return down
}
