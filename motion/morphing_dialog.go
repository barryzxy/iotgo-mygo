package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MorphingDialogOptions tunes the modal width, rounding and morph spring.
type MorphingDialogOptions struct {
	ModalWidth               float32
	Radius                   float32
	Stiffness, Damping, Mass float64
}

// MorphingDialog is a clickable preview card that springs open into a centered modal.
func MorphingDialog(open *bool, triggerCard func(), body func(), o MorphingDialogOptions) ui.Element {
	t := ui.Untrack(ui.Current().Theme)
	if o.ModalWidth <= 0 {
		o.ModalWidth = 440
	}
	if o.Radius <= 0 {
		o.Radius = 12
	}
	local := false
	if open == nil {
		open = &local
	}
	shown := ptrBool(open)
	trigger := ui.Box().Style(s.Radius(o.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)))
	trigger.Style(ui.LiveOpacity(func() float32 {
		if shown.Get() {
			return 0.35
		}
		return 1
	}))
	trigger.OnClick(func() {
		if !shown.Get() {
			shown.Set(true)
		}
	})
	trigger.Children(func() {
		if triggerCard != nil {
			triggerCard()
		}
	})

	sp := ui.SpringOptions{Stiffness: orFloat(o.Stiffness, 280), Damping: orFloat(o.Damping, 26), Mass: orFloat(o.Mass, 0.75)}
	prog := ui.Spring(func() float32 { return unit(shown.Get()) }, sp)
	if still() {
		prog = ui.AnimateTo(func() float32 { return unit(shown.Get()) }, ui.Snappy)
	}

	ui.DialogBase(shown, func(backdrop, panel ui.Element) {
		backdrop.OnClick(func() { shown.Set(false) })
		backdrop.Style(s.Dynamic(func() s.Attr {
			return s.Background(s.RGB(9, 9, 11).Alpha(0.56 * prog.Get()))
		}))
		panel.Style(s.Width(o.ModalWidth), s.MaxWidth(s.Percent(92)), s.Radius(o.Radius+4), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip), s.Shadow(s.BoxShadow{X: 0, Y: 24, Blur: 60, Spread: -12, Color: shadowInk(t)}), ui.LiveOpacity(prog.Get), s.ScaleX(func() float32 { p := prog.Get(); return 0.84 + 0.16*p }), s.ScaleY(func() float32 { p := prog.Get(); return 0.84 + 0.16*p }), s.Y(func() float32 { return (1 - prog.Get()) * 22 })).Children(func() {
			// 给关闭键留出 12+28+12 的高度，否则裁切把它裁到面板外、点不动。
			ui.Box().Style(s.Width(s.Percent(100)), s.Height(52)).Children(func() {
				if body != nil {
					body()
				}
				closeBtn := ui.Box().Style(s.Position(s.Absolute), s.Top(12), s.Right(12), s.ZIndex(1), s.Width(28), s.Height(28), s.Radius(999), s.Background(s.Palette.SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Label("close")
				closeBtn.OnClick(func() { shown.Set(false) })
				closeBtn.Children(func() {
					ui.Text("×").Style(s.FontSize(15), s.FontWeight(600), s.TextColor(s.Palette.Text), s.SingleLine(true))
				})
			})
		})
	})

	// shown 是宿主 *open 的镜像，装配那一趟它就可能已经开着：ui.Watch 的 prev 是零值，
	// 于是宿主每重装配一轮都再响一声 Open。比上一趟只认真正的翻动；顺带删掉那个只写
	// 不读的 was——它是旧版逐帧比较留下的记账，1.0 里没人在看。
	kit.WhenMoved(shown.Get, func(v, _ bool) {
		if v {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
	})

	return trigger
}
