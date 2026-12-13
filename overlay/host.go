package overlay

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// hostValue 镜像 a 宿主 指针 the way hostOpen 镜像 a 标志: the signal。
// drives the widgets, and the ui-clock poll brings 宿主's own writes back。
// 宿主 writes without telling anyone — it clears a draft, extends a。
// deadline — and a view that 只跑一趟 would never hear it otherwise。
func hostValue[T comparable](ptr *T) *ui.Signal[T] {
	if ptr == nil {
		panic("overlay: nil state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ T) { *ptr = v })
	kit.EveryTick(func() {
		if sig.Peek() != *ptr {
			sig.Set(*ptr)
		}
	})
	return sig
}

// ptrString 镜像 宿主 *string in a signal so 限制 widgets stay reactive。
func ptrString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("overlay: nil string state")
	}
	return hostValue(ptr)
}

// ptrPoint 镜像 宿主 *ui.Point in a signal for 可拖 panels。
func ptrPoint(ptr *ui.Point) *ui.Signal[ui.Point] {
	if ptr == nil {
		panic("overlay: nil point")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ ui.Point) { *ptr = v })
	return sig
}

// ptrBool 镜像 宿主 *bool in a signal so 限制 widgets stay reactive。
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("overlay: nil bool state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ bool) { *ptr = v })
	return sig
}

// pullHostOpen 镜像 *open into openSig on the ui clock; DrawOver 错过 空 roots。
func pullHostOpen(root ui.Element, open *bool, openSig *ui.Signal[bool]) {
	if open == nil || openSig == nil {
		return
	}
	kit.EveryTick(func() {
		if openSig.Peek() != *open {
			openSig.Set(*open)
		}
	})
}

// bindOpen 保持openSig, *open, and root's OnChange aligned。
func bindOpen(root ui.Element, open *bool, openSig *ui.Signal[bool]) {
	// 与 dialog() 同理：root 只是状态锚，撑成 Fill 会在宿主容器里白占一格。
	root.Style(s.Position(s.Absolute), s.Width(0), s.Height(0))
	pullHostOpen(root, open, openSig)
}

// hostOpen mirrors a host flag 宿主 may well flip from its own handler: the。
// signal drives the widgets, and the ui-clock poll brings 宿主's writes。
// back. A view 只跑一趟 now, so without the poll an overlay would never hear。
// the app 决定 to show it。
func hostOpen(root ui.Element, open *bool) *ui.Signal[bool] {
	if open == nil {
		panic("overlay: nil open state")
	}
	openSig := ptrBool(open)
	pullHostOpen(root, open, openSig)
	// 弹层开合进 Busy：宿主用 kit.Hold 包 DynamicOn 时，开着就不会整页重装闪烁。
	kit.TrackOpen(openSig)
	return openSig
}

// hostInt 镜像 a 宿主 *int the way hostOpen 镜像 a 标志: the signal drives。
// the widget, and the poll brings 宿主's own writes back in。
func hostInt(root ui.Element, count *int) *ui.Signal[int] {
	if count == nil {
		panic("overlay: nil count state")
	}
	sig := ui.NewSignal(*count)
	ui.Watch(sig.Get, func(v, _ int) { *count = v })
	kit.EveryTick(func() {
		if sig.Peek() != *count {
			sig.Set(*count)
		}
	})
	return sig
}

// hostTime 镜像 a 宿主 *time.Time the way hostOpen 镜像 a 标志: the signal。
// drives the countdown, and the poll brings 宿主's own writes back in, so a。
// session extended while 面板 is up reaches a view that 只跑一趟。
func hostTime(root ui.Element, at *time.Time) *ui.Signal[time.Time] {
	if at == nil {
		panic("overlay: nil time state")
	}
	sig := ui.NewSignal(*at)
	ui.Watch(sig.Get, func(v, _ time.Time) { *at = v })
	kit.EveryTick(func() {
		if sig.Peek() != *at {
			sig.Set(*at)
		}
	})
	return sig
}

// followHost 监视 what a 视图 used to re-读取 每 帧: a 宿主。
// 指针, a box's size once 布局 settles. It runs 应用 when that 移动。
// Writing a signal from here is allowed, unlike in a body that 只跑一趟。
func followHost[T comparable](get func() T, apply func(v, was T)) {
	seen := ui.NewSignal(get())
	kit.EveryTick(func() {
		if v := get(); v != seen.Peek() {
			seen.Set(v)
		}
	})
	ui.Watch(seen.Get, apply)
}

// wireHostChange 通知 root when openSig 过渡 (用户 or 宿主)。
//
// 用 kit.WhenMoved 而不是 ui.Watch：后者装配那一趟就把零值当 prev，一个本来就开着的
// 弹层在宿主重装配页面时会再「变开」一次，白白把 root 弄脏、再要一帧。
func wireHostChange(root ui.Element, openSig *ui.Signal[bool]) {
	kit.WhenMoved(openSig.Get, func(bool, bool) {
		root.SetChanged()
	})
}
