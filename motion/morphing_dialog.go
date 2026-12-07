package motion

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MorphingDialogOptions tunes the modal width, rounding and morph spring.
type MorphingDialogOptions struct {
	// ModalWidth is the expanded dialog width; zero uses 440.
	ModalWidth float32
	// Radius rounds the trigger card and the modal; zero uses 12.
	Radius float32
	// Stiffness, Damping, Mass tune the morph spring.
	Stiffness float64
	Damping   float64
	Mass      float64
}

// MorphingDialog is a clickable preview card that springs open into a centered
// modal, fading the trigger back and scaling the detail panel up from it.
//
// Both slots are plain content callbacks: the trigger renders the collapsed
// card, the body renders the expanded detail. The open pointer is host-owned;
// tapping the card sets it and the close glyph clears it. A reduce-motion
// host shows the modal flat instead of morphing.
func MorphingDialog(open *bool, triggerCard func(), body func(), o MorphingDialogOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	if o.ModalWidth <= 0 {
		o.ModalWidth = 440
	}
	if o.Radius <= 0 {
		o.Radius = 12
	}

	// TODO(mygo 1.0): .Radius(o.Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	trigger := ui.Box().Style(s.Radius(o.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Overflow(s.Clip), s.Cursor(s.CursorPointer))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if trigger.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		trigger.Style(s.Background(s.Palette.SurfaceHover))
	}
	// DialogBase reads and writes the open pointer, so always hand it a valid
	// one: a nil host falls back to internal state kept on the trigger.
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	state := ui.Local(trigger, "crychic.mdlg.open", func() bool { return false })
	if open != nil {
		*state = *open
	}
	if *state {
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		trigger.Style(ui.LiveOpacity(0.35))
	}
	trigger.Children(func() {
		if triggerCard != nil {
			triggerCard()
		}
	})
	// Only a card that was folded opens: re-tapping an open one does nothing.
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	trigger.OnClick(func() {
		if !*state {
			*state = true
		}
	})

	ui.DialogBase(state, func(backdrop, panel ui.Element) {
		// Prime at zero so the first open frame scales up rather than popping.
		st := ui.Local(panel, "crychic.mdlg.init", func() bool { return false })
		if !*st {
			*st = true
			panel.Jump("crychic.mdlg.p", 0)
		}
		p := float32(1)
		if !still() {
			p = clamp32(panel.Spring("crychic.mdlg.p", 1, ui.SpringOptions{
				Stiffness: orFloat(o.Stiffness, 280),
				Damping:   orFloat(o.Damping, 26),
				Mass:      orFloat(o.Mass, 0.75),
			}), 0, 1)
		}
		backdrop.Style(s.Background(s.RGB(9, 9, 11).Alpha(0.56 * p)))
		panel.Style(s.Width(o.ModalWidth)).Style(s.MaxWidth(s.Percent(92))).Style(s.Radius(o.Radius+4)).Style(s.Background(s.Palette.Surface)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Overflow(s.Clip)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 24, Blur: 60, Spread: -12, Color: shadowInk(t)})).
			Style(ui.LiveOpacity(p)).Style(s.ScaleX(0.84+0.16*p), s.ScaleY(0.84+0.16*p)).Style(s.Translate(0, (1-p)*22)).
			Children(func() {
				ui.Box().Style(s.Width(s.Percent(100))).Children(func() {
					if body != nil {
						body()
					}
					closeBtn := ui.Box().Style(s.Position(s.Absolute), s.Top(12), s.Right(12), s.Radius(999), s.Background(s.Palette.
						SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.
						Border), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Style(s.Width(28), s.Height(28)).
						Label("close")
					closeBtn.Children(func() {
						ui.Text("×").Style(s.FontSize(15), s.FontWeight(600), s.TextColor(s.Palette.Text), s.SingleLine(true))
					})
					// TODO(mygo 1.0): this handler changes *state, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					closeBtn.OnClick(func() {
						*state = false
					})
				})
			})
	})
	// The card tap, the glyph, a backdrop press and the host all move this one
	// flag, so the chime rides the edge instead of any single way of moving it.
	was := ui.Local(trigger, "crychic.mdlg.was", func() bool { return false })
	if *was != *state {
		*was = *state
		if *state {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
	}
	if open != nil {
		*open = *state
	}
	return trigger
}
