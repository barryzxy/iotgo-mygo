package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollProgressOptions tunes the bar size and its two colors.
type ScrollProgressOptions struct {
	Height, Radius           float32
	Color, TrackColor        s.Color
	Stiffness, Damping, Mass float64
}

// ScrollProgress is a bar that fills as state scrolls down.
func ScrollProgress(label string, state *ui.ScrollState, o ScrollProgressOptions) ui.Element {
	if label == "" || state == nil {
		panic("motion: ScrollProgress needs a label and a scroll state")
	}
	t := ui.Untrack(ui.Current().Theme)
	if o.Height <= 0 {
		o.Height = t.Space(1)
	}
	bar := pickColor(o.Color, s.Palette.Accent)
	track := pickColor(o.TrackColor, s.Palette.Border)
	frac := func() float32 {
		maxy := state.MaxY()
		if maxy <= 0 {
			return 0
		}
		return min(max(state.Y()/maxy, 0), 1)
	}
	sp := ui.SpringOptions{Stiffness: orFloat(o.Stiffness, 280), Damping: orFloat(o.Damping, 24), Mass: orFloat(o.Mass, 0.5)}
	root := ui.Box().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(o.Radius), s.Background(track), s.Overflow(s.Clip)).
		Role(ui.RoleProgress).Label(label).Range(0, 1, func() float64 { return float64(frac()) })
	// state 的读是反应式的：滚动和量出的新边界都会带动绑定，不用再补一帧。
	return root.Children(func() {
		shown := ui.AnimateTo(frac, ui.Snappy)
		if !still() {
			shown = ui.Spring(frac, sp)
		}
		fill := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetStart(0), s.Radius(o.Radius), s.Background(bar))
		fill.Style(s.Width(func() s.Length {
			if prefersStill() {
				return s.Percent(100 * frac())
			}
			return s.Percent(100 * shown.Get())
		}))
	})
}
