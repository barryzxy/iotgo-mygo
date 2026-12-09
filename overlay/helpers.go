// Package overlay holds dialogs, sheets, popovers and menus.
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

// host mirrors live in host.go, so this file stays short enough to read.

// wireMoved plays default open/close cues when openSig changes.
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

// moved cues each way openSig moves and logs it. A nil cue stays silent: some
// overlays only ever sound their opening.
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

// wireHover tracks pointer hover for animated styles.
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

// onClosed runs fn when open transitions from true to false.
func onClosed(open *ui.Signal[bool], fn func()) {
	ui.Watch(open.Get, func(v, was bool) {
		if was && !v {
			fn()
		}
	})
}

// dialogOpts tune the base a dialog is drawn on.
type dialogOpts struct {
	// Label names the panel for assistive technology.
	Label string
	// Hold, when given, says whether the dim is answering for anyone: a form
	// whose answers are still being typed keeps the dialog up, as the 0.x
	// dimmed flag did, while Escape, the close button and the confirm row
	// still work.
	Hold func() bool
	// Own says the caller sounds and reports the panel's going away itself, as
	// Modal and ShortcutSheet do, so the base leaves a dismissal to it.
	Own bool
}

// leaving is a dialog's open flag and how it last came down. A press on
// the dim and the Escape key are the kernel's one dismissal: no answer
// came back, so the base says the panel is down with a Close cue and
// a report to the host. A button that did answer marks it with Choose:
// its own cue has spoken, and the caller tells the host itself when it
// should hear.
//
// 0.x could read this off the kernel's Dismissed(), which only counted the
// press and the key; 1.0's dismiss writes the same open signal a button does,
// so the two say which they are.
type leaving struct {
	*ui.Signal[bool]
	answered *ui.Signal[bool]
}

// Choose puts the panel away with an answer in hand.
func (l *leaving) Choose() {
	l.answered.Set(true)
	l.Set(false)
}

// dialog shows a styled panel over a dim while open, on the base every dialog
// shares: the dim press, Escape and every button come down through one open
// signal, and how it came down decides what the panel says on its way. The
// caller keeps the signal - a palette's search state rides the same one - and
// makes it with hostOpen so the host's own writes reach the panel.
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
		panel.Style(s.Width(s.Fill)).Style(s.MaxWidth(width)).Style(s.Padding(theme.InsetSection.Pad())).Style(s.Radius(t.Radius * 1.5)).Style(s.Background(s.Palette.Background)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: kit.Shade(0.24)}))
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

// heading is a title row with a close button.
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

// primary is a filled button in tone; its caller cues.
func primary(label string, tone, ink s.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(t.Radius)))
	bHot := wireHover(b)
	return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return tone.Mix(ink, 0.12*unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(ink)).
		Children(func() { ui.Text(label).Style(s.FontWeight(s.Bold), s.SingleLine(true)) })
}

// side runs an overlay panel with a backdrop while open. It hands back
// the same leaving bundle a dialog does: a button that answers sounds its
// own cue and tells the host itself, and marks the going away with Choose
// so the panel does not say it a second time; the dim press and Escape
// are the kernel's one dismissal, and the panel cues and reports those.
func side(root ui.Element, open *bool, label string, place func(back ui.Element) ui.Element, from s.Transform, body func(), onDismiss func()) *leaving {
	openSig := ptrBool(open)
	bindOpen(root, open, openSig)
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

// bottom places a side panel on the window's bottom edge.
func bottom() func(back ui.Element) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return func(back ui.Element) ui.Element {
		back.Style(s.Justify(s.Center)).Style(s.Align(s.End))
		return ui.Column().Style(s.Width(s.Fill), s.MaxWidth(t.Space(120)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(3)), s.Radius(t.Radius*2))
	}
}

// quiet is a ghost button; its caller cues.
func quiet(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)))
	bHot := wireHover(b)
	return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).
		Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}

// entries lists menu items; on is the row ticked, pick runs for a click.
// on is a binding rather than an int, so the tick follows the host's
// *chosen without the menu being rebuilt.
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
				// A row that cannot run keeps its place and loses its colour: the
				// menu says what the app can do, and shows which of it is out of
				// reach right now rather than pretending the action never existed.
				ink = s.Palette.TextMuted.Alpha(0.6)
			}
			// The row's colour follows the pointer, so it is read inside the
			// binding rather than folded into a colour made once.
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

// items checks menu items and a chosen index or -1.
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

// lighter returns the lighter of two theme colors.
func lighter(a, b s.Color) s.Color {
	if int(a.R)+int(a.G)+int(a.B) > int(b.R)+int(b.G)+int(b.B) {
		return a
	}
	return b
}

// def sets an empty copy field to its English default.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// valid reports whether i indexes n items.
func valid(i, n int) bool { return i >= 0 && i < n }

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// finite reports v is a number and not infinite.
func finite(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

// dist is the squared distance between two points.
func dist(a, b ui.Point) float32 {
	return (a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y)
}

// toned is a feedback tone's color and Lucide icon.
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

// wireOpenFocus focuses field once each time open becomes true.
func wireOpenFocus(open *ui.Signal[bool], field interface{ Focus(...ui.FocusOptions) }) {
	asked := ui.NewSignal(false)
	ui.Watch(open.Get, func(v, _ bool) {
		if v && !asked.Peek() {
			field.Focus()
		}
		asked.Set(v)
	})
}
