// Package overlay 提供对话框、底部抽屉、弹出层与菜单。
package overlay

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// host 镜像定义在 host.go，本文件保持短小可读。

// wireMoved 在 openSig 变化时播放默认开关提示音。
func wireMoved(openSig *ui.Signal[bool], component string) {
	kit.WhenMoved(openSig.Get, func(v, _ bool) {
		if v {
			sound.Play(sound.Open)
			kit.Log(component, "open", true)
		} else {
			sound.Play(sound.Close)
			kit.Log(component, "open", false)
		}
	})
}

// moved 在 openSig 每次翻动时提示并记日志。nil 提示音保持安静：
// 有些浮层只在打开时发声。
//
// 「装配那一趟也算从关上翻开」是 0.11 的口径（那时比的是 ui.Local 里种下的 false），
// 1.0 里它害多于利：ui.Watch 的第一次 apply 带着零值的 prev，宿主每重装配一轮，这条
// Watch 就重新登记一次，本来就开着的弹层于是每轮再响一声 open——史密斯图那个钉住读数
// 的浮层连着端口时 half 秒一声，听着像界面在自己点自己。改成只认真正的翻动：值从上一
// 趟的样子换了才 cue。代价是「宿主先把标记翻开再重装配整页」那一次不会有开门声，而那
// 一下本来就有按钮自己的 Tap，不亏。
func moved(openSig *ui.Signal[bool], component string, onOpen, onClose func()) {
	if openSig == nil {
		return
	}
	kit.WhenMoved(openSig.Get, func(v, _ bool) {
		if v {
			if onOpen != nil {
				onOpen()
			}
			kit.Log(component, "open", true)
			return
		}
		if onClose != nil {
			onClose()
		}
		kit.Log(component, "open", false)
	})
}

// wireHover 跟踪指针悬停，供动画样式使用。
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

// onClosed 在 open 从 true 变 false 时运行 fn。
func onClosed(open *ui.Signal[bool], fn func()) {
	ui.Watch(open.Get, func(v, was bool) {
		if was && !v {
			fn()
		}
	})
}

// dialogOpts 调整对话框所绘制的底座。
type dialogOpts struct {
	// Label 为辅助技术命名面板。
	Label string
	// Hold 若给出，它说遮罩这一次是不是在替人作答：一份答案还在敲的表单要把对话框
	// 留住，就像 0.x 的 dimmed 标志那样；Escape、关闭按钮与确认那一排照旧能用。
	Hold func() bool
	// WidthOf 把面板的封顶宽接成宿主的读数，给了它则 dialog 的 width 作废。
	// 零读数按主题的顶宽算，与 width 为零时同一条口径。
	WidthOf func() float32
	// Own 表示调用方自行发声并上报面板关闭，如 Modal 与
	// ShortcutSheet，底座把关闭交给它处理。
	Own bool
}

// leaving 是对话框的 open 标志，外加它上一次是怎么落下来的。点遮罩与 Escape 是内核
// 那一个统一的关闭：没有答案回来，所以底座响一声 Close，把面板落下来这件事报给宿主。
// 真答上了的按钮改用 Choose 标记：它自己的提示音已经响过，何时让宿主听见由调用方定。
//
// 0.x 能从内核的 Dismissed() 上读出这件事，它只统计了那一次点击与那一次按键；1.0 的
// dismiss 写的却是与按钮同一支 open signal，于是两者得自己说明各自是谁。
type leaving struct {
	*ui.Signal[bool]
	answered *ui.Signal[bool]
}

// Choose 带着应答收起面板。
func (l *leaving) Choose() {
	l.answered.Set(true)
	l.Set(false)
}

