package motion

import (
	"github.com/barryzxy/iotgo-mygo/sound"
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
func MorphingDialog(c *ui.Context, open *bool, triggerCard func(), body func(), o MorphingDialogOptions) ui.Element {
	t := c.Theme()
	if o.ModalWidth <= 0 {
		o.ModalWidth = 440
	}
	if o.Radius <= 0 {
		o.Radius = 12
	}

	trigger := ui.Box(c).Radius(o.Radius).
		Background(t.Surface).Border(1, t.Border).Clip().Cursor(ui.CursorPointer)
	if trigger.Hovered() {
		trigger.Background(t.SurfaceHover)
	}
	// DialogBase reads and writes the open pointer, so always hand it a valid
	// one: a nil host falls back to internal state kept on the trigger.
	state := ui.Local(trigger, "crychic.mdlg.open", func() bool { return false })
	if open != nil {
		*state = *open
	}
	if *state {
		trigger.Opacity(0.35)
	}
	trigger.Children(func() {
		if triggerCard != nil {
			triggerCard()
		}
	})
	// Only a card that was folded opens: re-tapping an open one does nothing.
	if trigger.Clicked() && !*state {
		*state = true
	}

	ui.DialogBase(c, state, func(backdrop, panel ui.Element) {
		// Prime at zero so the first open frame scales up rather than popping.
		st := ui.Local(panel, "crychic.mdlg.init", func() bool { return false })
		if !*st {
			*st = true
			panel.Jump("crychic.mdlg.p", 0)
		}
		p := float32(1)
		if !still(c) {
			p = clamp32(panel.Spring("crychic.mdlg.p", 1, ui.SpringOptions{
				Stiffness: orFloat(o.Stiffness, 280),
				Damping:   orFloat(o.Damping, 26),
				Mass:      orFloat(o.Mass, 0.75),
			}), 0, 1)
		}
		backdrop.Background(ui.RGB(9, 9, 11).Alpha(0.56 * p))
		panel.Width(o.ModalWidth).MaxWidthPercent(92).Radius(o.Radius+4).
			Background(t.Surface).Border(1, t.Border).Clip().
			Shadow(0, 24, 60, -12, shadowInk(t)).
			Opacity(p).Scale(0.84+0.16*p, 0.84+0.16*p).
			Translate(0, (1-p)*22).
			Children(func() {
				ui.Box(c).WidthPercent(100).Children(func() {
					if body != nil {
						body()
					}
					closeBtn := ui.Box(c).Absolute().Top(12).Right(12).
						Size(28, 28).Radius(999).Background(t.SurfaceHover).
						Border(1, t.Border).Center().Cursor(ui.CursorPointer).
						Label("close")
					closeBtn.Children(func() {
						ui.Text(c, "×").FontSize(15).FontWeight(600).TextColor(t.Text).SingleLine()
					})
					if closeBtn.Clicked() {
						*state = false
					}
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
