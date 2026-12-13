package overlay

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const hoverGrace = 300 * time.Millisecond

// HoverCard 显示a card while anchor or card is hovered。
func HoverCard(label string, anchor ui.Element, content func()) ui.Element {
	if label == "" || content == nil {
		panic(fmt.Sprintf("overlay: HoverCard %q needs content", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	root := ui.Box()
	shown := ui.NewSignal(false)
	kit.TrackOpen(shown)
	hideAt := ui.NewSignal(time.Time{})
	anchorHot := ui.NewSignal(false)
	focused := ui.NewSignal(false)
	scheduleHide := func() {
		deadline := hideAt.Get()
		if deadline.IsZero() {
			return
		}
		c := ui.Current()
		wait := deadline.Sub(c.Now())
		if wait <= 0 {
			shown.Set(false)
			root.SetChanged()
			return
		}
		c.After(wait, func() {
			if !hideAt.Get().IsZero() && !ui.Current().Now().Before(hideAt.Get()) {
				shown.Set(false)
				root.SetChanged()
			}
		})
	}
	keep := func() {
		shown.Set(true)
		hideAt.Set(time.Time{})
	}
	anchor.OnHover(func(in bool) {
		if in || focused.Get() {
			keep()
		} else if hideAt.Get().IsZero() {
			hideAt.Set(ui.Current().Now().Add(hoverGrace))
			scheduleHide()
		}
	})
	anchor.OnFocus(func(in bool) {
		focused.Set(in)
		if in {
			keep()
		}
	})
	ui.Show(shown, func() {
		ui.Overlay(func() {
			ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom, Offset: t.Space(2)}, func(ui.Element) {
				// 悬停卡是 ui.Show 换出来的，但它挂在 AttachTo 的图层上，图层是第一次
				// 布出来的，没有「上一帧的父元素」可依，s.Enter 不会播。淡入自己做：
				// 一个 0→1 的值同时管透明度和抬起，它自己会排帧。
				rise := ui.NewAnimated(0, ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut})
				card := ui.Column().Style(s.Width(t.Space(72)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)}), s.Y(func() float32 { return (1 - rise.Get()) * -t.Space(1) }), s.Opacity(func() float32 { return rise.Get() })).Label(label)
				card.Children(content)
				rise.Set(1)
				card.OnHover(func(in bool) {
					if in || anchorHot.Get() || focused.Get() {
						keep()
					} else if hideAt.Get().IsZero() {
						hideAt.Set(ui.Current().Now().Add(hoverGrace))
						scheduleHide()
					}
				})
			})
		})
	})
	moved(shown, "HoverCard", nil, nil)
	return root
}
