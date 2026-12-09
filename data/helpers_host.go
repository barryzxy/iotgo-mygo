package data

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// checkbox 是一个盒子 whose mark pops in. mixed 表示盒子站立
// 对于neither全进或全出的集合：mark是
// minus，以及 assistive technology hears third state
// 比 plain off.
func checkbox(label string, on *bool, mixed bool) ui.Element {
	if mixed {
		return triBox(label, bind(on), func() bool { return true })
	}
	return triBox(label, bind(on), nil)
}

// triBox 是 state 上的 check 框，component 保持 elsewhere：开启
// 是盒子写入的信号，mixed，当given时，盒子说
// 代表 set. 的 part 两者都再次读作 mark 颜料，因为
// 视图在 1.0 中构建一次，构建时的 mark frozen 将
// 永远不要显示它周围的行 did.
func triBox(label string, on *ui.Signal[bool], mixed func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := ui.CheckboxBase(on).Label(label)
	any := func() bool { return mixed != nil && mixed() }
	if mixed != nil {
		b.AccessMixed(any)
	}
	lit := func() float32 {
		if on.Get() || any() {
			return 1
		}
		return 0
	}
	tint := ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.Accent, lit()) }, ui.Snappy)
	pop := ui.AnimateTo(lit, ui.Bouncy)
	b.Children(func() {
		mark := ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(4))).
			Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius/2), style.BorderWidth(1)).
			Style(style.Background(tint.Get)).
			Style(style.Dynamic(func() style.Attr {
				edge := t.Border
				if lit() > 0 {
					edge = t.Accent
				}
				return style.Of(style.BorderColor(edge))
			}), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
		mark.Children(func() {
			// glyph 现在是 icon 自己的值，因此 mark swaps 来自 a
			// check 到 dash 而不是 keeping 构建chose.
			ui.Icon(func() *ui.SVG {
				if any() {
					return icon.Must("minus")
				}
				return icon.Must("check")
			}).Style(style.Width(12), style.Height(12)).Style(style.TextColor(style.Palette.AccentText)).
				Style(style.ScaleX(pop.Get), style.ScaleY(pop.Get)).ContentTransition(ui.ContentTransition{})
		})
	})
	return b
}

// mirror follows state 来自 elsewhere 的 component works — a
// 设置 membership，一行的计数 — 作为框 writes. 得到的信号
// 再次读取为 changes，因此单击该框并单击
// change 外 meet 合一 place.
//
// 起手那份是装配时抄下的快照，取它走 Untrack：get 闭着的往往是宿主的信号，装配体里
// 直接 Get 会被 1.0 记成「读一次就再也不跟」，而这里跟着 get 的是下面那条 Watch。
func mirror(get func() bool) *ui.Signal[bool] {
	sig := ui.NewSignal(ui.Untrack(get))
	ui.Watch(get, func(v, _ bool) { sig.Set(v) })
	return sig
}

// mark puts 一个盒子的新值进入该盒子代表的集合：
// box 在报告 change 之前设置其信号，因此信号
// 已经拥有了用户刚刚的did.
func mark[T comparable](set *ui.Set[T], k T, sig *ui.Signal[bool]) {
	if sig.Get() {
		set.Add(k)
	} else {
		set.Delete(k)
	}
}

// toggle flips k 于 s.
func toggle[K comparable](s *ui.Set[K], k K) {
	s.Toggle(k)
}

// track mirrors slice 应用程序和 component rewrite：1.0 列表
// 从信号中获取 items，因此行移动或 added 位于 component 之外
// reaches 列表为 items 的 change，carried 这里为 tick.
func track[T comparable](p *[]T) *ui.Signal[[]T] {
	if p == nil {
		panic("data: nil rows")
	}
	sig := ui.NewSignalFunc(slices.Clone(*p), slices.Equal)
	last, alive := slices.Clone(*p), true
	ui.OnCleanup(func() { alive = false })
	ui.WatchFunc(sig.Get, func(v, _ []T) { last = slices.Clone(v); *p = slices.Clone(v) }, slices.Equal)
	kit.EveryTick(func() {
		if !alive {
			return
		}
		if v := slices.Clone(*p); !slices.Equal(v, last) {
			last = v
			sig.Set(v)
		}
	})
	return sig
}

// bind mirrors widget 写入component 读取的指针，如下
// a check box or a list sets the signal it was given: 1.0 的绑定只认信号，
// 组件自己的字段要跟着走，才读得到用户刚做的改动。A field the app writes
// 从外部需要主机，其中follows既ways.
func bind[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("data: nil state")
	}
	sig := ui.NewSignal(*p)
	ui.Watch(sig.Get, func(v, _ T) { *p = v })
	return sig
}

// 主机mirrors一个字段eitherside写入，因此binding和主机agree：
// widget 的 change 落在指针中，并且应用程序从
// 在 reaches 视图之外 tick later. 视图在 1.0 中出现一次 assembled，所以
// nothing else carry write across.
func host[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("data: nil state")
	}
	sig := ui.NewSignal(*p)
	last, alive := *p, true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(sig.Get, func(v, _ T) { *p, last = v, v })
	kit.EveryTick(func() {
		if !alive {
			return
		}
		if v := *p; v != last && v != sig.Peek() {
			sig.Set(v)
		}
	})
	return sig
}
