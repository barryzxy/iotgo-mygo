package layout

import (
	s "github.com/egoist/mygo/style"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// Reveal rises and fades content in once it shows.
func Reveal(content func()) ui.Element {
	root := ui.Box()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	shown := ui.Local(root, "shown", func() bool { return false })
	// TODO(mygo 1.0): .InView takes ui.InViewOptions{Amount, Margin} and returns a ui.Reader[bool] in 1.0: read it with Get in a binding
	if root.InView() {
		*shown = true
	}
	if !*shown {
		kit.Settle(root, []float32{0}, func() []float32 {
			// TODO(mygo 1.0): .InView takes ui.InViewOptions{Amount, Margin} and returns a ui.Reader[bool] in 1.0: read it with Get in a binding
			return []float32{unit(root.InView())}
		})
	}
	return root.Children(func() {
		b := ui.Box()
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		p := b.AnimateTo("hidden", unit(!*shown), ui.Smooth)
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		b.Style(s.Translate(0, 12*p)).Style(ui.LiveOpacity(1 - p)).Children(content)
	})
}
