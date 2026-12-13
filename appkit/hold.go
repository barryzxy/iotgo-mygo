package appkit

import "github.com/barryzxy/iotgo-mygo/kit"

// Hold 包住 DynamicOn 的 key，弹层开着时挡住整页重装。见 kit.Hold。
//
//	ui.DynamicOn(appkit.Hold(rev.Get), func(int) { page() })
func Hold[K comparable](get func() K) func() K {
	return kit.Hold(get)
}

// Busy 报告是否还有库件登记的弹层开着。见 kit.Busy。
func Busy() bool { return kit.Busy() }

// PeekBusy 是 Busy 的不订阅版。见 kit.PeekBusy。
func PeekBusy() bool { return kit.PeekBusy() }
