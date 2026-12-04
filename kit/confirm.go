package kit

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
)

// ConfirmState 只保存确认时间；每个动作、每个窗口单独持有一份。
// 隐藏动作或更换操作对象时，宿主应 Reset，避免复用另一对象的确认。
type ConfirmState struct {
	armedAt time.Time
}

// Reset 主动撤销待确认状态，不保留任何控件句柄。
func (s *ConfirmState) Reset() { s.armedAt = time.Time{} }

// Armed 返回最近一次构建后的确认状态；到期检查由 HoldDanger 执行。
func (s *ConfirmState) Armed() bool { return !s.armedAt.IsZero() }

// ConfirmOptions 在禁用或忙碌时撤销确认；Window 为零时使用五秒窗口。
// Tooltip 由宿主传入译文，可解释动作或禁用原因。
type ConfirmOptions struct {
	Disabled, Busy bool
	Window         time.Duration
	Tooltip        string
}

// HoldDanger 必须在时间窗口内点击两次才返回 true，不是按住填充式确认。
// 到期只安排一次后续帧，不持续轮询；不会在构建期间直接执行危险动作。
// 调用前用 c.Key 为内部父容器绑定身份，state 必须指向持久状态。
func HoldDanger(c *ui.Context, label, armedLabel string, state *ConfirmState, o ConfirmOptions) bool {
	requireLabel(label)
	requireLabel(armedLabel)
	if state == nil {
		panic("kit.HoldDanger: state must not be nil")
	}
	if o.Window < 0 {
		panic("kit.HoldDanger: window must not be negative")
	}
	window := o.Window
	if window == 0 {
		window = 5 * time.Second
	}
	now := c.Now()
	blocked := o.Disabled || o.Busy
	if blocked || (state.Armed() && now.Sub(state.armedAt) >= window) {
		state.Reset()
	}
	confirmed := false
	ui.Row(c).Shrink(0).Children(func() {
		word, variant := label, components.ButtonPrimary
		if state.Armed() {
			word, variant = armedLabel, components.ButtonSecondary
		}
		button := BusyButton(c, word, variant, o.Busy).Disabled(blocked)
		if state.Armed() {
			button.TextColor(c.Theme().Danger).Background(c.Theme().Danger.Alpha(.14))
		}
		if o.Tooltip != "" {
			button.Tooltip(o.Tooltip)
		}
		if button.Clicked() && !blocked {
			if state.Armed() {
				state.Reset()
				confirmed = true
			} else {
				state.armedAt = now
			}
		}
	})
	if state.Armed() {
		c.After(window - now.Sub(state.armedAt))
	}
	return confirmed
}