// dialog 在 open 期间画出一顶压在蒙层上的成样式面板，所有对话框共用这副底座：点遮罩、
// Escape 与每一颗按钮都经同一支 open signal 收下来，而它是怎么收下来的，决定面板退场时
// 说什么。调用方自己拿着这支 signal（调色板的搜索状态就骑在同一支上），并用 hostOpen
// 造出来，好让宿主自己的写入也能直达面板。
func dialog(root ui.Element, open *ui.Signal[bool], width float32, o dialogOpts, body func()) *leaving {
	if open == nil {
		panic("overlay: nil open state")
	}
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// root 只是宿主的状态锚（SetChanged/OnChange 住在它上面），可见层是
	// DialogBase 的窗口 layer，不靠它的尺寸——留在流里却撑成 Fill，
	// 会在页面容器的 Column 里与主内容对半分掉窗口高度。
	root.Style(s.Position(s.Absolute), s.Width(0), s.Height(0))
	answered := ui.NewSignal(false)
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		// 1.0 的浮层只在按在层外时自己收起，而对话框的背板铺满窗口，按在背板上
		// 永远算层内；所以收起背板这一下得自己接。点击不冒泡，面板里的按钮按中
		// 的是自己，不会连带把这条跑一遍。
		backdrop.OnClick(func() {
			if o.Hold != nil && o.Hold() {
				return
			}
			open.Set(false)
		})
		kit.Arrive(backdrop.Style(s.Background(kit.Shade(0.4))), s.Transform{}, 0)
		panel.Style(s.Width(s.Fill))
		// 封顶宽要么钉死要么绑读数，两条各写一次：s.MaxWidth 是泛型，参数约束
		// LengthValue 是个 union 接口，只能由调用点的具体类型推出来，接不住一个
		// 声明成 LengthValue 的变量。绑 func() float32 时样式自己跟着那格信号走，
		// 于是拖角缩放这类要连着改宽度的不必把整扇拆了重装——拆装会重放 Arrive。
		if o.WidthOf != nil {
			panel.Style(s.MaxWidth(o.WidthOf))
		} else {
			panel.Style(s.MaxWidth(width))
		}
		panel.Style(s.Padding(theme.InsetSection.Pad())).Style(s.Radius(t.Radius * 1.5)).Style(s.Background(s.Palette.Background)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: kit.Shade(0.24)}))
		if o.Label != "" {
			panel.Label(o.Label)
		}
		kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(body)
	})
	down := &leaving{Signal: open, answered: answered}
	// 同 moved 的口径：open 是宿主的信号，装配那一趟它可能已经开着，比零值会把「本来开着」
	// 再走一遍开门分支、把关闭那一声留到下一轮重装配才响。
	kit.WhenMoved(open.Get, func(v, _ bool) {
		switch {
		case v:
			// 每一次打开都从「还没人答」开始：上一轮的选择不留给下一轮。
			answered.Set(false)
		default:
			if answered.Peek() {
				answered.Set(false)
				return
			}
			if !o.Own {
				sound.Play(sound.Close)
				root.SetChanged()
			}
		}
	})
	return down
}

// heading 是带关闭按钮的标题行。
func heading(title, closeLabel string) (shut ui.Element) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.Grow(1), s.SingleLine(true))
		shut = kit.Press(ui.ButtonBase().Label(closeLabel).Tooltip(closeLabel).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)))
		shutHot := wireHover(shut)
		shut.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(shutHot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		})
	})
	return shut
}

// primary 是按色调填充的按钮；提示音由调用方播放。
func primary(label string, tone, ink s.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(t.Radius)))
	bHot := wireHover(b)
	return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return tone.Mix(ink, 0.12*unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(ink)).
		Children(func() { ui.Text(label).Style(s.FontWeight(s.Bold), s.SingleLine(true)) })
}

// side 在 open 时用背板运行侧浮层面板。返回与 dialog 相同的
// leaving：应答按钮自播提示并自行上报，用 Choose 标记以免重复；
// 按遮罩与 Escape 是内核统一关闭，面板负责那些提示与上报。
func side(root ui.Element, open *bool, label string, place func(back ui.Element) ui.Element, from s.Transform, body func(), onDismiss func()) *leaving {
	openSig := ptrBool(open)
	bindOpen(root, open, openSig)
	kit.TrackOpen(openSig)
	answered := ui.NewSignal(false)
	dismiss := func() { openSig.Set(false) }
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			back := ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).Modal()
			back.OnShortcut(0, ui.KeyEscape, dismiss)
			kit.Arrive(back.Style(s.Background(kit.Shade(0.3))), s.Transform{}, 0)
			back.Children(func() {
				panel := place(back).Style(s.Background(s.Palette.Background)).Role(ui.RoleDialog).Label(label).Style(s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: kit.Shade(0.24)}))
				panel.OnPressOutside(dismiss)
				kit.Arrive(panel, from, 0).Children(body)
			})
		})
	})
	ui.Watch(openSig.Get, func(v, was bool) {
		switch {
		case v && !was:
			// 每一次打开都从「还没人答」开始：上一轮的选择不留给下一轮。
			answered.Set(false)
		case was && !v:
			if answered.Peek() {
				answered.Set(false)
				return
			}
			if onDismiss != nil {
				onDismiss()
			}
		}
	})
	return &leaving{Signal: openSig, answered: answered}
}

