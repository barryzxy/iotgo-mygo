package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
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
func TransitionPanel(active int, panels []func(), o TransitionPanelOptions) ui.Element {
	c := ui.Current()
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
	host := ui.Box().Style(s.Width(s.Fill))
	return host.Children(func() {
		// Keying on the index remounts the pane so the enter transition replays.
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(active)
		anim := ui.Animation{Duration: o.Duration, Ease: ui.EaseOut}
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		pane := ui.Box().Transition(ui.ElementTransition{
			Animation: &anim,
			Enter:     &ui.Motion{Y: o.Slide},
			Exit:      &ui.Motion{Y: -o.Slide},
		})
		if o.Blur && !still() {
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			k := pane.Keyframes("crychic.tp-blur", arrive)
			pane.Blur(t.Space(2) * (1 - k))
		}
		pane.Children(panels[active])
	})
}
