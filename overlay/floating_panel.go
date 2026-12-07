package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FloatingPanelOptions tune a FloatingPanel.
type FloatingPanelOptions struct {
	// Height is the area's height; zero gives the default.
	Height float32
}

// FloatingPanel drags anywhere and springs back inside.
func FloatingPanel(title string, at *ui.Point, o FloatingPanelOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || at == nil || content == nil || !finite(at.X) || !finite(at.Y) || !finite(o.Height) || o.Height < 0 {
		panic(fmt.Sprintf("overlay: FloatingPanel %q needs a finite place, height and content", title))
	}
	t := c.Theme()
	h := o.Height
	if h == 0 {
		h = t.Space(80)
	}
	// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(style.Width(style.Fill), style.Height(h), style.Radius(t.Radius), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	held := ui.Local(root, "held", func() bool { return false })
	start := ui.Local(root, "start", func() ui.Point { return *at })
	root.Children(func() {
		// TODO(mygo 1.0): .Width(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		panel := ui.Column().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Width(t.Space(60)), style.Padding(theme.InsetCard.Pad()), style.Gap(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.
			Background), style.BorderWidth(1), style.BorderColor(style.Palette.
			Border), style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Role(ui.RoleGroup).Label(title)
		room := func() []float32 {
			a, s := root.LayoutBounds(), panel.LayoutBounds()
			return []float32{a.W, max(0, a.W-s.W), max(0, a.H-s.H)}
		}
		used := room()
		kit.Settle(root, used, room)
		drag := ui.DraggableOptions{Animation: ui.Bouncy}
		if used[0] > 0 {
			drag.Bounds = &ui.Rect{W: used[1], H: used[2]}
		}
		panel.Draggable(at, drag).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				ui.Icon(icon.Must("grip-horizontal")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted))
				ui.Text(title).Style(style.FontWeight(style.Bold), style.SingleLine(true))
			})
			content()
		})
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		if _, _, down := panel.Dragged(); down && !*held {
			*held, *start = true, *at
		}
		if *held && kit.Resting(panel) {
			*held = false
			if *at != *start {
				root.SetChanged()
				sound.Play(sound.Drop)
				kit.Log("FloatingPanel", "moved")
			}
		}
	})
	return root
}