// bottom 把侧面板放在窗口底边。
func bottom() func(back ui.Element) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return func(back ui.Element) ui.Element {
		back.Style(s.Justify(s.Center)).Style(s.Align(s.End))
		return ui.Column().Style(s.Width(s.Fill), s.MaxWidth(t.Space(120)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(3)), s.Radius(t.Radius*2))
	}
}

// quiet 是幽灵按钮；提示音由调用方播放。
func quiet(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)))
	bHot := wireHover(b)
	return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).
		Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}

// entries 列出菜单项；on 是勾选行，点击跑 pick。
// on 是绑定而非 int，勾选跟随宿主 *chosen 而无需重建菜单。
func entries(items []MenuItem, on func() int, pick func(i int)) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(s.Width(t.Space(60)), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Children(func() {
		for i, it := range items {
			if it.Group != "" && (i == 0 || items[i-1].Group != it.Group) {
				kit.Muted(it.Group).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(600), s.Padding(t.Space(1), 0, 0, 0))
			}
			b := kit.Press(ui.ButtonBase().Label(it.Label).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius)).Checked(func() bool { return i == on() })).Key(i)
			bHot := wireHover(b)
			ink := s.Palette.Text
			if it.Disabled {
				// 不可执行的行占位但失色：菜单展示应用能做什么，
				// 并标明当下不可达，而非假装该操作不存在。
				ink = s.Palette.TextMuted.Alpha(0.6)
			}
			// 行颜色跟随指针，因此在绑定内读取，
			// 而非一次性写死的颜色。
			bg := func() s.Color {
				switch {
				case it.Disabled:
					return s.Palette.Surface
				case i == on():
					return s.Palette.Accent.Alpha(0.12)
				default:
					return s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
				}
			}
			b.Disabled(it.Disabled).Style(s.Background(ui.AnimateColorTo(bg, ui.Snappy).Get)).Children(func() {
				n := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
				if it.Icon != "" {
					n.Children(func() {
						ui.Icon(icon.Must(it.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(ink))
					})
				}
				n.Children(func() {
					ui.Text(it.Label).Style(s.Grow(1), s.SingleLine(true), s.TextColor(ink))
					if it.Keys != "" {
						kit.Muted(it.Keys).Style(s.FontSize(t.Rem(0.8)))
					}
				})
			})
			b.OnClick(func() {
				pick(i)
			})
		}
	})
}

// items 校验菜单条目与被选中的下标，没有选中时那个下标是 -1。
func items(component, label string, list []MenuItem, chosen *int) {
	if label == "" || len(list) == 0 || chosen == nil || *chosen < -1 || *chosen >= len(list) {
		panic(fmt.Sprintf("overlay: %s %q needs items and a choice or -1", component, label))
	}
	for _, it := range list {
		if it.Label == "" {
			panic(fmt.Sprintf("overlay: %s %q items need labels", component, label))
		}
		if it.Icon != "" {
			icon.Must(it.Icon)
		}
	}
}

// lighter 返回两个 theme 颜色中较亮者。
func lighter(a, b s.Color) s.Color {
	if int(a.R)+int(a.G)+int(a.B) > int(b.R)+int(b.G)+int(b.B) {
		return a
	}
	return b
}

// def 把空文案字段设为英文默认值。
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// valid 报告 i 是否索引 n 项。
func valid(i, n int) bool { return i >= 0 && i < n }

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// finite 报告 v 是有限数字。
func finite(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

// dist 是两点间距离的平方。
func dist(a, b ui.Point) float32 {
	return (a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y)
}

// toned 返回 feedback 色调的颜色与 Lucide 图标。
func toned(t *ui.Theme, tone feedback.Tone) (s.Color, string) {
	switch tone {
	case feedback.ToneInfo:
		return t.Accent, "info"
	case feedback.ToneSuccess:
		return t.Success, "circle-check"
	case feedback.ToneWarning:
		return t.Warning, "triangle-alert"
	case feedback.ToneDanger:
		return t.Danger, "circle-x"
	}
	panic("overlay: unknown tone")
}

// wireOpenFocus 在 open 变 true 时聚焦 field 一次。
func wireOpenFocus(open *ui.Signal[bool], field interface{ Focus(...ui.FocusOptions) }) {
	asked := ui.NewSignal(false)
	ui.Watch(open.Get, func(v, _ bool) {
		if v && !asked.Peek() {
			field.Focus()
		}
		asked.Set(v)
	})
}
