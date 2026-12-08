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

// HoldDanger 是需要两段式确认的高危按钮，确认那一次调 onConfirm。
//
// 它不等价于 `button.HoldButton`：后者是「按住直到填充满格才触发」（同 Onevra
// HoldToConfirm），而这里是「两次点击 + 武装过期」，交互语义不同，不得静默替换。
//
// 1.0 之后视图只跑一次，「我武装了没有」不能再靠每帧读 *armedAt 反映到脸上：
// 武装态是本件自己的信号，两个分支由 ui.Show 换脸；armedAt 仍回写给宿主，
// 让宿主能查、能清（例如换了选中项就当场收回确认）。
//
// disabled 与 busy 直接透传给 LoadingButton（它的 Disabled 是绑定的，
// 读的是函数），干不成的动作压根不该被武装——否则一次注定被拒绝的点击会启动
// 一场完不成的确认。tip 是可选提示，用来解释为何禁用或将会做什么。
func HoldDanger(key, label, armedLabel string, armedAt *time.Time, disabled, busy bool, tip string, onConfirm func()) {
	if armedAt == nil {
		panic("components: HoldDanger needs a *time.Time to remember its armed state")
	}
	c := ui.Current()
	armed := ui.NewSignal(!armedAt.IsZero())
	// 计时器要在武装那一刻才排：视图只跑一次，没有「每帧看看过期没有」这条线了。
	var cancel func()
	disarm := func() {
		if !armed.Get() {
			return
		}
		armed.Set(false)
		*armedAt = time.Time{}
	}
	arm := func() {
		armed.Set(true)
		*armedAt = c.Now()
		// 上一次的计时器先撤：第二次武装不该被第一次的期限提前打回原形。
		if cancel != nil {
			cancel()
		}
		cancel = c.After(holdWindow, disarm)
	}
	// 元素被换掉（或窗口关了）时把计时器一起收掉，别让一次过期回调去碰已经没了的状态。
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	ui.Show(armed, func() {
		b := button.LoadingButton(armedLabel, busy, button.LoadingButtonOptions{Variant: button.ButtonDestructive}).Key(key)
		b.Disabled(disabled || busy)
		b.Tooltip(tip)
		b.OnClick(func() {
			if cancel != nil {
				cancel()
				cancel = nil
			}
			armed.Set(false)
			*armedAt = time.Time{}
			if onConfirm != nil {
				onConfirm()
			}
		})
	}, func() {
		b := button.LoadingButton(label, busy, button.LoadingButtonOptions{Variant: button.ButtonSolid}).Key(key)
		b.Disabled(disabled || busy)
		b.Tooltip(tip)
		b.OnClick(func() {
			if disabled || busy {
				return
			}
			arm()
		})
	})
}
