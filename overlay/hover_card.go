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

// HoverCard shows a card while anchor or card is hovered.
func HoverCard(label string, anchor ui.Element, content func()) ui.Element {
	if label == "" || content == nil {
		panic(fmt.Sprintf("overlay: HoverCard %q needs content", label))
	}
	t := ui.Current().Theme()
	root := ui.Box()
	shown := ui.NewSignal(false)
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
				card := ui.Column().Style(s.Width(t.Space(72)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Label(label)
				cardHot := wireHover(card)
				kit.Arrive(card, s.Transform{Y: -t.Space(1)}, 0).Children(content)
				card.OnHover(func(in bool) {
					if in || anchorHot.Get() || focused.Get() {
						keep()
					} else if hideAt.Get().IsZero() {
						hideAt.Set(ui.Current().Now().Add(hoverGrace))
						scheduleHide()
					}
				})
				_ = cardHot
			})
		})
	})
	moved(shown, "HoverCard", nil, nil)
	return root
}
