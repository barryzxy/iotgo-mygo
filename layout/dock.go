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

// Dock slides an open panel from its parent's side.
func Dock(side DockSide, open bool, content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	root, from := ui.Box().Style(s.Position(s.Absolute)).PassThrough(true), ui.Motion{Opacity: 1}
	w, h := t.Rem(16), t.Rem(12)
	switch side {
	case DockLeft:
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Top(0)).Style(s.Bottom(0)).Style(s.Left(0)).Style(s.Width(w))
		from.X = -w
	case DockRight:
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Top(0)).Style(s.Bottom(0)).Style(s.Right(0)).Style(s.Width(w))
		from.X = w
	case DockTop:
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Top(0)).Style(s.Left(0)).Style(s.Right(0)).Style(s.Height(h))
		from.Y = -h
	case DockBottom:
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Bottom(0)).Style(s.Left(0)).Style(s.Right(0)).Style(s.Height(h))
		from.Y = h
	default:
		panic("layout: Dock side out of range")
	}
	return root.Children(func() {
		if !open {
			return
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		panel := ui.Column().Key("panel").Style(s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.1)}))
		if from.X != 0 {
			// TODO(mygo 1.0): .FillHeight is an attribute now: put s.FillHeight(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
			panel.Style(s.Width(w)).Style(s.Height(s.Fill))
		} else {
			// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
			panel.Style(s.Height(h)).Style(s.Width(s.Fill))
		}
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		panel.Transition(ui.ElementTransition{Animation: &dockSpring, Enter: &from, Exit: &from}).Children(content)
	})
}
