package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollFadeOptions tune a ScrollFade.
type ScrollFadeOptions struct {
	// Distance is how far the scroll goes until gone; t.Space(20).
	Distance float32
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// ScrollFade fades content as state scrolls past it.
func ScrollFade(state *ui.ScrollState, o ScrollFadeOptions, content func()) ui.Element {
	c := ui.Current()
	if state == nil || content == nil {
		panic("motion: ScrollFade needs a scroll state and content")
	}
	d := positive("ScrollFade", "Distance", o.Distance, c.Theme().Space(20))
	k := min(max(state.Y/d, 0), 1)
	// TODO(mygo 1.0): .Opacity(1 - k) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	root := ui.Box().Style(s.Opacity(1 - k)).Style(s.Translate(0, -k*d/4))
	kit.Settle(root, []float32{state.Y}, func() []float32 { return []float32{state.Y} })
	return root.Children(content)
}
