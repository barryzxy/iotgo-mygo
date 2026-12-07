package overlay

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// hoverGrace keeps the card while the pointer crosses the gap.
const hoverGrace = 300 * time.Millisecond

// HoverCard shows a card while anchor or card is hovered.
func HoverCard(label string, anchor ui.Element, content func()) ui.Element {
	c := ui.Current()
	if label == "" || content == nil {
		panic(fmt.Sprintf("overlay: HoverCard %q needs content", label))
	}
	t := c.Theme()
	root := ui.Box()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	shown := ui.Local(root, "shown", func() bool { return false })
	hideAt := ui.Local(root, "hideAt", func() time.Time { return time.Time{} })
	now := c.Now()
	// TODO(mygo 1.0): .IsZero is not in 1.0: see docs/ui/migration.md
	if anchor.Hovered() || anchor.Focused() {
		*shown, *hideAt = true, time.Time{}
	} else if !hideAt.IsZero() && !now.Before(*hideAt) {
		*shown, *hideAt = false, time.Time{}
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if *shown {
		ui.Overlay(func() {
			// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Width(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .AttachTo is not in 1.0: see docs/ui/migration.md
			card := ui.Column().AttachTo(anchor, s.AnchorBottom, s.AnchorTop).Style(s.Margin(t.Space(2), 0, 0, 0), s.Width(t.Space(72)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
				Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Label(label)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(card, s.Transform{Y: -t.Space(1)}, 0).Children(content)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			switch {
			case card.Hovered() || anchor.Hovered() || anchor.Focused():
				*hideAt = time.Time{}
			case hideAt.IsZero():
				*hideAt = now.Add(hoverGrace)
			}
		})
		if !hideAt.IsZero() {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
			c.After(hideAt.Sub(now))
		}
	}
	moved(root, *shown, "HoverCard")
	return root
}
