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
	Height float32
}

// FloatingPanel drags anywhere and springs back inside.
func FloatingPanel(title string, at *ui.Point, o FloatingPanelOptions, content func()) ui.Element {
	if title == "" || at == nil || content == nil || !finite(at.X) || !finite(at.Y) || !finite(o.Height) || o.Height < 0 {
		panic(fmt.Sprintf("overlay: FloatingPanel %q needs a finite place, height and content", title))
	}
	t := ui.Current().Theme()
	h := o.Height
	if h == 0 {
		h = t.Space(80)
	}
	root := ui.Box().Style(style.Width(style.Fill), style.Height(h), style.Radius(t.Radius), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	pos := ptrPoint(at)
	root.Children(func() {
		panel := ui.Column().Style(style.Position(style.Absolute), style.Left(func() float32 { return pos.Get().X }), style.Top(func() float32 { return pos.Get().Y }), style.Width(t.Space(60)), style.Padding(theme.InsetCard.Pad()), style.Gap(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Role(ui.RoleGroup).Label(title)
		room := func() []float32 {
			a, b := root.LayoutBounds(), panel.LayoutBounds()
			return []float32{a.W, max(0, a.W-b.W), max(0, a.H-b.H)}
		}
		used := room()
		kit.Settle(root, used, room)
		drag := ui.DraggableOptions{Animation: ui.Bouncy}
		if used[0] > 0 {
			drag.Bounds = &ui.Rect{W: used[1], H: used[2]}
		}
		start := pos.Peek()
		drag.OnSettle = func(p ui.Point) {
			if p != start {
				root.SetChanged()
				sound.Play(sound.Drop)
				kit.Log("FloatingPanel", "moved")
				start = p
			}
		}
		panel.Draggable(pos, drag).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				ui.Icon(icon.Must("grip-horizontal")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx), style.TextColor(style.Palette.TextMuted))
				ui.Text(title).Style(style.FontWeight(style.Bold), style.SingleLine(true))
			})
			content()
		})
	})
	return root
}
