// control.go 定义「控件」这一类的统一度量：按钮、输入框、下拉在同一条行里
// 各写各的内边距，是「同行控件高度不一、上下线错开」的根源；竖排时列没有
// 默认间距，两个按钮又会贴在一起。这里把控件的纵横内衬、最小高度与竖排间距
// 收拢成一个源，默认即对齐，取值仍是 Space 的倍数，随密度与字号一起收放。
package theme

import (
	"github.com/egoist/mygo/ui"
)

// 控件度量的档位表：一档一个数，四边同值。纵向取 Space(1.5)——它正是工具条
// 「同一张脸」契约的那一档（见 components/faces_test.go）：裸按钮、输入框、
// 下拉的触发框都按它排，同行才落在一条线上。带标签的表单字段（TextField）另有
// 标签行，本就该比裸脸高，不占这一档。横向取 Space(3.5)。
const (
	controlPadYSteps = 1.5 // 纵向内衬的 Space 倍数（与工具条脸契约一致）
	controlPadXSteps = 3.5 // 横向内衬的 Space 倍数
	controlMinUnits  = 2.5 // 最小高度与竖排间距共用的倍数
)

// ControlPadY 返回控件的纵向内衬（DIP，已按密度缩放）。
// 按钮、输入框、下拉都走它，同一行的上下线才会对齐。
func ControlPadY(c *ui.Context) float32 {
	return Space(c, controlPadYSteps)
}

// ControlPadX 返回控件的横向内衬（DIP，已按密度缩放）。
func ControlPadX(c *ui.Context) float32 {
	return Space(c, controlPadXSteps)
}

// ControlMinHeight 返回控件的最小高度（DIP）：即便内容为空，按钮与输入框
// 也至少这么高，成排成列时高度才不会忽高忽低。
func ControlMinHeight(c *ui.Context) float32 {
	return Space(c, controlMinUnits)
}

// ControlGap 返回竖排控件之间应当留的间距（DIP）。列里堆两个按钮时把它交给
// Gap，就不会贴成一整块——调用方写 0 只是没想起这一档。
func ControlGap(c *ui.Context) float32 {
	return Space(c, controlMinUnits)
}
