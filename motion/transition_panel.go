package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TransitionPanelOptions tune a TransitionPanel.
type TransitionPanelOptions struct {
	Duration time.Duration
	Slide    float32
	Blur     bool
}

// TransitionPanel shows panels[active] and crossfades plus slides whenever the index changes.
func TransitionPanel(active *ui.Signal[int], panels []func(), o TransitionPanelOptions) ui.Element {
	if active == nil || len(panels) == 0 {
		panic("motion: TransitionPanel needs an active signal and panels")
	}
	for _, p := range panels {
		if p == nil {
			panic("motion: TransitionPanel panels need content")
		}
	}
	t := ui.Untrack(ui.Current().Theme)
	if o.Duration <= 0 {
		o.Duration = 260 * time.Millisecond
	}
	if o.Slide <= 0 {
		o.Slide = t.Space(1)
	}
	anim := ui.Animation{Duration: o.Duration, Ease: ui.EaseOut}
	enter := s.Of(
		s.Enter(s.Y(o.Slide)),
		s.Exit(s.Y(-o.Slide)),
		ui.Animate(&ui.Transition{Animation: anim, Pose: true, Opacity: true, Size: true}),
	)
	clamp := func(i int) int {
		if i < 0 {
			return 0
		}
		if i >= len(panels) {
			return len(panels) - 1
		}
		return i
	}
	return ui.Box().Style(s.Width(s.Fill)).Children(func() {
		ui.DynamicOn(active.Get, func(i int) {
			i = clamp(i)
			pane := ui.Box().Key(i).Style(enter)
			if o.Blur && !still() {
				k := enterOnce()
				pane.Blur(func() float64 { return float64(t.Space(2) * (1 - k.Get())) })
			}
			pane.Children(panels[i])
		})
	})
}
