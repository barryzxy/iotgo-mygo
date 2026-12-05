package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// TransitionPanelOptions tune a TransitionPanel.
type TransitionPanelOptions struct {
	// Duration is how long a panel takes to swap in; 260ms when zero.
	Duration time.Duration
	// Slide is how far the incoming panel rises into place; one space unit when zero.
	Slide float32
	// Blur sharpens the incoming panel from blurred as it settles in.
	Blur bool
}

// TransitionPanel shows panels[active] and crossfades plus slides whenever the
// index changes. Only the active panel mounts, so hidden content costs no
// layout; Blur additionally sharpens the new panel as it lands.
func TransitionPanel(c *ui.Context, active int, panels []func(), o TransitionPanelOptions) ui.Element {
	if len(panels) == 0 {
		panic("motion: TransitionPanel needs panels")
	}
	for _, p := range panels {
		if p == nil {
			panic("motion: TransitionPanel panels need content")
		}
	}
	t := c.Theme()
	if o.Duration <= 0 {
		o.Duration = 260 * time.Millisecond
	}
	if o.Slide <= 0 {
		o.Slide = t.Space(1)
	}
	if active < 0 {
		active = 0
	}
	if active >= len(panels) {
		active = len(panels) - 1
	}
	host := ui.Box(c).FillWidth()
	return host.Children(func() {
		// Keying on the index remounts the pane so the enter transition replays.
		c.Key(active)
		anim := ui.Animation{Duration: o.Duration, Ease: ui.EaseOut}
		pane := ui.Box(c).Transition(ui.ElementTransition{
			Animation: &anim,
			Enter:     &ui.Motion{Y: o.Slide},
			Exit:      &ui.Motion{Y: -o.Slide},
		})
		if o.Blur && !still(c) {
			k := pane.Keyframes("crychic.tp-blur", arrive)
			pane.Blur(t.Space(2) * (1 - k))
		}
		pane.Children(panels[active])
	})
}
