package input

import (
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ptrString 用 signal 镜像宿主 *string，绑定控件保持响应。
// 组件持有 signal：宿主指针只是其视图，符合 1.0（控件读 signal 而非裸地址）。
func ptrString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("input: nil string state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ string) { *ptr = v })
	return sig
}

// ptrBool 用 signal 镜像宿主 *bool。
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("input: nil bool state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ bool) { *ptr = v })
	return sig
}

// ptrInt 用 signal 镜像宿主 *int。
func ptrInt(ptr *int) *ui.Signal[int] {
	if ptr == nil {
		panic("input: nil int state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ int) { *ptr = v })
	return sig
}

// ptrFloat64 用 signal 镜像宿主 *float64。
func ptrFloat64(ptr *float64) *ui.Signal[float64] {
	if ptr == nil {
		panic("input: nil float64 state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ float64) { *ptr = v })
	return sig
}

// finite 报告 v 是否有限。
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// asciiDigits 只保留 ASCII 数字。
func asciiDigits(s string) string {
	var out strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			out.WriteRune(r)
		}
	}
	return out.String()
}

// wireChanged 在 input 上报变化时标记 root 已变，再运行 then。
// 0.11.1 在视图中轮询 input.Changed()，每帧运行；1.0 视图
// 只跑一趟，标志须挂在变更事件上。
//
//	说明：input.OnChange(func() { root.SetChanged(); sound.Play(sound.Tick); then() })。
//
// input 是普通元素或文本控件，OnChange 返回方式不同。
func wireChanged(root ui.Element, input any, then func()) {
	mark := func() {
		root.SetChanged()
		sound.Play(sound.Tick)
		if then != nil {
			then()
		}
	}
	switch e := input.(type) {
	case ui.Element:
		e.OnChange(mark)
	case *ui.TextInputElement:
		e.OnChange(mark)
	case *ui.TextAreaElement:
		e.OnChange(mark)
	default:
		panic("input: wireChanged needs a text input or text area")
	}
}

// numberBase 是容纳数字与箭头的行。
func numberBase() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(style.Align(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Background))
}

// wireStepper 在箭头点击或方向键时各跑一次 step。0.11.1 每帧轮询
// Clicked 找点击，1.0 单次构图视图做不到：
//
//	说明：wireStepper(root, decrease, increase, func(dir int) { … })。
//
// dir 为 -1 向下、1 向上，字段在 step 内钳制并上报。
func wireStepper[N int | float64](root ui.Element, decrease, increase ui.Element, step func(dir N)) {
	fire := func(dir N) { step(dir) }
	decrease.OnClick(func() { fire(-1) })
	increase.OnClick(func() { fire(1) })
	root.OnShortcut(0, ui.KeyDown, func() { fire(-1) })
	root.OnShortcut(0, ui.KeyUp, func() { fire(1) })
}

// every 每 d 重复 tick，直至返回 false 或分支结束。
// c.After 启动定时器并返回 cancel，倒计时可从上一次内部再启动：
//
//	每(c, time.Second, func() bool { left.Set(left.Peek() - 1); return left.Peek() > 0 })。
//
// 在构建分支时调用，以便 cleanup 能取消定时器。
func every(d time.Duration, tick func() bool) {
	c := ui.Current()
	var cancel func()
	var step func()
	step = func() {
		cancel = c.After(d, func() {
			if tick() {
				step()
			}
		})
	}
	step()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
}
