package components

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/egoist/mygo/ui"
)

// holdWindow 是一次武装等待确认点击的时长。
//
// 按宿主 ui_kit 的原注释保留：第一次点击把控件武装起来，若调用方随后放弃了这次
// 操作，控件不该无限期等一次永远不会来的确认，过期后自动回到静止文字。
const holdWindow = 5 * time.Second

// HoldDanger 是需要两段式确认的高危按钮，确认那一次返回 true。
//
// 它不等价于 `button.HoldButton`：后者是「按住直到填充满格才触发」（同 Onevra
// HoldToConfirm），而这里是「两次点击 + 武装过期」，交互语义不同，不得静默替换。
// armedAt 指向调用方结构体里的时间而不是元素，控件才能跨帧记住自己是否已武装；
// disabled 与 busy 直接透传——干不成的动作压根不该被武装，否则一次注定被拒绝的
// 点击会启动一场完不成的确认。tip 是可选提示，用来解释为何禁用或将会做什么。
func HoldDanger(key, label, armedLabel string, armedAt *time.Time, disabled, busy bool, tip string) bool {
	c := ui.Current()
	now := c.Now()
	if !armedAt.IsZero() && now.Sub(*armedAt) >= holdWindow {
		*armedAt = time.Time{}
	}
	if armedAt.IsZero() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		b := button.LoadingButton(c.Key(key), label, busy, button.LoadingButtonOptions{Variant: button.ButtonSolid})
		b.Disabled(disabled || busy)
		b.Tooltip(tip)
		// TODO(mygo 1.0): this handler changes *armedAt, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*armedAt = now
		})
		return false
	}
	b := button.LoadingButton(c.Key(key), armedLabel, busy, button.LoadingButtonOptions{Variant: button.ButtonDestructive})
	b.Disabled(disabled || busy)
	b.Tooltip(tip)
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … }) (left as it is: the if has an init, an else, or leaves the function)
	if b.Clicked() {
		*armedAt = time.Time{}
		return true
	}
	return false
}
