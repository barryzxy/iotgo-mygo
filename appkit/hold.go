package appkit

import "github.com/barryzxy/iotgo-mygo/kit"

// Hold 包住 DynamicOn 的 key，本窗口的弹层开着时挡住整页重装（别的窗口有弹层不关这里的事）。
// 见 kit.Hold。
//
//	ui.DynamicOn(appkit.Hold(rev.Get), func(int) { page() })
func Hold[K comparable](get func() K) func() K {
	return kit.Hold(get)
}

// Busy 报告本窗口是否还有库件登记的弹层开着（另一扇窗口的不算）。见 kit.Busy。
func Busy() bool { return kit.Busy() }

// PeekBusy 是 Busy 的不订阅版：在窗口里问就答那扇窗口，问在窗口外退回「任一窗口忙」。
// 见 kit.PeekBusy。
func PeekBusy() bool { return kit.PeekBusy() }
