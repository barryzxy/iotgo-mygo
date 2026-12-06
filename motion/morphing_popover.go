package motion

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// MorphingPopoverOptions tunes the trigger, panel and morph spring.
type MorphingPopoverOptions struct {
	// Width is the popover panel width; zero uses 280.
	Width float32
	// Radius rounds both the trigger and the panel; zero uses 10.
	Radius float32
	// Stiffness, Damping, Mass tune the scale spring.
	Stiffness float64
	Damping   float64
	Mass      float64
}

// MorphingPopover is a compact trigger button that springs open into a
// floating panel anchored beneath it, scaling and fading as it appears.
//
// The open pointer is host-owned so the caller decides when it closes; a
// nil host still gets a working toggle button, it just cannot read state
// back. A reduce-motion host skips the spring and shows the panel flat.
func MorphingPopover(c *ui.Context, open *bool, triggerLabel string, content func(), o MorphingPopoverOptions) ui.Element {
	t := c.Theme()
	if o.Width <= 0 {
		o.Width = 280
	}
	if o.Radius <= 0 {
		o.Radius = 10
	}

	trigger := ui.Box(c).Padding(7, 14).Radius(8).
		Background(t.Surface).Border(1, t.Border).Cursor(ui.CursorPointer)
	if trigger.Hovered() {
		trigger.Background(t.SurfaceHover)
	}
	// PopoverBase writes to the open pointer, so always hand it a valid one:
	// a nil host falls back to internal state kept on the trigger.
	state := ui.Local(trigger, "crychic.mpop.open", func() bool { return false })
	if open != nil {
		*state = *open
	}

	trigger.Children(func() {
		ui.Text(c, triggerLabel).FontSize(12.5).FontWeight(500).TextColor(t.Text).SingleLine()
	})
	if trigger.Clicked() {
		*state = !*state
	}

	ui.PopoverBase(c, trigger, state, func(panel ui.Element) {
		// Prime the spring at zero on the first frame so it morphs in.
		st := ui.Local(panel, "crychic.mpop.init", func() bool { return false })
		if !*st {
			*st = true
			panel.Jump("crychic.mpop.p", 0)
		}
		p := float32(1)
		if !still(c) {
			p = clamp32(panel.Spring("crychic.mpop.p", 1, ui.SpringOptions{
				Stiffness: orFloat(o.Stiffness, 340),
				Damping:   orFloat(o.Damping, 28),
				Mass:      orFloat(o.Mass, 0.65),
			}), 0, 1)
		}
		panel.Width(o.Width).Radius(o.Radius).
			Background(t.Surface).Border(1, t.Border).Padding(14).
			Shadow(0, 12, 32, -8, shadowInk(t)).
			Opacity(p).Scale(0.90+0.10*p, 0.90+0.10*p).
			Translate(0, (1-p)*-6).
			Children(func() {
				if content != nil {
					content()
				}
			})
	})
	// The tap, the host and a dismissal all land on this one flag, so the
	// chime rides the edge instead of any single way of moving it.
	was := ui.Local(trigger, "crychic.mpop.was", func() bool { return false })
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

// shadowInk picks a drop shadow tint that suits the theme's background,
// so a dark surface does not lose its edge against a black backdrop.
func shadowInk(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.RGB(0, 0, 0).Alpha(0.45)
	}
	return ui.RGB(9, 9, 11).Alpha(0.20)
}
