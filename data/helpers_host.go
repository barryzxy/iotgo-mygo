package data

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// checkbox 是一个方框，勾在装配之后才弹进来。mixed 说的是这个框代表一组
// 并非全进或全出的集合：画减号，让辅助技术听到「三态」而不是「没勾」。
func checkbox(label string, on *bool, mixed bool) ui.Element {
	if mixed {
		return triBox(label, bind(on), func() bool { return true })
	}
	return triBox(label, bind(on), nil)
}

// triBox 是跟着 state 画的勾选框，状态住在件外：开合是盒子自己写入的信号，
// 给了 mixed 则盒子替整组说话。墨色与标记都再读一次信号，因为视图只装配
// 一轮，装配那一刻冻住的快照永远显不出它周围那一行后来的样子。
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
			// 标记现在是 icon 自己的读数，所以勾与减号随集合换形，
			// 而不是停在装配时挑中的那一个。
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

// mirror 跟上那些从别处而来的改动——改一组成员、改一行计数——而框自己也在
// 写。得到的信号再被读回去，于是点框与在外面改值两条路合到一处。
//
// 起手那份是装配时抄下的快照，取它走 Untrack：get 闭着的往往是宿主的信号，装配体里
// 直接 Get 会被 1.0 记成「读一次就再也不跟」，而这里跟着 get 的是下面那条 Watch。
func mirror(get func() bool) *ui.Signal[bool] {
	sig := ui.NewSignal(ui.Untrack(get))
	ui.Watch(get, func(v, _ bool) { sig.Set(v) })
	return sig
}

// mark 把盒子刚报出的新值放进它所代表的那一组：盒子在报告 change 之前
// 先设自己的信号，所以信号里已经是用户刚刚点出来的那个值。
func mark[T comparable](set *ui.Set[T], k T, sig *ui.Signal[bool]) {
	if sig.Get() {
		set.Add(k)
	} else {
		set.Delete(k)
	}
}

// toggle 翻掉 s 里的 k。
func toggle[K comparable](s *ui.Set[K], k K) {
	s.Toggle(k)
}

// track 镜像应用与件都会改写的那截切片：1.0 的列表从信号取行，所以行在件外
// 面被挪动或新增时，靠这里的 tick 把改动带进 items 的变更里。
//
// 切片不是 comparable，交不进 kit.MirrorPtr：信号按 slices.Equal 建，两头都要
// 克隆，宿主在原位 append 时才算得出这是一个新值。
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

// bind 把件写进宿主指针的那一手接成信号：勾选框、列表这类件设的是自己拿到的
// 那颗信号，1.0 的绑定只认信号，件自己的字段得跟着走，才读得到用户刚做的改动。
// 它只管件往宿主这一回；宿主从外面写的字段得用 host，那边两边都跟。kit 里没这一座：
// MirrorPtr 自带轮询，Mirror 又不回写。
func bind[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("data: nil state")
	}
	sig := ui.NewSignal(*p)
	ui.Watch(sig.Get, func(v, _ T) { *p = v })
	return sig
}

// host 双向镜像宿主的一个字段，让绑定与宿主合为一个值：件改动落在指针里，
// 应用从视图外面隔一会儿写的也进得来。视图只装配一轮，没别人再扛这次写入。
//
// 轮询与写回是一套固定搭配，各包各写一遍就会漏掉半座，所以桥收在 kit.MirrorPtr。
func host[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("data: nil state")
	}
	return kit.MirrorPtr(p)
}

// listValueRoots 把 ui.ListValue 交出的一些根行收成一条「现在读一次」的函数。内核那份
// bindItems 没导出，而且它是把值推给 setter；层级件要的是在记账与空态里读，所以五个
// 分支都交 .Get（切片那一条没有可跟的数，原样返回）。
func listValueRoots[Item any, V ui.ListValue[Item]](v V) func() []Item {
	switch x := any(v).(type) {
	case []Item:
		return func() []Item { return x }
	case func() []Item:
		return x
	case *ui.Signal[[]Item]:
		return x.Get
	case *ui.Memo[[]Item]:
		return x.Get
	case *ui.Async[[]Item]:
		return x.Get
	}
	return func() []Item { return nil }
}
