package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DockSide is the parent edge a Dock clings to.
type DockSide int

// Dock sides.
const (
	DockLeft DockSide = iota
	DockRight
	DockTop
	DockBottom
)

var dockSpring = ui.Snappy

func dockMotion(x, y float32) s.Attr {
	return s.Of(
		s.Enter(s.Translate(x, y)),
		s.Exit(s.Translate(x, y)),
		ui.Animate(&ui.Transition{Animation: dockSpring, Pose: true}),
	)
}

// Dock slides an open panel from its parent's side.
func Dock(side DockSide, open func() bool, content func()) ui.Element {
	t := ui.Untrack(ui.Current().Theme)
	w, h := t.Rem(16), t.Rem(12)
	root := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0)).PassThrough(true)
	var enterX, enterY float32
	switch side {
	case DockLeft:
		enterX = -w
	case DockRight:
		enterX = w
	case DockTop:
		enterY = -h
	case DockBottom:
		enterY = h
	default:
		panic("layout: Dock side out of range")
	}
	panel := func() ui.Element {
		p := ui.Column().Key("panel").Style(s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.1)}), dockMotion(enterX, enterY))
		p.Children(content)
		return p
	}
	return root.Children(func() {
		ui.Show(open, func() {
			switch side {
			case DockLeft:
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
					panel().Style(s.Width(w), s.Height(s.Fill))
				})
			case DockRight:
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Align(s.Stretch)).Children(func() {
					panel().Style(s.Width(w), s.Height(s.Fill))
				})
			case DockTop:
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
					panel().Style(s.Width(s.Fill), s.Height(h))
				})
			case DockBottom:
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative)).Children(func() {
					panel().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(h))
				})
			}
		})
	})
}
