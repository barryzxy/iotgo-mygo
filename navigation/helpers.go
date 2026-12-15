// Package navigation 提供顶栏、标签、菜单与路径。
package navigation

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mark 在多项间匹配同一组件的滑动指示器。
type mark struct{ id uint64 }

// glide 让组件 id 的指示器在项间飞行。1.0 里 transition 是样式属性，所以返回一个可链
// .Style 的属性，含 Position 与 Size（标记在格间滑动的同时也缩放），并共用 Match id。
func glide(id uint64) s.Attr {
	return ui.Animate(&ui.Transition{Position: true, Size: true, Animation: ui.Snappy, Match: mark{id}})
}

// stack 把指示器叠在 face 下同一格。Key 挂在元素上，
// c.Key 已移除，网格落位是样式属性而非方法。
func stack(on bool, indicator func() ui.Element, face func() ui.Element) {
	ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill)).Children(func() {
		if on {
			indicator().Style(s.ColumnStart(1), s.RowStart(1)).Key("mark")
		}
		face().Style(s.ColumnStart(1), s.RowStart(1)).Key("face")
	})
}

// rowBase 是全宽按钮，悬停时着色。Hover 是样式属性
// （s.Hover），由颜色过渡动画，而非每帧轮询 Hovered()
// ——视图只跑一趟。
func rowBase(label string) ui.Element {
	t := ui.Untrack(ui.Current().Theme)
	return kit.Press(ui.ButtonBase().Label(label).Style(
		s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius),
		s.Background(s.Palette.SurfaceHover.Alpha(0)),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}),
	))
}

// row 是一颗显示 label 的 rowBase。
func row(label string) ui.Element {
	return rowBase(label).Children(func() { ui.Text(label).Style(s.SingleLine(true), s.Width(s.Fill)) })
}

// valid 报告 i 是否索引 n 项。
func valid(i, n int) bool { return i >= 0 && i < n }

// def 把空文案字段设为英文默认值。
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// pip 是一颗在激活时变宽的页点。on 是绑定，好让这一点跟得上「视图跑完它那唯一一趟
// 之后的当前页」；宽度与颜色都由同一支 spring（ui.AnimateTo）动画，经 func 绑定去读。
func pip(e ui.Element, on func() bool) ui.Element {
	t := ui.Untrack(ui.Current().Theme)
	k := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	return e.Style(
		s.Width(func() float32 { return t.Space(2) + k.Get()*t.Space(4) }),
		s.Height(t.Space(2)), s.Radius(999),
		s.Background(func() s.Color { return t.Border.Mix(t.Accent, k.Get()) }),
	)
}

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// arrowButton 是一颗小图标按钮并播放 cue；按下跑 onClick。
// 不再返回是否点过（即时模式每帧都跑）：动作放进 onClick，off 是绑定，好让禁用模样
// 跟着页面走。悬停经 s.Hover 变暗，而不是轮询 Hovered()。
func arrowButton(name, glyph string, off func() bool, cue sound.Cue, onClick func()) {
	t := ui.Untrack(ui.Current().Theme)
	b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})))
	if off != nil {
		b = b.Disabled(off)
	}
	kit.Click(b, cue, onClick)
	b.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
	})
}

// ptrBool 用 signal 镜像宿主 *bool，绑定控件保持响应；
// 变化 signal -> 指针（ui.Watch）。navigation 视图只跑一趟，
// 控件改的状态须在 signal 里而非裸指针。
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("navigation: nil bool state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ bool) { *ptr = v })
	return sig
}

// ptrInt 用一支信号镜像宿主的 *int。
func ptrInt(ptr *int) *ui.Signal[int] {
	if ptr == nil {
		panic("navigation: nil int state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ int) { *ptr = v })
	return sig
}

// ptrFloat 用 signal 镜像宿主 *float64。
func ptrFloat(ptr *float64) *ui.Signal[float64] {
	if ptr == nil {
		panic("navigation: nil float64 state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ float64) { *ptr = v })
	return sig
}

// ptrString 用一支信号镜像宿主的 *string。
func ptrString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("navigation: nil string state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ string) { *ptr = v })
	return sig
}

// ptrBoolSlice 用 signal 镜像宿主 *[]bool。翻转前应 clone，
// 让 Set 见到新值，符合 1.0 signal 规则。
func ptrBoolSlice(ptr *[]bool) *ui.Signal[[]bool] {
	if ptr == nil {
		panic("navigation: nil []bool state")
	}
	sig := ui.NewSignalFunc(slices.Clone(*ptr), slices.Equal[[]bool])
	ui.WatchFunc(sig.Get, func(v, _ []bool) { *ptr = v }, slices.Equal[[]bool])
	return sig
}

// ptrStringSlice 用 signal 镜像宿主 *[]string，供 trail 与栈。
// Set 前 clone 切片，相等检查才能见到新值。
func ptrStringSlice(ptr *[]string) *ui.Signal[[]string] {
	if ptr == nil {
		panic("navigation: nil []string state")
	}
	sig := ui.NewSignalFunc(slices.Clone(*ptr), slices.Equal[[]string])
	ui.WatchFunc(sig.Get, func(v, _ []string) { *ptr = v }, slices.Equal[[]string])
	return sig
}

// wireHover 跟踪指针悬停，供超出纯色的动画样式。
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}
