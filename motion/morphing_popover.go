package motion

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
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
func MorphingPopover(open *bool, triggerLabel string, content func(), o MorphingPopoverOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	if o.Width <= 0 {
		o.Width = 280
	}
	if o.Radius <= 0 {
		o.Radius = 10
	}

	trigger := ui.Box().Style(s.Padding(7, 14), s.Radius(8), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Cursor(s.CursorPointer))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if trigger.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		trigger.Style(s.Background(s.Palette.SurfaceHover))
	}
	// PopoverBase writes to the open pointer, so always hand it a valid one:
	// a nil host falls back to internal state kept on the trigger.
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	state := ui.Local(trigger, "crychic.mpop.open", func() bool { return false })
	if open != nil {
		*state = *open
	}

	trigger.Children(func() {
		ui.Text(triggerLabel).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(s.Palette.Text), s.SingleLine(true))
	})
	// TODO(mygo 1.0): this handler changes *state, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	trigger.OnClick(func() {
		*state = !*state
	})

	ui.PopoverBase(trigger, state, func(panel ui.Element) {
		// Prime the spring at zero on the first frame so it morphs in.
		st := ui.Local(panel, "crychic.mpop.init", func() bool { return false })
		if !*st {
			*st = true
			panel.Jump("crychic.mpop.p", 0)
		}
		p := float32(1)
		if !still() {
			p = clamp32(panel.Spring("crychic.mpop.p", 1, ui.SpringOptions{
				Stiffness: orFloat(o.Stiffness, 340),
				Damping:   orFloat(o.Damping, 28),
				Mass:      orFloat(o.Mass, 0.65),
			}), 0, 1)
		}
		panel.Style(s.Width(o.Width)).Style(s.Radius(o.Radius)).Style(s.Background(s.Palette.Surface)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Padding(14)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: -8, Color: shadowInk(t)})).
			Style(ui.LiveOpacity(p)).Style(s.ScaleX(0.90+0.10*p), s.ScaleY(0.90+0.10*p)).Style(s.Translate(0, (1-p)*-6)).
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
func shadowInk(t *ui.Theme) s.Color {
	if t.Dark {
		return s.RGB(0, 0, 0).Alpha(0.45)
	}
	return s.RGB(9, 9, 11).Alpha(0.20)
}
