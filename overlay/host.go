package overlay

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// hostValue 镜像宿主的指针，就像 hostOpen 镜像一个标志：信号驱动着控件，
// 而挂在 ui 时钟上的轮询把宿主自己的写回带来。宿主写的时候不告诉任何人——
// 它清了一份草稿、推后了一个期限——而视图如今只跑一趟，没有轮询就永远听不到。
func hostValue[T comparable](ptr *T) *ui.Signal[T] {
	if ptr == nil {
		panic("overlay: nil state")
	}
	// 轮询与写回本是一套固定搭配（镜像、每 tick 现问、变了写回指针），各件里抄一遍
	// 就会抄出不带轮询的那一半——宿主随后清空的草稿便再也传不进面板。收进 kit。
	return kit.MirrorPtr(ptr)
}

// ptrString 把宿主的 *string 镜像进一支信号，好让绑定的控件一直保持活性。
func ptrString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("overlay: nil string state")
	}
	return hostValue(ptr)
}

// ptrPoint 把宿主的 *ui.Point 镜像进一支信号，给可拖动的面板用。两处拖动都让
// 信号与指针同为一份，宿主把自己的字段挪到别处（记住的上一次位置、对齐到某个
// 控件）面板才跟着走；只写回不轮询的话，宿主那一头的写永远进不了视图。
func ptrPoint(ptr *ui.Point) *ui.Signal[ui.Point] {
	if ptr == nil {
		panic("overlay: nil point")
	}
	return hostValue(ptr)
}

// ptrBool 把宿主的 *bool 镜像进一支信号，好让绑定的控件一直保持活性。
// side 那条路径另有 bindOpen 的轮询兜着，LockOverlay 却没有，故桥自己得双向。
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("overlay: nil bool state")
	}
	return hostValue(ptr)
}

// pullHostOpen 在 ui 时钟上把 *open 镜像进 openSig；DrawOver 会错过空的 root。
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

// bindOpen 让 openSig、*open 与 root 的 OnChange 三者保持一致。
func bindOpen(root ui.Element, open *bool, openSig *ui.Signal[bool]) {
	// 与 dialog() 同理：root 只是状态锚，撑成 Fill 会在宿主容器里白占一格。
	root.Style(s.Position(s.Absolute), s.Width(0), s.Height(0))
	pullHostOpen(root, open, openSig)
}

// hostOpen 镜像一个宿主很可能从自己的回调里翻动的标志：信号驱动着控件，
// 而挂在 ui 时钟上的轮询把宿主的写回带来。视图如今只跑一趟，所以没有这个
// 轮询，弹层就永远听不到应用决定把它显示出来。
func hostOpen(root ui.Element, open *bool) *ui.Signal[bool] {
	if open == nil {
		panic("overlay: nil open state")
	}
	// 镜像是双向的（宿主翻转 → 信号，信号关层 → 宿主的标志也跟着落下），轮询由
	// MirrorPtr 带上，因此不必再 ptrBool + pullHostOpen 两趟。
	openSig := kit.MirrorPtr(open)
	// 弹层开合进 Busy：宿主用 kit.Hold 包 DynamicOn 时，开着就不会整页重装闪烁。
	kit.TrackOpen(openSig)
	return openSig
}

// hostInt 镜像宿主的 *int，就像 hostOpen 镜像一个标志：信号驱动控件，
// 轮询则把宿主自己的写带回来。
func hostInt(root ui.Element, count *int) *ui.Signal[int] {
	if count == nil {
		panic("overlay: nil count state")
	}
	return kit.MirrorPtr(count)
}

// hostTime 镜像宿主的 *time.Time，就像 hostOpen 镜像一个标志：信号驱动那颗倒计时，
// 轮询则把宿主自己的写带回来，所以面板开着的时候延长会话能送到只跑一趟的视图。
func hostTime(root ui.Element, at *time.Time) *ui.Signal[time.Time] {
	if at == nil {
		panic("overlay: nil time state")
	}
	return kit.MirrorPtr(at)
}

// followHost 监视一件过去每帧都要重读的东西：一个宿主指针，或布局落定后
// 一个盒子的尺寸。它跟着动就运行 apply。在这里写信号是允许的，不像在只跑一趟的
// 视图体里。
func followHost[T comparable](get func() T, apply func(v, was T)) {
	ui.Watch(kit.Mirror(get).Get, apply)
}

// wireHostChange 在 openSig 发生迁移时（无论来自用户还是宿主）通知 root。
//
// 用 kit.WhenMoved 而不是 ui.Watch：后者装配那一趟就把零值当 prev，一个本来就开着的
// 弹层在宿主重装配页面时会再「变开」一次，白白把 root 弄脏、再要一帧。
func wireHostChange(root ui.Element, openSig *ui.Signal[bool]) {
	kit.WhenMoved(openSig.Get, func(bool, bool) {
		root.SetChanged()
	})
}
